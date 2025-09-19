# Build stage
FROM golang:1.24 as builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/weather-api ./cmd/server

# Runtime stage
FROM gcr.io/distroless/base-debian12
COPY --from=builder /bin/weather-api /weather-api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/weather-api"]
