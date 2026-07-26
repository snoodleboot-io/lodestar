GO ?= go
# Go module root in the multi-language monorepo (.prompticorn spec).
API ?= backend/api
export GOPROXY ?= off
export GOFLAGS ?= -mod=mod

.PHONY: build test vet fmt demo serve ci
build:   ; $(GO) -C $(API) build ./...
test:    ; $(GO) -C $(API) test ./...
vet:     ; $(GO) -C $(API) vet ./...
fmt:     ; gofmt -w $(API)
demo:    ; $(GO) -C $(API) run ./cmd/lodestar demo
eval:    ; $(GO) -C $(API) run ./cmd/lodestar eval
serve:   ; $(GO) -C $(API) run ./cmd/lodestar serve
ci: build vet test
	@gofmt -l $(API) | (grep . && (echo "gofmt needed"; exit 1)) || echo "fmt clean"

.PHONY: docker-build docker-run
docker-build: ; docker build -t lodestar:dev .
docker-run:   ; docker run --rm -p 8080:8080 lodestar:dev

compose: ; docker compose up --build

.PHONY: web
# Dual-target UI (LDS-55): build the frontend, embed it, serve UI + API on :8080.
web:
	cd $(API)/cmd/desktop/frontend && npm install && npm run build
	rm -rf $(API)/internal/webui/dist && cp -r $(API)/cmd/desktop/frontend/dist $(API)/internal/webui/dist
	cd $(API) && go build -tags webui -o lodestar-web ./cmd/lodestar
	@echo "run: $(API)/lodestar-web serve   → http://localhost:8080"

mcp: ; $(GO) -C $(API) run ./cmd/lodestar mcp

.PHONY: desktop
# Wails desktop shell (LDS-42). Prereqs: libgtk-3-dev + libwebkit2gtk-4.1-dev,
# Node, and the wails/v2 module. The `desktop`/`production` tags are required for
# Wails to render; webkit2_41 matches Ubuntu 24.04's webkit. Launch the resulting
# binary from a normal (non-snap-confined) terminal.
desktop:
	cd $(API)/cmd/desktop/frontend && npm install && npm run build
	cd $(API) && CGO_ENABLED=1 $(GO) build -trimpath -ldflags="-s -w" -tags "desktop production wails webkit2_41" -o lodestar-desktop ./cmd/desktop
	@echo "built $(API)/lodestar-desktop — run it from a normal (non-snap) terminal"
