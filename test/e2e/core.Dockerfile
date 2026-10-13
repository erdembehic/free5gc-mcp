# free5gc control-plane NFs (no UPF) for the MCP end-to-end test; built by build-core.sh.
FROM alpine:3.22
RUN apk --no-cache add curl openssl
WORKDIR /free5gc
COPY bin ./bin
COPY config ./config
COPY cert ./cert
COPY start-core.sh ./start-core.sh
ENTRYPOINT ["/free5gc/start-core.sh"]
