FROM golang:1.21-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/server

FROM alpine:3.19

RUN addgroup -S app && adduser -S app -G app

WORKDIR /app

COPY --from=build /app/server /app/server

RUN mkdir -p /data && chown -R app:app /data
VOLUME ["/data"]

USER app

EXPOSE 8080

ENTRYPOINT ["/app/server"]
