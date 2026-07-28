# syntax=docker/dockerfile:1.7
#
# KubeFlare ships as a TUI; this image is provided so the binary can be
# run inside a pod (e.g. for screen-sharing a session) and as the basis
# for goreleaser's docker artifact. The container does not include a
# terminal by default — `docker run -it kubeflare` will work but assumes
# the host has one.
#
# Build:
#   docker build -t kubeflare:dev .
#
# Run:
#   docker run --rm -it -v ~/.kube:/home/kubeflare/.kube:ro kubeflare:dev
#
# The image uses distroless for the runtime to keep the surface area small.
# We can't use scratch because the binary needs /etc/passwd for the
# non-root user.

ARG GO_VERSION=1.25
FROM golang:${GO_VERSION}-alpine AS build
WORKDIR /src

# Cache go.mod/go.sum first.
COPY go.mod go.sum ./
RUN go mod download

# Build.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w -X github.com/raihankhan/kubeflare/pkg/version.Version=$(cat VERSION 2>/dev/null || echo dev)" \
    -o /out/kubeflare ./cmd/kubeflare

# Runtime — distroless + ca-certificates for TLS to the API server.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/kubeflare /usr/local/bin/kubeflare

# The nonroot user in distroless-static has uid 65532. Most k8s
# distributions honour that; if you need a different uid, override with
# `--user`.
USER 65532:65532
WORKDIR /home/nonroot
ENV KUBEFLARE_CONFIG_DIR=/home/nonroot/.config/kubeflare

ENTRYPOINT ["/usr/local/bin/kubeflare"]