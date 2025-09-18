FROM golang:1.21 AS build
WORKDIR /app
COPY . .
RUN go mod tidy && go build -o agent main.go

FROM debian:bullseye-slim
WORKDIR /app
COPY --from=build /app/agent .
CMD ["./agent"]
