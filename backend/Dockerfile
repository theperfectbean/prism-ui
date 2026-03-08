FROM golang:1.23-alpine AS builder

RUN apk add --no-cache gcc musl-dev
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o /bin/prism ./cmd/prism

FROM alpine:latest

RUN apk add --no-cache ca-certificates wget
RUN adduser -D -u 10001 prism

COPY --from=builder /bin/prism /bin/prism

USER prism
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=20s --retries=3 \
  CMD wget -qO- http://localhost:8080/api/health || exit 1

ENTRYPOINT ["/bin/prism"]
