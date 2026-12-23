FROM golang:1.24-bookworm AS build
WORKDIR /src
COPY go.mod ./
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/softvideo ./cmd/softvideo && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/softvideo-mcp ./cmd/softvideo-mcp && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/softvideo-render ./cmd/softvideo-render && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/softvideo-health ./cmd/softvideo-health && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/softvideo-watermark ./cmd/softvideo-watermark

FROM ubuntu:24.04
ARG SOFTVIDEO_SOURCE_SHA=local
LABEL org.opencontainers.image.source="https://github.com/Softdown-prog/SoftVideo-Engine" \
      org.opencontainers.image.revision="$SOFTVIDEO_SOURCE_SHA"
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ffmpeg fonts-dejavu-core ca-certificates && \
    rm -rf /var/lib/apt/lists/* && \
    groupadd -g 10001 softvideo && useradd -u 10001 -g 10001 -M -s /usr/sbin/nologin softvideo && \
    install -d -o 10001 -g 10001 -m 0700 /data /data/media /data/jobs
COPY --from=build /out/ /usr/local/bin/
ENV SOFTVIDEO_MEDIA_DIR=/data/media SOFTVIDEO_JOBS_DIR=/data/jobs SOFTVIDEO_BIND=0.0.0.0:8080
USER 10001:10001
WORKDIR /data
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 CMD ["/usr/local/bin/softvideo-health"]
ENTRYPOINT ["/usr/local/bin/softvideo"]
