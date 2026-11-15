FROM golang:1.26.11-alpine AS builder

ARG VERSION=dev

WORKDIR /src
RUN apk --no-cache add ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags="-s -w -X main.version=${VERSION}" \
    -o /out/free5gc-mcp ./cmd/free5gc-mcp

FROM scratch

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /out/free5gc-mcp /free5gc-mcp

USER 1000:1000
EXPOSE 8000
ENTRYPOINT ["/free5gc-mcp"]
