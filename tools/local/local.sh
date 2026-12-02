#!/usr/bin/env bash
# make local (SB-9201): the whole system on this machine, against a real model.
#
#   make local              build, check (sb local doctor), gate, seed and start everything
#   make local-stop         stop it
#   make local-reset        stop it and delete its database and ~/.sb-local
#   make local-seed         provision the seeded company's people again (SB-9203)
#   make local OFFLINE=1    only models on this machine; nothing leaves it (SB-9205)
#
# It runs in WSL on Windows, or on Linux or macOS, with Go 1.24, Postgres 17 with pgvector,
# Node 22 and Ollama (docs/runbooks/local.md). By default the model is Ollama's glm-5.2:cloud
# and the embedder nomic-embed-text: Ollama runs the embedder on this machine and forwards
# glm-5.2:cloud to its own servers, so prompts and the passages in them leave the machine.
#
#   SB_LOCAL_PROVIDER   a provider from sb-models(7) (default ollama)
#   SB_LOCAL_MODEL      the model id (default glm-5.2:cloud; llama3.1:8b offline)
#   SB_LOCAL_EMBED      Ollama's embedding model (default nomic-embed-text)
#   SB_LOCAL_PRICE      IN,OUT dollars per million tokens, for a hosted provider
#   SB_LOCAL_GATE       later: start without gating; asks give passages until sb model gate
#   SB_OLLAMA           Ollama's address (default: found, see below)
#   SB_LOCAL_DIR        where it keeps its files (default ~/.sb-local)
#   SB_LOCAL_DSN        its database (default postgres:///sb_local?host=/var/run/postgresql)
#   SB_LOCAL_PORT       the api's port (default 8080); the IdP takes the next one
set -euo pipefail
cd "$(dirname "$0")/../.."
ROOT=$(pwd)
DIR=${SB_LOCAL_DIR:-$HOME/.sb-local}
DSN=${SB_LOCAL_DSN:-postgres:///sb_local?host=/var/run/postgresql}
PORT=${SB_LOCAL_PORT:-8080}
IDP_PORT=$((PORT + 1))
TENANT=acme-logistics
OFFLINE=${OFFLINE:-}
PROVIDER=${SB_LOCAL_PROVIDER:-ollama}
if [ -n "$OFFLINE" ]; then
  MODEL=${SB_LOCAL_MODEL:-llama3.1:8b}
else
  MODEL=${SB_LOCAL_MODEL:-glm-5.2:cloud}
fi
EMBED=${SB_LOCAL_EMBED:-nomic-embed-text}
SB=$ROOT/bin/sb
DB=$(printf '%s' "$DSN" | sed -E 's#^postgres(ql)?://[^/?]*/([^?]+).*#\2#')
MAINT=$(printf '%s' "$DSN" | sed -E 's#^(postgres(ql)?://[^/?]*/)[^?]*#\1postgres#')
die() { echo "local: $*" >&2; exit 1; }

stop() {
  for p in "$DIR"/run/*.pid; do
    [ -f "$p" ] || continue
    kill "$(cat "$p")" 2>/dev/null || true
    rm -f "$p"
  done
}

case "${1:-up}" in
stop)
  stop
  echo "local: stopped"
  exit 0 ;;
reset)
  stop
  psql "$MAINT" -qc "DROP DATABASE IF EXISTS $DB" || true
  rm -rf "$DIR"
  echo "local: reset; make local starts afresh"
  exit 0 ;;
seed|up) ;;
*) die "usage: local.sh [up|stop|reset|seed]" ;;
esac

# --- Where Ollama is: SB_OLLAMA, else this machine, else the Windows host from WSL (its
# default route; Ollama must listen on 0.0.0.0 there), else Docker Desktop's host name.
find_ollama() {
  if [ -n "${SB_OLLAMA:-}" ]; then echo "$SB_OLLAMA"; return; fi
  local gw
  gw=$(ip route show default 2>/dev/null | awk '/default/ {print $3; exit}')
  for a in http://127.0.0.1:11434 ${gw:+http://$gw:11434} http://host.docker.internal:11434; do
    if curl -fsm 2 "$a/api/version" >/dev/null 2>&1; then echo "$a"; return; fi
  done
  echo http://127.0.0.1:11434
}
OLLAMA=$(find_ollama)

make -s build >/dev/null
go build -o bin/devidp ./tools/devidp

# --- The doctor first: every failure names its fix (SB-9202).
doctor=(--ollama "$OLLAMA" --dsn "$DSN" --port "$PORT" --provider "$PROVIDER" --model "$MODEL" --embed "$EMBED")
[ -n "$OFFLINE" ] && doctor+=(--offline)
if [ "${1:-up}" = up ]; then
  "$SB" local doctor "${doctor[@]}" || die "fix what the doctor names, then run make local again (docs/runbooks/local.md)"
fi

mkdir -p "$DIR/run" "$DIR/state" "$DIR/vault/vault/tenants/$TENANT/connectors" "$DIR/vault/vault/tenants/$TENANT/audit" "$DIR/policy/platform" "$DIR/logs"
chmod 700 "$DIR/vault"
psql "$DSN" -Atc 'select 1' >/dev/null 2>&1 || psql "$MAINT" -qc "CREATE DATABASE $DB"
psql "$DSN" -qc 'CREATE EXTENSION IF NOT EXISTS vector' >/dev/null

secret() { # path value: a vault secret readable by its owner only
  local f="$DIR/vault/vault/tenants/$TENANT/$1"
  [ -f "$f" ] || { printf '%s' "$2" >"$f"; chmod 600 "$f"; }
}
rand() { head -c 32 /dev/urandom | base64 | tr -d '\n'; }
secret oidc "$(rand)"
secret scim "$(rand)"
secret control-plane "$(rand)"
secret audit/anchor-seed "$(rand)"
secret attest-seed "$(rand)"
cp policy/platform/*.cedar "$DIR/policy/platform/"
cp examples/policies/acme-logistics.cedar "$DIR/policy/"
cp examples/local/tenant.yaml "$DIR/tenant.yaml"

# --- The model (sb-models(7)).
case "$PROVIDER" in
ollama)
  if [[ "$MODEL" == *:cloud || "$MODEL" == *-cloud ]]; then
    MODEL_JSON="{ \"provider\": \"ollama\", \"base\": \"$OLLAMA/v1\", \"id\": \"$MODEL\", \"price\": { \"in_per_m\": 0, \"out_per_m\": 0, \"stated\": true } }"
  else
    MODEL_JSON="{ \"provider\": \"ollama\", \"base\": \"$OLLAMA/v1\", \"id\": \"$MODEL\" }"
  fi ;;
llamacpp|vllm|lmstudio)
  MODEL_JSON="{ \"provider\": \"$PROVIDER\", \"id\": \"$MODEL\" }" ;;
*)
  keyvar=$("$SB" --json local doctor --key-variable "$PROVIDER" | sed -nE 's/.*"variable":"([A-Z0-9_]*)".*/\1/p')
  [ -n "$keyvar" ] || die "$PROVIDER isn't a provider sb-models(7) names"
  [ -n "${!keyvar:-}" ] || die "$PROVIDER needs its key in \$$keyvar (docs/runbooks/local.md#switch-provider)"
  [ -n "${SB_LOCAL_PRICE:-}" ] || die "$PROVIDER needs SB_LOCAL_PRICE=IN,OUT, its dollars per million tokens, or the budget can't be kept"
  MODEL_JSON="{ \"provider\": \"$PROVIDER\", \"id\": \"$MODEL\", \"key\": \"env:$keyvar\", \"price\": { \"in_per_m\": ${SB_LOCAL_PRICE%,*}, \"out_per_m\": ${SB_LOCAL_PRICE#*,} } }" ;;
esac
if [ -n "$OFFLINE" ]; then # SB-9205: every call stays on this machine (LAW-33)
  MODEL_JSON="${MODEL_JSON%\}}, \"region\": \"this-machine\" }"
fi
SHARE=$ROOT/examples/local/share
cat >"$DIR/cell.json" <<JSON
{
  "tenant": "$TENANT",
  "manifest": "$DIR/tenant.yaml",
  "state": "$DIR/state",
  "vault": "$DIR/vault",
  "policies": "$DIR/policy",
  "listen": { "api": "127.0.0.1:$PORT" },
  "base_url": "http://localhost:$PORT",
  "oidc": { "client_id": "sb-$TENANT", "issuer": "http://127.0.0.1:$IDP_PORT" },
  "web": "$ROOT/web/dist",
  "model": $MODEL_JSON,
  "embed": { "provider": "ollama", "base": "$OLLAMA/v1", "model": "$EMBED" },
  "connectors": { "docs": { "base": "file://$SHARE" } },
  "database": "$DSN",
  "durable": true
}
JSON
"$SB" cell check-config "$DIR/cell.json" >/dev/null || die "the configuration in $DIR/cell.json is wrong; sb cell check-config says why"

# --- The web UI, built once.
if [ ! -f web/dist/index.html ]; then
  echo "local: building the web UI (once)"
  npm ci --prefix web --no-audit --no-fund >/dev/null && npm run --prefix web build >/dev/null
fi

# --- The gate (LAW-49): the model answers only once it passed on this cell.
if ! "$SB" model check --config "$DIR/cell.json" --route main >/dev/null 2>&1; then
  if [ "${SB_LOCAL_GATE:-}" = later ]; then
    echo "local: $MODEL isn't gated; asks give passages until: bin/sb model gate --config $DIR/cell.json"
  else
    echo "local: gating $MODEL on the eval suites (once per release; SB_LOCAL_GATE=later skips it)"
    "$SB" model gate --config "$DIR/cell.json" --route main ||
      echo "local: $MODEL failed the gate; the cell starts and asks give passages (docs/runbooks/local.md#the-gate)" >&2
  fi
fi

# --- Start everything.
start() { # name command...
  local name=$1; shift
  nohup "$@" >"$DIR/logs/$name.log" 2>&1 &
  echo $! >"$DIR/run/$name.pid"
}
if [ "${1:-up}" = up ]; then
  stop
  start devidp bin/devidp --listen "127.0.0.1:$IDP_PORT" --tenant "$TENANT" --client "sb-$TENANT" \
    --secret-file "$DIR/vault/vault/tenants/$TENANT/oidc" --people "$ROOT/examples/local/people.json" --ids "$DIR/people-ids.json" --cell "http://localhost:$PORT"
  for _ in $(seq 50); do curl -fs "http://127.0.0.1:$IDP_PORT/.well-known/openid-configuration" >/dev/null && break; sleep 0.1; done
  start api bin/sb-api --config "$DIR/cell.json"
  for _ in $(seq 300); do curl -fs "http://127.0.0.1:$PORT/readyz" >/dev/null && break; sleep 0.1; done
  curl -fs "http://127.0.0.1:$PORT/readyz" >/dev/null || { stop; die "the api didn't become ready; see $DIR/logs/api.log"; }
fi

# --- The seeded company's people, over SCIM as a company's IdP would (SB-9203).
"$SB" local seed --cell "http://127.0.0.1:$PORT" --scim-token-file "$DIR/vault/vault/tenants/$TENANT/scim" \
  --people examples/local/people.json --ids "$DIR/people-ids.json" >"$DIR/people.txt" || die "the people couldn't be added; see $DIR/logs/api.log"

if [ "${1:-up}" = up ]; then
  start ingest bin/sb-ingest --config "$DIR/cell.json"
  start jobs bin/sb-jobs --config "$DIR/cell.json"
fi
echo "local: running at http://localhost:$PORT; sign in by picking who you are at http://127.0.0.1:$IDP_PORT/dev/pick"
echo "local: people: $(tr '\n' ' ' <"$DIR/people.txt")"
case "$PROVIDER/$MODEL" in
ollama/*:cloud|ollama/*-cloud) echo "local: $MODEL runs on Ollama's servers: questions and the passages in them leave this machine (OFFLINE=1 keeps them here)" ;;
esac
[ -n "$OFFLINE" ] && echo "local: offline: nothing leaves this machine"
echo "local: configuration $DIR/cell.json, logs $DIR/logs; make local-stop stops it, make local-reset starts afresh"
