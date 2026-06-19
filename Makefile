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

mcp: ; $(GO) -C $(API) run ./cmd/lodestar mcp
