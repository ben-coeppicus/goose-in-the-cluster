# syntax=docker/dockerfile:1
# Example-app image (one parameterized Dockerfile for every app in apps.yaml).
#   docker build -f Dockerfile.app --build-arg APP=checkout --build-arg BIN=app \
#     --build-arg BASE_IMAGE=gcr.io/distroless/static-debian12:nonroot .
# "shell" apps (nightly-tidy, telemetry-generator) are invoked by the modules
# through /bin/sh, so they use a busybox base instead of distroless.
ARG BASE_IMAGE=gcr.io/distroless/static-debian12:nonroot
FROM --platform=$BUILDPLATFORM golang:1.27 AS build
ARG TARGETOS TARGETARCH
ARG APP
ARG BIN=app
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w" -o /out/app ./cmd/apps/${APP} \
 && if [ "${BIN}" != app ]; then cp /out/app /out/${BIN}; fi

FROM ${BASE_IMAGE}
ARG APP
ARG VERSION=dev
LABEL org.opencontainers.image.title="${APP}" \
      org.opencontainers.image.source="https://github.com/ben-coeppicus/goose-in-the-cluster" \
      org.opencontainers.image.version="${VERSION}"
COPY --from=build /out/ /usr/local/bin/
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/app"]
