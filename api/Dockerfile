# syntax=docker/dockerfile:1

# Base images are pinned by digest so a rebuild can't silently pull a
# different (or tampered) image. Update the tag and digest together.

# ---- build: compile a static Go binary ----
FROM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS build
WORKDIR /src

# Download modules first so Docker can cache this layer between code changes.
COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# ---- runtime: just the binary, no shell or package manager ----
# distroless/static has CA certificates and timezone data, and the :nonroot
# tag runs as an unprivileged user.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /out/api /api
EXPOSE 8080
ENTRYPOINT ["/api"]
