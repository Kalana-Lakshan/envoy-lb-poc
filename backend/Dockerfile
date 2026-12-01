# Dockerfile: the recipe Docker follows to turn backend/main.go into an image.
# docker-compose.yaml says "build: ./backend", so "docker compose up --build" runs this.
# It is a MULTI-STAGE build: stage 1 compiles, stage 2 only runs the result.

# ---------- Stage 1: build ----------
# Start from an official image that has the Go compiler on Alpine Linux.
# "AS build" names this stage so stage 2 can copy files out of it.
FROM golang:1.25-alpine AS build
# All following commands run in /src inside this temporary image (created if missing).
WORKDIR /src
# Copy the module file first (Docker caches each step; unchanged steps are reused).
COPY go.mod ./
# Copy the Go source files (here only main.go).
COPY *.go ./
# Compile. CGO_ENABLED=0 = pure Go, no C libraries -> one fully static binary
# that runs on any Linux. -o /backend = write the program to the file /backend.
# "." = build the package in the current folder (/src).
RUN CGO_ENABLED=0 go build -o /backend .

# ---------- Stage 2: run ----------
# Start again from a tiny Alpine Linux (~8 MB) WITHOUT the Go compiler.
FROM alpine:3.20
# Take ONLY the compiled binary from stage 1. Everything else in stage 1 is thrown away.
COPY --from=build /backend /backend
# Documentation only: the app listens on 8080 (PORT in docker-compose.yaml).
# The real port publishing is the "ports:" section of docker-compose.yaml.
EXPOSE 8080
# The command the container runs when it starts. When it exits, the container stops.
ENTRYPOINT ["/backend"]
