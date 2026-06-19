# syntax=docker/dockerfile:1
# All-in-one image (LDS-39). The skeleton is pure-Go (no CGO), so the runtime is
# a static binary on a distroless base — small and rootless.
# NOTE: when the sqlite-vec backend (LDS-2) lands it needs CGO; switch to
#   CGO_ENABLED=1 and a glibc/musl runtime base then.

FROM golang:1.22-bookworm AS build
WORKDIR /src
# Go module lives at backend/api in the multi-language monorepo (.prompticorn spec).
COPY backend/api/ .
ENV CGO_ENABLED=0 GOPROXY=off GOFLAGS=-mod=mod
RUN go build -trimpath -ldflags="-s -w" -o /out/lodestar ./cmd/lodestar

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/lodestar /lodestar
USER nonroot
EXPOSE 8080
ENTRYPOINT ["/lodestar"]
CMD ["serve"]
