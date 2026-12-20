# syntax=docker/dockerfile:1
# goose-operator image: pure-Go, static, distroless, non-root.
#
# The operator embeds the built web apps (FR-7), so run `task embed` before
# building from a checkout (`task image:operator` does this for you).
FROM --platform=$BUILDPLATFORM golang:1.27 AS build
ARG TARGETOS TARGETARCH
ARG VERSION=dev
ARG COMMIT=none
ARG DATE=unknown
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w \
      -X github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo.Version=${VERSION} \
      -X github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo.Commit=${COMMIT} \
      -X github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo.Date=${DATE}" \
      -o /out/goose-operator ./cmd/goose-operator

FROM gcr.io/distroless/static-debian12:nonroot
ARG VERSION=dev
LABEL org.opencontainers.image.title="goose-operator" \
      org.opencontainers.image.source="https://github.com/ben-coeppicus/goose-in-the-cluster" \
      org.opencontainers.image.version="${VERSION}"
COPY --from=build /out/goose-operator /goose-operator
USER 65532:65532
EXPOSE 8080 8081 8082
ENTRYPOINT ["/goose-operator"]
