# syntax=docker/dockerfile:1
# ---- tahap build: biner statis, tanpa CGO ----
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /out/server ./cmd/server \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /out/artisan ./cmd/artisan \
 && mkdir -p /out/storage/app/public /out/storage/app/private

# ---- tahap akhir: distroless, tanpa shell, berjalan sebagai non-root (uid 65532) ----
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/server /out/artisan /app/
COPY --from=build --chown=65532:65532 /out/storage /app/storage
ENV PORT=8000 STORAGE_PATH=/app/storage TZ=Asia/Jakarta
EXPOSE 8000
HEALTHCHECK --interval=15s --timeout=5s --start-period=20s --retries=3 CMD ["/app/server", "healthcheck"]
ENTRYPOINT ["/app/server"]
