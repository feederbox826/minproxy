FROM golang:alpine AS builder
WORKDIR /build
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 go build -ldflags="-s -w"

FROM scratch
EXPOSE 8080 8081
COPY --from=builder /build/miniproxy /miniproxy

ENTRYPOINT ["/miniproxy"]