# One command per job. `make check` is what CI runs, and it must pass on a clean clone.
include tools/versions.env
export

GO      ?= go
PY      ?= python3
LDFLAGS := -X example.com/second-brain/internal/version.Commit=$(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)

.PHONY: local local-stop local-reset local-seed local-web images selfhost selfhost-smoke selfhost-update selfhost-bundle selfhost-model selfhost-transcribe selfhost-rerank selfhost-stop selfhost-clean cell cell-stop policy integration ci-rules check build test fuzz coverage lint deps gen gen-check laws smoke regress evals examples crosscheck proofs docs diagrams web release-build lockfiles tools clean

check: gen-check lint deps build test laws smoke regress evals examples policy crosscheck ci-rules docs  ## everything that runs offline
	@echo "make check: all green"

build:                 ## compile everything; the sb binary goes to bin/
	$(GO) build ./...
	$(GO) build -ldflags "$(LDFLAGS)" -o bin/sb ./cmd/sb
	$(GO) build -ldflags "$(LDFLAGS)" -o bin/sb-api ./cmd/sb-api
	$(GO) build -ldflags "$(LDFLAGS)" -o bin/sb-ingest ./cmd/sb-ingest
	$(GO) build -ldflags "$(LDFLAGS)" -o bin/sb-jobs ./cmd/sb-jobs
	$(GO) build -ldflags "$(LDFLAGS)" -o bin/sb-updater ./cmd/sb-updater
# Coverage profiles are written only by `make coverage` (COVERAGE=1): measuring every suite
# roughly doubles make check's time, so it is its own CI job (SB-1405).
COVER = $(if $(COVERAGE),-coverpkg=./internal/core/... -coverprofile=build/cover,)
cov = $(if $(COVERAGE),$(COVER)/$(1).out,)
test:                  ## unit tests (Go and Python), under the race detector (SB-1402)
	@mkdir -p build/cover
	$(GO) test -race $(call cov,unit) ./internal/... ./cmd/... ./tests/spaces/... ./tests/groupsync/... ./tests/cell/...
	$(PY) -m unittest discover -s evals/tests -t . -q
fuzz:                  ## each fuzz target for FUZZTIME (default 30s); make check runs their corpora as tests (SB-1402)
	$(GO) test -run=^$$ -fuzz=^FuzzCheck$$ -fuzztime=$(or $(FUZZTIME),30s) ./internal/core/manifest
	$(GO) test -run=^$$ -fuzz=^FuzzCanonical$$ -fuzztime=$(or $(FUZZTIME),30s) ./internal/core/approvals
	$(GO) test -run=^$$ -fuzz=^FuzzParse$$ -fuzztime=$(or $(FUZZTIME),30s) ./internal/core/reorg
	$(GO) test -run=^$$ -fuzz=^FuzzChunksAndSecrets$$ -fuzztime=$(or $(FUZZTIME),30s) ./internal/core/ingest
	$(GO) test -run=^$$ -fuzz=^FuzzMatch$$ -fuzztime=$(or $(FUZZTIME),30s) ./internal/core/route
	$(GO) test -run=^$$ -fuzz=^FuzzUsers$$ -fuzztime=$(or $(FUZZTIME),30s) ./internal/scim
	$(GO) test -run=^$$ -fuzz=^FuzzOfficeText$$ -fuzztime=$(or $(FUZZTIME),30s) ./internal/adapters/connectors/folder
	$(GO) test -run=^$$ -fuzz=^FuzzSheetText$$ -fuzztime=$(or $(FUZZTIME),30s) ./internal/adapters/connectors/folder
	$(GO) test -run=^$$ -fuzz=^FuzzDraftSections$$ -fuzztime=$(or $(FUZZTIME),30s) ./internal/core/ask
	$(GO) test -run=^$$ -fuzz=^FuzzMaskPII$$ -fuzztime=$(or $(FUZZTIME),30s) ./internal/core/ingest
	$(GO) test -run=^$$ -fuzz=^FuzzLedgerAndPeopleText$$ -fuzztime=$(or $(FUZZTIME),30s) ./internal/core/ask
lint:                  ## gofmt + golangci-lint (includes depguard, SB-008)
	@test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt: files above need formatting"; exit 1; }
	golangci-lint run ./...
	$(PY) tools/check/decisions.py
	$(PY) tools/check/custody.py
	$(PY) tools/check/toolbus.py
	$(PY) tools/check/manual_code.py   # the manual and the code agree (SB-1404)
	$(PY) tools/check/manual_fields.py # every space and cell field in the manual, and only those (SB-9007)
	$(PY) tools/check/wallclock.py     # tests read the real clock no more than they did (SB-9001)
deps:                  ## the dependency rule, independent of the linter (SB-008)
	$(PY) tools/check/deps.py
gen:                   ## regenerate code from the manual
	$(PY) tools/gen/errs.py
gen-check:             ## generated code matches the manual (SB-006)
	$(PY) tools/gen/errs.py --check
laws:                  ## law tests; expected-red laws must fail for the right reason (SB-010)
	$(PY) tools/check/laws.py
smoke:                 ## black-box smoke tests of the sb binary (SB-016)
	$(GO) test -count=1 ./tests/smoke/...   # never cached: it runs the freshly built bin/sb (BUG-0008)
	@mkdir -p build/cover
	$(GO) test $(call cov,canary) ./tests/canary/...   # the CI secret scan with planted canaries (SB-411)
	$(GO) test $(call cov,backup) ./tests/backup/...   # backup 3-2-1 and the restore drill (SB-412)
	$(GO) test $(call cov,gameday) ./tests/gameday/...  # the DR game day rehearsed on local adapters (SB-613)
	$(GO) test $(call cov,handoff) ./tests/handoff/...  # the hand-off game day rehearsed end to end (SB-710)
coverage:              ## every core package above its floor, over every Go suite (SB-1405); its own CI job
	rm -rf build/cover
	$(MAKE) build test laws smoke COVERAGE=1
	$(PY) tools/check/coverage.py
bench:                 ## the code-only parts at the scale fixture's size against their budgets, and their benchmarks (SB-9006); its own CI job
	SB_BENCH=1 $(GO) test -count=1 -run '^TestBudgetsAtScale$$' -bench 'AtScale$$' -benchtime 3x ./internal/core/ask/
flaky:                 ## the cell and law suites FLAKY_COUNT times (default 20), shuffled, under the race detector (SB-9001); a nightly CI job
	$(GO) test -race -shuffle=on -count=$(or $(FLAKY_COUNT),20) ./tests/cell/... ./laws/...
regress:               ## one test per bug, forever (SB-016)
	@if ls tests/regress/*_test.go >/dev/null 2>&1; then $(GO) test ./tests/regress/...; fi
	$(PY) -m unittest discover -s tests/regress -p "test_*.py" -q
evals:                 ## eval harness: mock smoke, citation suite on the local cell, tenant suites (SB-015, SB-309)
	$(PY) -m evals run evals/suites/smoke.yaml --model mock
	@rm -rf build/evals
	$(PY) -m evals run evals/suites/permission.yaml evals/suites/citation.yaml evals/suites/injection.yaml evals/suites/refusal.yaml evals/suites/regression.yaml evals/suites/space-leak.yaml evals/suites/space-redteam.yaml evals/suites/table.yaml evals/suites/agent-*.yaml evals/suites/template-*.yaml --model extractive --results build/evals --release rel_local
	$(PY) -m evals gate build/evals/rel_local
	$(PY) -m evals run evals/suites/permission.yaml evals/suites/citation.yaml evals/suites/injection.yaml evals/suites/refusal.yaml evals/suites/regression.yaml evals/suites/space-leak.yaml evals/suites/space-redteam.yaml evals/suites/table.yaml evals/suites/agent-*.yaml evals/suites/template-*.yaml --model extractive --results build/evals --release rel_local_small   # the small tier (SB-4405)
	$(PY) -m evals gate build/evals/rel_local_small
	$(GO) run ./cmd/sb agents lint   # every agent definition, before a release is gated (SB-4403)
	@for t in tenants/*/; do $(PY) -m evals run --tenant-dir $$t --model extractive || exit 1; done
	@! $(PY) -m evals run evals/suites/citation.yaml --model misattributing >/dev/null 2>&1 || { echo "evals: a misattributing model passed the citation suite"; exit 1; }
	@echo "evals: the misattributing model fails the citation suite, as it must"
	$(PY) tools/check/evals_red.py   # suites red on purpose fail only as expected (SB-807)
examples:              ## manual and example files are valid (SB-009)
	$(PY) tools/check/examples.py
	$(PY) tools/check/runbook.py
	$(PY) tools/check/runbook_run.py   # the local runbook names only what exists (SB-9204)
	$(PY) tools/check/findings.py   # no open critical or high pen-test finding (SB-612)
policy:                ## policies validate, every permit is tenant-scoped (SB-112)
	$(PY) tools/check/policy.py
crosscheck:            ## Python mirror of the TLA+ models (not a substitute for TLC)
	$(PY) proofs/crosscheck.py
proofs: tools          ## TLC + Alloy, then mutation checks (SB-011..013, SB-705)
	tools/ci/proofs.sh
	$(PY) tools/ci/mutations.py
docs:                  ## build the site and check every link (SB-002, SB-009)
	$(PY) tools/site/build.py
	$(PY) tools/check/links.py site
	$(PY) tools/check/site_current.py   # the committed site keeps up with the waves (SB-8204)
diagrams:              ## render every Mermaid diagram headless (SB-009; needs playwright + npm)
	$(PY) tools/check/diagrams.py site
web:                   ## web UI: typecheck, tests (LAW-14 rendering, axe) and build; needs Node 22 (SB-307)
	npm ci --prefix web --no-audit --no-fund
	npm run --prefix web build
	npm test --prefix web
lockfiles:             ## regenerate go.sum, vendor/ and web/package-lock.json (SB-505); review the diff
	$(GO) mod tidy
	$(GO) mod vendor
	npm install --prefix web --package-lock-only --no-audit --no-fund
COMMIT_TIME := $(shell git show -s --format=%cI HEAD 2>/dev/null || echo 1970-01-01T00:00:00Z)
COMMIT_DAY  := $(shell git show -s --format=%cs HEAD 2>/dev/null || echo 1970-01-01)
release-build:         ## reproducible build twice, SBOM and bundle into build/release (SB-504)
	tools/ci/repro.sh build/release
	$(GO) run ./tools/release/sbom --binary build/release/a/sb --npm web/package-lock.json --created $(COMMIT_TIME) --out build/release/sbom.spdx.json
	@rm -rf build/release/agents && mkdir -p build/release/agents/prompts build/release/agents/evals   # for sb release notes (SB-4402)
	cp internal/core/ask/agents.json build/release/agents/ && cp internal/core/prompts/set/*.md build/release/agents/prompts/
	-cp build/evals/rel_local/*.json build/release/agents/evals/ 2>/dev/null
	$(GO) run ./tools/release/bundle --artefact sb=build/release/a/sb --artefact sbom=build/release/sbom.spdx.json --created $(COMMIT_DAY) --out build/release/bundle.json --digest-out build/release/sign.txt
integration:           ## adapter tests against real services; needs SB_TEST_POSTGRES_DSN (SB-105)
	@test -n "$$SB_TEST_POSTGRES_DSN" || { echo "integration: set SB_TEST_POSTGRES_DSN"; exit 1; }
	$(GO) test -count=1 ./internal/adapters/postgres/...
	$(GO) test -count=1 -run WholeCell ./tests/cell/...   # a whole cell on Postgres, end to end (SB-1508)
images:                ## one image per cell service (SB-1601); DOCKER names the Docker command
	bash tools/selfhost/images.sh
selfhost:              ## a self-hosted cell in containers that mirror GCP (sb-selfhost(7), SB-1602)
	bash tools/selfhost/selfhost.sh up
selfhost-smoke:        ## check a running self-hosted cell from outside (SB-1601, SB-1602)
	bash tools/selfhost/smoke.sh
selfhost-update:       ## one upgrade: the updater admits the channel's release, the host starts it (SB-1604)
	bash tools/selfhost/update.sh
selfhost-bundle:       ## an offline install bundle: every image and the install files (SB-1605)
	bash tools/selfhost/bundle.sh
selfhost-model:        ## the model profile: a local model and embedder, gated, then the cell switched to them (SB-1710)
	bash tools/selfhost/model.sh
selfhost-transcribe:   ## the transcribe profile: whisper.cpp on the box, its sample heard, then the cell given it (SB-6102)
	bash tools/selfhost/transcribe.sh
selfhost-rerank:       ## the rerank profile: a reranking model on the box, its probe ordered right, then the cell given it (SB-6302)
	bash tools/selfhost/rerank.sh
selfhost-stop:
	bash tools/selfhost/selfhost.sh stop
selfhost-clean:        ## stop the self-hosted cell and delete its volumes
	bash tools/selfhost/selfhost.sh clean
local:                 ## the whole system on this machine against Ollama, seeded (SB-9201; docs/runbooks/local.md)
	OFFLINE=$(OFFLINE) bash tools/local/local.sh up
local-stop:            ## stop make local
	bash tools/local/local.sh stop
local-reset:           ## stop make local and delete its database and ~/.sb-local
	bash tools/local/local.sh reset
local-seed:            ## provision make local's seeded people again (SB-9203)
	OFFLINE=$(OFFLINE) bash tools/local/local.sh seed
local-web:             ## the web UI with hot reload against make local's cell (SB-9206)
	npm --prefix web run dev -- --host 127.0.0.1
cell:                  ## a whole cell on this machine against local Postgres (SB-1508); make cell-stop stops it
	bash tools/cell/cell.sh
cell-stop:
	bash tools/cell/cell.sh stop
tools:                 ## fetch pinned tool jars and verify checksums
	tools/ci/fetch_tools.sh
clean:
	rm -rf bin tools/vendor
ci-rules:              ## the manual-diff rule behaves as specified (SB-007)
	tools/ci/test_manual_diff.sh
