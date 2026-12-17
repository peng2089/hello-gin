# 多阶段构建：通过 --build-arg SERVICE=mini-api / admin-api 选择入口
FROM golang:1.21-alpine AS builder
ARG SERVICE=mini-api
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/app ./cmd/${SERVICE}

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=builder /out/app /app/app
USER appuser
EXPOSE 8080
ENTRYPOINT ["/app/app"]
