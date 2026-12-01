# How Docker builds the backend image.

# Step 1: compile main.go using an image that has Go installed.
FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN go build -o /backend .

# Step 2: copy only the compiled program into a small Linux image, and run it.
FROM alpine:3.20
COPY --from=build /backend /backend
ENTRYPOINT ["/backend"]
