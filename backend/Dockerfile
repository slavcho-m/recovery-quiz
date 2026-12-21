# Local development and CI only. The deployed API ships as a Lambda zip.

# Build stage: a static binary, so the runtime image needs no libc.
FROM golang:1.26 AS build
WORKDIR /src
# Dependencies first: this layer is cached until go.mod or go.sum change.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# Run stage: distroless has no shell, no package manager and no other
# binaries, so there is almost nothing in the image to attack or abuse. The
# nonroot variant runs as an unprivileged user (uid 65532), so a bug in the
# API cannot write to the image or touch the host as root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
EXPOSE 8642
ENTRYPOINT ["/api"]
