# syntax=docker/dockerfile:1

# Build frontend assets (Inertia + React -> public/build)
FROM node:22-slim AS assets
WORKDIR /build
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
# Public Pusher values, read at build time. Empty values turn live updates off.
ARG VITE_PUSHER_APP_KEY=""
ARG VITE_PUSHER_APP_CLUSTER=""
RUN npm run build

# Build the Go binary (CGO-free: modernc.org/sqlite)
FROM golang:1.27-bookworm AS app
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=assets /build/public ./public
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && useradd -r -u 10001 app
WORKDIR /app
# A recursive chown would copy every file into one more layer to push.
COPY --chown=app:app --from=app /out/app ./app
COPY --chown=app:app public ./public
COPY --chown=app:app --from=assets /build/public/build ./public/build
COPY --chown=app:app --chmod=755 docker-entrypoint.sh ./docker-entrypoint.sh
RUN mkdir -p storage/framework/sessions storage/logs \
    && chown app:app . \
    && chown -R app:app storage
USER app

ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8080 \
    REVERB_SERVER_PORT=8081 \
    APP_ENV=production \
    APP_DEBUG=false \
    LOG_CHANNEL=stderr \
    LOG_FORMAT=json

EXPOSE 8080
ENTRYPOINT ["./docker-entrypoint.sh"]
