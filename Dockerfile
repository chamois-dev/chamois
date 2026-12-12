FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev

RUN CGO_ENABLED=0  \
    GOOS=${TARGETOS} \
    GOARCH=${TARGETARCH} \
    go build -ldflags "-X github.com/chamois-dev/chamois/internal/app.Version=${VERSION}"  \
    -o chamois ./cmd/chamois/main.go

FROM alpine:3.21

RUN apk update && apk upgrade --no-cache

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /app/chamois /app/chamois

ENTRYPOINT ["/app/chamois"]
