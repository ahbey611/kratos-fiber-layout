# docker build -t kratos-fiber-layout:v1 . --platform linux/amd64
# docker tag kratos-fiber-layout:v1 ahbey/kratos-fiber-layout:v1

FROM golang:1.23.5 AS builder

# Set environment variables
ENV GOPROXY=https://goproxy.cn,direct

# Copy source code
COPY . /src
WORKDIR /src

# Generate wire code and build the application
RUN cd cmd && \
    go generate ./... && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /src/bin/server .

FROM debian:stable-slim

# Install ca-certificates for HTTPS requests
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    netbase \
    wget \
    && rm -rf /var/lib/apt/lists/* \
    && apt-get autoremove -y && apt-get autoclean -y

# Copy binary from builder stage
COPY --from=builder /src/bin/server /app/server

WORKDIR /app

# Create necessary directories
RUN mkdir -p /app/logs /app/uploads

# Expose port
EXPOSE 8888

# Volume for configuration
VOLUME /configs

# Health check
# HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
#     CMD wget --no-verbose --tries=1 --spider http://localhost:8888/api/v1/ || exit 1

CMD ["./server", "-conf", "/configs/config.yaml"]