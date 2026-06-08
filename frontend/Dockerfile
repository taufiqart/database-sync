# Build stage
FROM oven/bun:1 AS builder
WORKDIR /app

# Copy package files and install dependencies
COPY bun.lock package.json ./
RUN bun install --frozen-lockfile

# Copy source and build static files
COPY . .
ARG VITE_API_BASE=/api
ENV VITE_API_BASE=$VITE_API_BASE
RUN bun run build

# Output stage - just the build artifacts
FROM alpine:3.19 AS output
COPY --from=builder /app/build /build
