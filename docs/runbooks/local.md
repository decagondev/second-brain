---
title: Run it on your machine
summary: The whole system on one machine with make local, against Ollama's glm-5.2:cloud by default or any provider, with a seeded company, offline mode, a web dev loop and the same stack in containers. Every block marked run is run by CI.
---

# Run it on your machine

`make local` brings up the whole system on one machine: Postgres with pgvector, the development sign-in, `sb-api`, `sb-ingest`, `sb-jobs` and the web UI, against a real model, with a made-up company to ask about (sb-models(7); SB-9201 to SB-9207). It runs in WSL on Windows, or on Linux or macOS.

By default the model is Ollama's `glm-5.2:cloud` and the embedder Ollama's `nomic-embed-text`. Ollama runs the embedder on your machine and forwards `glm-5.2:cloud` to its own servers, so your questions and the passages in them leave the machine; `make local OFFLINE=1` keeps everything on it.

Every block below marked `run` is run in order by CI (`tools/check/runbook_run.py`) against a recorded Ollama, so a renamed target or a changed flag fails the build.

## What you need

On Windows, everything but Ollama runs inside WSL 2 (Ubuntu 24.04 is what this is tested on). Ollama runs on Windows.

### Install Go

Go 1.24, with `GOTOOLCHAIN=local`:

```sh
sudo apt install -y golang-1.24 && export PATH=/usr/lib/go-1.24/bin:$PATH GOTOOLCHAIN=local
```

### Install Node

Node 22, for the web UI:

```sh
curl -fsSL https://deb.nodesource.com/setup_22.x | sudo -E bash - && sudo apt install -y nodejs
```

### Install Postgres

Postgres 17, its socket at `/var/run/postgresql`, a role for your user:

```sh
sudo apt install -y postgresql-17 && sudo service postgresql start && sudo -u postgres createuser -s "$USER"
```

### Install pgvector

```sh
sudo apt install -y postgresql-17-pgvector
```

### Install Ollama

Install Ollama for Windows (or Linux or macOS) from ollama.com and start it. For `glm-5.2:cloud`, sign in to Ollama once (`ollama signin`), since cloud models need an account.

### Ollama from WSL

WSL reaches Windows at the address of its default route, not at `localhost`. Ollama on Windows listens only on its own loopback unless told otherwise, so set the user environment variable `OLLAMA_HOST` to `0.0.0.0`, quit Ollama from the tray and start it again. If `sb local doctor` still can't reach it, let WSL through the Windows firewall on TCP port 11434. `make local` finds Ollama at `127.0.0.1`, at the Windows host, or at `host.docker.internal`, in that order; `SB_OLLAMA=http://HOST:11434` names it.

### Pull the models

```sh
ollama pull glm-5.2:cloud && ollama pull nomic-embed-text
```

For offline use, also pull a model that runs on your machine, such as `llama3.1:8b`.

### Disk space

The database, the index and the web build need about 2 GB free in your home directory.

## Bring it up

From the repository, in WSL:

```sh run
make local
```

It runs `sb local doctor` first and stops on anything that would break, each with its fix. Then it builds the services and the web UI, makes the database `sb_local`, writes the cell's configuration to `~/.sb-local/cell.json`, gates the model (below), starts everything, and adds the company's people. The first run takes a few minutes; later runs only start what's stopped.

```sh run
curl -fs http://127.0.0.1:8080/readyz
```

### Ports in use

The api listens on 8080 and the sign-in on 8081. If something else has them, stop it, run `make local-stop` if it's an earlier `make local`, or pick other ports with `SB_LOCAL_PORT=9080 make local`.

## Sign in

Open `http://127.0.0.1:8081/dev/pick` in your browser and pick who you are. The sign-in has no passwords and answers only your own machine. The people are made up:

| Person | What they do | What they can read |
|---|---|---|
| Ann | operations director and the cell's admin (`/?admin` is the console) | everything |
| Ola | operations duty manager, steward of operations | the handbook, operations, the night shift |
| Noor | a new joiner on the night shift | the handbook, operations, the night shift |
| Sam | support agent | the handbook, operations, support |
| Sue | support lead, steward of support | the handbook, operations, support |
| Farah | finance lead, steward of finance | the handbook, operations, finance |

The documents are in `examples/local/share`; each folder's readers are in its `.acl`.

## The first question

Signed in as Sam, ask "What do we do when a shipment is late?". The answer cites `operations/late-shipment-procedure.md`. `examples/local/questions.json` has ten more, each with the person who'd ask it. As Sue, "What is the Q4 fleet budget?" finds nothing: finance's documents are finance's.

```sh run
make local-seed
```

`make local-seed` adds the people again, and changes nothing for those already there.

## The gate

No model answers until it has passed the eval gate on this cell (LAW-49; sb-models(7), The gate). `make local` runs `sb model gate` the first time, which asks the model a hundred or so questions and takes a few minutes on `glm-5.2:cloud`. A model that fails it still starts the cell, but answers give the passages you can open and no answer written, and the console's health names the fix. `SB_LOCAL_GATE=later make local` starts without gating; gate it whenever you like:

```sh
bin/sb model gate --config ~/.sb-local/cell.json
```

```sh
bin/sb model check --config ~/.sb-local/cell.json
```

`sb model check` says what's wrong with a model: its key, whether it's pulled, whether it answers and in JSON, its speed, price and gate.

### The model answers

If the doctor says the model doesn't answer, try it on the Windows side with `ollama run glm-5.2:cloud`. A cloud model that says it needs an account needs `ollama signin`. A thinking model whose reasoning can't be turned off may answer nothing; pick another model.

## Switch provider

Any provider sb-models(7) names: set its key in the environment, its price in dollars per million tokens, and the model:

```sh
export XAI_API_KEY=… && SB_LOCAL_PROVIDER=xai SB_LOCAL_MODEL=grok-4 SB_LOCAL_PRICE=3,15 make local
```

The same goes for `anthropic` (`ANTHROPIC_API_KEY`), `openai` (`OPENAI_API_KEY`), `groq` (`GROQ_API_KEY`), `openrouter` (`OPENROUTER_API_KEY`), `mistral`, `deepseek`, `gemini`, `together`, `fireworks` and `cerebras`. A provider on your machine needs no key or price: `SB_LOCAL_PROVIDER=ollama SB_LOCAL_MODEL=llama3.1:8b`, or `llamacpp`, `vllm` or `lmstudio` on their usual ports. The key is read from the environment at every call and is never written to the configuration, a log or a trace. Each new model is gated before it answers.

## Offline

```sh
make local OFFLINE=1
```

Only models that run on your machine (`llama3.1:8b` by default; `SB_LOCAL_MODEL` for another you've pulled) and the embedder on it. The cell's `model.region` is `this-machine`, so a cloud model or a hosted provider is refused before the cell starts, and no call can leave (LAW-33). The web UI says "Offline: nothing leaves this machine". Small models may fail the gate; then answers give passages.

## Change the web, see it

With `make local` running:

```sh
make local-web
```

The web UI runs on Vite at `http://127.0.0.1:5173` with hot reload; sign-in and every API call go to the local cell. Sign in once at the picker; the session carries over.

## Containers instead

The same defaults in Docker Desktop, as a self-hosted box (sb-selfhost(7)):

```sh
SB_MODEL_PROVIDER=ollama SB_SHARE=$PWD/examples/local/share make selfhost
```

The containers reach Ollama on the host at `host.docker.internal`. A model gated by `make local` is carried into the box; otherwise asks give passages until it's gated. `SB_MODEL_ID` names another model.

## Stop and start afresh

```sh run
make local-stop
```

```sh run
make local-reset
```

`make local-reset` also deletes the database and `~/.sb-local`, gate records included.
