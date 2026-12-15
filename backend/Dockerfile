# Cross-compile on the build machine's architecture, then copy the static
# binary into a small per-architecture runtime image (ADR 0002).
FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS build
ARG TARGETOS TARGETARCH TARGETVARIANT
ARG VERSION=dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} CGO_ENABLED=0 \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /out/auboo ./cmd/auboo

FROM alpine:3.21
# ffmpeg/ffprobe read metadata, Chapters and Covers, and transcode for Streams.
RUN apk add --no-cache ffmpeg ca-certificates tzdata \
 && adduser -D -H -u 1000 auboo \
 && mkdir -p /data /library && chown auboo /data
COPY --from=build /out/auboo /usr/local/bin/auboo
USER auboo
ENV AUBOO_LISTEN=:8080 AUBOO_LIBRARY_DIR=/library AUBOO_DATA_DIR=/data
VOLUME ["/data"]
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://127.0.0.1:8080/api/v1/health || exit 1
ENTRYPOINT ["/usr/local/bin/auboo"]
