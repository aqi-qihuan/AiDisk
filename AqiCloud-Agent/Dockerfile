FROM golang:1.27.5-alpine AS builder

WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOFLAGS='-trimpath -tags=netgo' \
    go build -ldflags='-s -w' -o /out/agentpan ./cmd/server

FROM alpine:3.25.1
RUN apk --no-cache add ca-certificates tzdata wget \
 && cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
 && echo Asia/Shanghai > /etc/timezone \
 && apk del tzdata \
 && addgroup -S app && adduser -S app -G app \
 && mkdir -p /app && chown app:app /app
USER app
WORKDIR /app
COPY --from=builder --chown=app:app /out/agentpan /usr/local/bin/agentpan
EXPOSE 9090
CMD ["/usr/local/bin/agentpan"]
