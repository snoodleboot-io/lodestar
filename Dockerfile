# syntax=docker/dockerfile:1
# All-in-one image (LDS-39/LDS-40). The default build is pure-Go (no CGO): the
# vector backends (sqlite-vec/pgvector) and the go-git clone path are behind build
# tags, so this image runs the in-memory backend on a static distroless base.
# NOTE: the module now has real (tag-only) deps, so the build fetches modules via
#   the proxy. For the sqlite-vec backend (LDS-2) build with CGO_ENABLED=1,
#   -tags sqlitevec, and a glibc/musl runtime base instead of distroless/static.

FROM golang:1.25-bookworm AS build
WORKDIR /src
# Go module lives at backend/api in the multi-language monorepo (.prompticorn spec).
COPY backend/api/ .
ENV CGO_ENABLED=0 GOFLAGS=-mod=mod
RUN go build -trimpath -ldflags="-s -w" -o /out/lodestar ./cmd/lodestar

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/lodestar /lodestar
USER nonroot
EXPOSE 8080
ENTRYPOINT ["/lodestar"]
CMD ["serve"]
