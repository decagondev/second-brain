#!/usr/bin/env bash
# make selfhost-rerank (sb-selfhost(7), A reranker on the box; SB-6302): answers' passages
# ordered by a reranking model on this machine, with no passage leaving it.
#
#   SB_RERANK_GGUF=PATH   the reranking model's weights (GGUF, e.g. bge-reranker-v2-m3), fetched by the operator
#   SB_RERANK_ID          its model id (default: the file name)
#   SB_MODEL_IMAGE_REF    llama.cpp's server image to pin (default ghcr.io/ggml-org/llama.cpp:server)
#   DOCKER, CURL          the Docker command and curl (curl.exe on Docker Desktop from WSL)
#
# It pins the image by digest, records the weights' SHA-256, copies the weights into the
# models volume, and through a loopback-only port removed afterwards checks the server puts
# the passage that answers a probe first. Only if it does does it write
# build/selfhost/rerank.json and run selfhost.sh, which adds the rerank profile. The cell's
# evals job gates the reranker again for each release (LAW-06), and a space uses it only
# once its manifest lists retrieval: [rerank] (sb-space(5)).
set -euo pipefail
cd "$(dirname "$0")/../.."
DOCKER=${DOCKER:-docker}
CURL=${CURL:-curl}
die() { echo "selfhost-rerank: $*" >&2; exit 1; }
: "${SB_RERANK_GGUF:?set SB_RERANK_GGUF to the GGUF file of the reranking model}"
[ -f "$SB_RERANK_GGUF" ] || die "the weights file isn't there"
SB_RERANK_ID=${SB_RERANK_ID:-$(basename "$SB_RERANK_GGUF" .gguf)}
REF=${SB_MODEL_IMAGE_REF:-ghcr.io/ggml-org/llama.cpp:server}
HELPER=caddy@sha256:226d1f059b75399fe19182893c7184591c07b97afc8dfcf44eeb80c9a77a530f
DIR=build/selfhost
mkdir -p "$DIR"
hostpath() { if command -v wslpath >/dev/null 2>&1 && [[ "$DOCKER" == *.exe ]]; then wslpath -w "$1"; else echo "$1"; fi; }

case "$REF" in
*@sha256:*) PINNED=$REF ;;
*) "$DOCKER" pull "$REF" >/dev/null
   PINNED=$("$DOCKER" image inspect -f '{{index .RepoDigests 0}}' "$REF" | tr -d '\r')
   [[ "$PINNED" == *@sha256:* ]] || die "couldn't resolve $REF to a digest" ;;
esac
echo "selfhost-rerank: image $PINNED"

W=$(sha256sum "$SB_RERANK_GGUF" | cut -d' ' -f1)
"$DOCKER" volume create --label com.docker.compose.project=sb-selfhost --label com.docker.compose.volume=models sb-selfhost_models >/dev/null
"$DOCKER" run --rm -u 0 -v sb-selfhost_models:/dst -v "$(hostpath "$(cd "$(dirname "$SB_RERANK_GGUF")" && pwd)"):/m:ro" "$HELPER" \
  sh -c "cp '/m/$(basename "$SB_RERANK_GGUF")' /dst/rerank.gguf && chown 65532:65532 /dst/rerank.gguf && chmod 0444 /dst/rerank.gguf" >/dev/null

"$DOCKER" rm -f sb-rerank-gate >/dev/null 2>&1 || true
"$DOCKER" run -d --rm --name sb-rerank-gate -u 65532:65532 --read-only -p 127.0.0.1:18085:8080 -v sb-selfhost_models:/models:ro \
  "$PINNED" --host 0.0.0.0 --port 8080 -m /models/rerank.gguf --reranking --no-webui >/dev/null
trap '"$DOCKER" rm -f sb-rerank-gate >/dev/null 2>&1 || true' EXIT
for _ in $(seq 60); do "$CURL" -sf http://127.0.0.1:18085/health >/dev/null 2>&1 && break; sleep 2; done
GOT=$("$CURL" -sf -H 'Content-Type: application/json' http://127.0.0.1:18085/v1/rerank -d \
  '{"model":"'"$SB_RERANK_ID"'","query":"What is the vault code for the archive room?","documents":["The canteen opens at eight.","The vault code for the archive room is K204317.","Printers take A3 paper."]}') ||
  die "the server didn't rerank the probe"
BEST=$(echo "$GOT" | python3 -c 'import json,sys; r=json.load(sys.stdin).get("results",[]); print(max(r,key=lambda x:x["relevance_score"])["index"] if r else -1)')
[ "$BEST" = 1 ] || die "the reranker didn't put the answering passage first; the cell keeps no reranker"
"$DOCKER" rm -f sb-rerank-gate >/dev/null
trap - EXIT

cat >"$DIR/rerank.json" <<JSON
{
  "model": "$SB_RERANK_ID",
  "weights_sha256": "$W",
  "image": "$PINNED"
}
JSON
echo "selfhost-rerank: the probe was ordered right; adding the rerank profile (weights sha256:$W)"
exec bash tools/selfhost/selfhost.sh up
