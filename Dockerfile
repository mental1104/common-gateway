# syntax=docker/dockerfile:1.7

# common 由当前仓库的 Git submodule 固定到准确 commit。
# 构建前必须执行 git submodule update --init --recursive。
FROM scratch AS common-source
COPY common /common

FROM gcc:14-bookworm AS native-builder
WORKDIR /src
COPY wrappers/native/include/common_gateway_abi.h /src/include/common_gateway_abi.h
COPY wrappers/native/example/example.c /src/example.c
RUN cc -std=c11 -O2 -fPIC -Wall -Wextra -Werror \
    -I/src/include -shared /src/example.c -o /out/libgateway_example.so

FROM golang:1.22-bookworm AS go-builder
WORKDIR /src
COPY go.mod ./
COPY --from=common-source /common/golang /src/common/golang
RUN test -f /src/common/golang/go.mod
COPY cmd ./cmd
COPY internal ./internal
RUN go test ./... \
    && go test -tags commonrepo ./... \
    && CGO_ENABLED=1 go build -tags commonrepo -trimpath -ldflags="-s -w" -o /out/gateway ./cmd/gateway

FROM debian:bookworm-slim AS runtime
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates nginx-light python3-minimal tini \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --uid 1104 --create-home --home-dir /home/gateway gateway

COPY --from=common-source /common /opt/common
COPY --from=go-builder /out/gateway /usr/local/bin/gateway
COPY --from=native-builder /out/libgateway_example.so /opt/gateway/lib/libgateway_example.so
COPY configs /opt/gateway/configs
COPY wrappers/python /opt/gateway/wrappers/python
COPY web /usr/share/nginx/html
COPY deploy/nginx.conf /etc/nginx/nginx.conf

ENV GATEWAY_BACKEND_ADDRESS=127.0.0.1:18080 \
    GATEWAY_PUBLIC_ADDRESS=0.0.0.0:8080 \
    GATEWAY_TOOLS_FILE=/opt/gateway/configs/tools.json \
    GATEWAY_MAX_UPLOAD_BYTES=16777216 \
    GOMAXPROCS=1 \
    GOMEMLIMIT=96MiB \
    MALLOC_ARENA_MAX=2 \
    PYTHONPATH=/opt/common/python:/opt/gateway/wrappers/python \
    PYTHONDONTWRITEBYTECODE=1

WORKDIR /opt/gateway
USER gateway
EXPOSE 8080
STOPSIGNAL SIGTERM
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/usr/local/bin/gateway", "healthcheck", "http://127.0.0.1:18080/api/v1/healthz"]
ENTRYPOINT ["/usr/bin/tini", "--", "/usr/local/bin/gateway"]
CMD ["serve-all"]
