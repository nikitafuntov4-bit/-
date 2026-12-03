FROM golang:1.25-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /bookinghub ./cmd/server

FROM alpine:3.19
WORKDIR /app
COPY --from=build /bookinghub /app/bookinghub
COPY docs ./docs
RUN mkdir -p uploads/avatars uploads/resources
EXPOSE 8080
CMD ["/app/bookinghub"]
