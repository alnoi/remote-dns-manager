FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server

FROM alpine:3.22

RUN adduser -D -H app

COPY --from=builder /out/server /usr/local/bin/server

RUN printf 'nameserver 1.1.1.1\n' > /tmp/resolv.conf && \
    chown app:app /tmp/resolv.conf

USER app
EXPOSE 8080 50051

ENV DNS_GRPC_ADDR=:50051
ENV DNS_HTTP_ADDR=:8080
ENV DNS_RESOLV_CONF=/tmp/resolv.conf

ENTRYPOINT ["/usr/local/bin/server"]
