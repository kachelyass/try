FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/marketplace-integration-service ./cmd/marketplace-integration-service

FROM alpine:3.22
RUN adduser -D -H app
USER app
WORKDIR /app
COPY --from=build /out/marketplace-integration-service /app/marketplace-integration-service
COPY config /app/config
EXPOSE 8080 9090 9100 6060
ENTRYPOINT ["/app/marketplace-integration-service"]
