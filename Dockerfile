# ---------- Stage 1: builder ----------
# Gunakan image golang resmi sebagai builder.
# ARGs memungkinkan override GO version dan target arch/os saat buildx menjalankan build.
ARG GOPROXY=https://proxy.golang.org,direct
ARG GO_VERSION=1.23.3
ARG TARGETOS=linux
ARG TARGETARCH=amd64

FROM --platform=${TARGETOS}/${TARGETARCH} golang:${GO_VERSION} AS builder

# Buat direktori kerja
WORKDIR /src

# Set module download cache location (mempercepat dan menjaga layer cache)
ENV GOPATH=/go \
    GOMODCACHE=/go/pkg/mod \
    GOPROXY=${GOPROXY}

# Salin go.mod dan go.sum dulu supaya layer cache bekerja
COPY go.mod go.sum ./

# Download dependencies (cached layer)
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

# Salin seluruh kode
COPY . .

# Build flags: disable cgo, statically link, build for linux target arch
# -trimpath dan -ldflags untuk ukuran lebih kecil
ENV CGO_ENABLED=0
RUN --mount=type=cache,target=/root/.cache/go-build \
    GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w" -o /app/bin/server ./cmd/server

# ---------- Stage 2: minimal runtime ----------
# Gunakan scratch (paling kecil) karena binary statically linked
FROM scratch AS release

# Non-root user (UID/GID minimal)
# Note: scratch doesn't have /etc/passwd, jadi kita hanya set user via numeric
# Jika ingin user name, gunakan minimal base seperti alpine or distroless.
USER 1000

# Copy CA certs jika perlu (untuk TLS/HTTPS calls)
# Karena scratch kosong, copy certs dari builder (jika binary membutuhkan TLS)
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt 2>/dev/null || true

# Copy binary
COPY --from=builder /app/bin/server /server

# Port default - buat configurable via build ARG / runtime env
EXPOSE 8080

# Healthcheck (optional): will run inside container (only works if Docker engine supports)
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 CMD ["sh", "-c", "if [ -x /server ]; then true; else exit 1; fi"]

# Entrypoint
ENTRYPOINT ["/server"]
