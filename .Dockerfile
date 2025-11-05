FROM golang:1.24.4-alpine3.22 AS builder
WORKDIR /builder
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o runner main.go

FROM alpine:3.22
WORKDIR /runner
COPY --from=builder /builder/runner ./runner

ENTRYPOINT ["./runner"]