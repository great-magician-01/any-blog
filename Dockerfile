# ---------- frontend build ----------
FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# ---------- backend build ----------
FROM golang:1.25.5-alpine AS api
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/any-blog ./cmd/server

# ---------- runtime ----------
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata wget \
 && adduser -D -u 10001 app \
 && mkdir -p /app/data/uploads \
 && chown -R app:app /app
WORKDIR /app
COPY --from=api /out/any-blog ./any-blog
COPY --from=web /src/web/dist ./web/dist
RUN chown -R app:app /app
ENV TZ=Asia/Shanghai \
    APP_PORT=16890 \
    STATIC_DIR=/app/web/dist \
    GIN_MODE=release
USER app
EXPOSE 16890
VOLUME ["/app/data"]
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:16890/api/health >/dev/null || exit 1
ENTRYPOINT ["/app/any-blog"]
