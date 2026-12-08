FROM golang:1.27.4-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/auth_service .

FROM alpine:3.23

RUN apk add --no-cache ca-certificates
WORKDIR /app

COPY --from=builder /out/auth_service ./auth_service

EXPOSE 6093
ENTRYPOINT ["./auth_service"]
