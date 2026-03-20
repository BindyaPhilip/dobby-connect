FROM golang:1.25-alpine AS builder
WORKDIR /workspace

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /workspace/dobby-connect ./cmd

FROM gcr.io/distroless/base-debian11
WORKDIR /app

COPY --from=builder /workspace/dobby-connect .
COPY --from=builder /workspace/config.yaml.example ./config.yaml.example
COPY --from=builder /workspace/env.example ./env.example
COPY --from=builder /workspace/docs ./docs

EXPOSE 26601

ENTRYPOINT ["./dobby-connect"]
