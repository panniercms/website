# syntax=docker/dockerfile:1

# panniercms.com as one static binary on Alpine, run as a user that is not
# root. Everything the site serves is in the binary (views, styles, fonts,
# the guides, the seed); /data holds what changes: the SQLite database, the
# media library's files and the backups. scripts/start.sh prepares the
# database and starts the site.
#
#   docker build -t panniercms .
#   docker run -d -p 8000:8000 -v panniercms:/data --env-file .env.production panniercms
#
# The build stage runs on the builder's own architecture and compiles for
# the target's, and the last stage runs nothing, so an image for another
# architecture needs no emulation.

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS TARGETARCH
RUN apk add --no-cache tzdata
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
        go build -trimpath -ldflags="-s -w" -o /out/site . \
    && mkdir -p /out/data/storage/app/public

FROM alpine:3.23
COPY --from=build /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=build /out/site /usr/local/bin/site
COPY scripts/start.sh /usr/local/bin/start
COPY --from=build --chown=65532:65532 /out/data /data
ENV APP_ENV=production \
    APP_DEBUG=false \
    APP_BASE_PATH=/data \
    APP_CIPHER=aes-256-gcm \
    DATABASE_URL=sqlite:///data/storage/site.sqlite \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    SESSION_DRIVER=cookie \
    CACHE_STORE=memory \
    QUEUE_CONNECTION=sync \
    LOG_CHANNEL=stderr \
    OTEL_SDK_DISABLED=true \
    MAIL_MAILER=pannier
WORKDIR /data
VOLUME /data
EXPOSE 8000
USER 65532:65532
HEALTHCHECK --interval=30s --timeout=5s --start-period=60s --start-interval=2s \
    CMD wget -q -O /dev/null http://127.0.0.1:8000/up || exit 1
ENTRYPOINT ["start"]
