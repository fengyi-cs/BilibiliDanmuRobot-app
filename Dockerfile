FROM node:18-alpine AS webbuild
WORKDIR /src/frontend
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN corepack enable && pnpm install --frozen-lockfile
COPY frontend/ ./
RUN pnpm build:web

FROM golang:1.24-alpine AS gobuild
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/BilibiliDanmuRobot ./cli

FROM alpine:3.20
WORKDIR /app/data
COPY --from=gobuild /out/BilibiliDanmuRobot /app/BilibiliDanmuRobot
COPY --from=webbuild /src/frontend/dist-web /app/web
COPY etc /app/etc
COPY docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod +x /app/BilibiliDanmuRobot /app/docker-entrypoint.sh
ENV BDR_DATA_DIR=/app/data
ENV BDR_WEB_DIR=/app/web
EXPOSE 9876
ENTRYPOINT ["/app/docker-entrypoint.sh"]
CMD ["/app/BilibiliDanmuRobot", "api", "serve", "--data-dir", "/app/data"]
