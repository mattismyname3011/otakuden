# ---- Stage 1: build the app ----
FROM golang:1.26-bookworm AS build
WORKDIR /src

# Tailwind CSS standalone tool (no Node.js needed).
ARG TARGETARCH
ARG TAILWIND_VERSION=v4.3.5
RUN case "$TARGETARCH" in arm64) T=linux-arm64 ;; *) T=linux-x64 ;; esac && \
    curl -fsSL -o /usr/local/bin/tailwindcss \
      "https://github.com/tailwindlabs/tailwindcss/releases/download/${TAILWIND_VERSION}/tailwindcss-${T}" && \
    chmod +x /usr/local/bin/tailwindcss

# Download Go libraries first, so Docker can cache this step.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# templ files → Go code, then build the CSS, then the app itself.
RUN go tool templ generate && \
    tailwindcss -i web/styles/input.css -o web/static/css/app.css --minify && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/otakuden ./cmd/server && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed && \
    mkdir -p /out/uploads

# ---- Stage 2: a tiny image that only contains the app ----
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/otakuden /app/otakuden
COPY --from=build /out/seed /app/seed
COPY --from=build --chown=65532:65532 /out/uploads /app/uploads
ENV ADDR=:8080 \
    UPLOAD_DIR=/app/uploads
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/app/otakuden"]
