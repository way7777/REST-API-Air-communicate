FROM golang:1.27.3 AS build

WORKDIR /workspace

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath -o /out/aviamess .

FROM alpine:3.22

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=build /out/aviamess /app/aviamess

USER 65532:65532

EXPOSE 8080

ENTRYPOINT ["/app/aviamess"]
