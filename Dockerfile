# syntax=docker/dockerfile:1

# 1. Build the React app.
FROM node:24-alpine AS web
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# 2. Build the Go binary with the app embedded (pure Go SQLite, no CGO).
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/frontend/dist ./frontend/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/exp-tracker .

# 3. Small runtime image, non-root, data in /data.
FROM alpine:3
RUN apk add --no-cache tzdata ca-certificates \
 && adduser -D -H -u 10001 app \
 && mkdir /data && chown app /data
COPY --from=build /out/exp-tracker /usr/local/bin/exp-tracker
USER app
WORKDIR /data
VOLUME /data
EXPOSE 8080
ENV TZ=Europe/Tirane
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s \
  CMD wget -qO- http://127.0.0.1:8080/api/v1/config >/dev/null || exit 1
ENTRYPOINT ["exp-tracker"]
CMD ["serve", "-addr", "0.0.0.0:8080", "-db", "/data/expenses.db"]
