# Build stage: compile a static Go binary
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 go build -o /backend .

# Run stage: tiny image with only the binary
FROM alpine:3.20
COPY --from=build /backend /backend
EXPOSE 8080
ENTRYPOINT ["/backend"]
