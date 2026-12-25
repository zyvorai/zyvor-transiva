# Copyright 2026 Zyvor AI Labs · https://zyvor.dev
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
# Image of the transivad daemon, used by `make docker-build`. Needs BuildKit.

FROM --platform=$BUILDPLATFORM tonistiigi/xx:1.10.0 AS xx

# Compiles on the build host and cross-compiles for the target platform
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS builder

# Install build dependencies
COPY --from=xx / /
RUN apk add --no-cache git clang lld

# C toolchain and libraries for the target platform (needed by SQLite)
ARG TARGETPLATFORM
RUN xx-apk add --no-cache gcc musl-dev

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Link statically: this stage uses musl and the runtime image uses glibc
RUN CGO_ENABLED=1 xx-go build \
    -tags netgo,osusergo,sqlite_omit_load_extension \
    -ldflags="-s -w -linkmode external -extldflags '-static'" \
    -trimpath \
    -o transivad \
    ./cmd/hypervisord \
    && xx-verify --static transivad

# Runtime stage
FROM registry.fedoraproject.org/fedora-minimal:44

LABEL org.opencontainers.image.base.name="registry.fedoraproject.org/fedora-minimal:44"

# Install runtime dependencies
RUN microdnf install -y \
    ca-certificates \
    tzdata \
    && microdnf clean all

# Create non-root user
RUN groupadd -g 1000 transiva && \
    useradd -u 1000 -g transiva -m -d /home/transiva -s /sbin/nologin transiva

# Create directories
RUN mkdir -p /exports && \
    chown -R transiva:transiva /exports

# Copy binary from builder
COPY --from=builder /build/transivad /usr/local/bin/transivad

# Set user
USER transiva

# Set working directory
WORKDIR /exports

# Listen on all interfaces so the published port is reachable
ENV DAEMON_ADDR=0.0.0.0:8080 \
    LOG_LEVEL=info \
    DOWNLOAD_WORKERS=3 \
    RETRY_ATTEMPTS=3

EXPOSE 8080

# Run the application
ENTRYPOINT ["/usr/local/bin/transivad"]
