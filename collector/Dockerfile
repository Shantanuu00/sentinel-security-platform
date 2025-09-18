FROM golang:1.21 AS build
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o collector main.go

FROM debian:bullseye-slim
WORKDIR /app
COPY --from=build /app/collector .
EXPOSE 8080
CMD ["./collector", "-dsn", "postgres://postgres:postgres@db:5432/sentinel?sslmode=disable", "-port", "8080"]
