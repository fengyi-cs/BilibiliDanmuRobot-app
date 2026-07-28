ARG VERSION=dev
ARG CORE_REF=unknown

FROM --platform=$BUILDPLATFORM node:22-alpine AS webbuild

# Build context is repo root (contains both app + core).
WORKDIR /src/BilibiliDanmuRobot-app/frontend-v2
COPY BilibiliDanmuRobot-app/frontend-v2/package.json BilibiliDanmuRobot-app/frontend-v2/pnpm-lock.yaml BilibiliDanmuRobot-app/frontend-v2/.npmrc ./
RUN corepack enable && pnpm install --frozen-lockfile
# Do NOT copy host node_modules into the image. Some deployments build with a
# context that already contains `frontend-v2/node_modules`, which can cause
# "cannot copy to non-directory" errors and bloats layers.
COPY BilibiliDanmuRobot-app/frontend-v2/index.html ./
COPY BilibiliDanmuRobot-app/frontend-v2/vite.config.ts ./
COPY BilibiliDanmuRobot-app/frontend-v2/tsconfig*.json ./
COPY BilibiliDanmuRobot-app/frontend-v2/public ./public
COPY BilibiliDanmuRobot-app/frontend-v2/src ./src
RUN pnpm run build

FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS gobuild

ARG TARGETOS
ARG TARGETARCH
ARG VERSION

# Keep app module root as working dir so go.mod replace "../BilibiliDanmuRobot-Core" resolves.
WORKDIR /src/BilibiliDanmuRobot-app

# Copy go.mod first for layer caching.
COPY BilibiliDanmuRobot-app/go.mod BilibiliDanmuRobot-app/go.sum ./
COPY BilibiliDanmuRobot-Core/go.mod BilibiliDanmuRobot-Core/go.sum ../BilibiliDanmuRobot-Core/
RUN go mod download

# Copy sources.
COPY BilibiliDanmuRobot-app/ ./
COPY BilibiliDanmuRobot-Core/ ../BilibiliDanmuRobot-Core/

RUN CGO_ENABLED=0 GOOS="$TARGETOS" GOARCH="$TARGETARCH" \
    go build -trimpath -ldflags "-X main.Version=$VERSION" -o /out/BilibiliDanmuRobot ./cli

FROM alpine:3.20
ARG VERSION
ARG CORE_REF
LABEL org.opencontainers.image.version="$VERSION" \
      org.opencontainers.image.bdr.core-revision="$CORE_REF"
WORKDIR /app/data
COPY --from=gobuild /out/BilibiliDanmuRobot /app/BilibiliDanmuRobot
COPY --from=webbuild /src/BilibiliDanmuRobot-app/frontend-v2/dist /app/web
COPY BilibiliDanmuRobot-app/etc /app/etc
COPY BilibiliDanmuRobot-app/scripts/docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod +x /app/BilibiliDanmuRobot /app/docker-entrypoint.sh
ENV BDR_DATA_DIR=/app/data
ENV BDR_WEB_DIR=/app/web
ENV BDR_API_ADDR=0.0.0.0:8080
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD wget --quiet --tries=1 --spider http://localhost:8080/api/healthz || exit 1
ENTRYPOINT ["/app/docker-entrypoint.sh"]
CMD ["/app/BilibiliDanmuRobot", "api", "serve", "--data-dir", "/app/data"]
