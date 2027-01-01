# 1. Build the Angular app
FROM node:22-slim AS web
WORKDIR /web
ENV CYPRESS_INSTALL_BINARY=0
COPY frontend-dev/package.json frontend-dev/package-lock.json ./
RUN npm ci
COPY frontend-dev/ ./
ARG NG_APP_PUBLIC_STOCKDATA_URL
ARG NG_APP_PUBLIC_STOCKDATA_KEY
ARG NG_APP_PUBLIC_ALPHA_URL
ARG NG_APP_PUBLIC_ALPHA_KEY
ENV NG_APP_BACKEND_URL=/api/v1/
RUN npx ng build

# 2. Build the Go server
FROM golang:1.25-alpine AS api
WORKDIR /src
COPY backend-dev/go.mod backend-dev/go.sum ./
RUN go mod download
COPY backend-dev/ ./
RUN CGO_ENABLED=0 go build -o /server .

# 3. Small runtime image
FROM alpine:3.22
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=api /server ./server
COPY --from=web /web/dist/frontend/browser ./web
ENV STATIC_DIR=/app/web GIN_MODE=release
CMD ["./server"]