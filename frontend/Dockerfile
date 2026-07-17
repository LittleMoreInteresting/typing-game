# Frontend Dockerfile - Nuxt 3 multi-stage build
FROM node:22-alpine AS builder

WORKDIR /build

# Copy package files first for caching
COPY package.json package-lock.json* ./
RUN npm ci

# Copy source code
COPY . .

# Build the Nuxt app
RUN npm run build

# Final stage - Nuxt server
FROM node:22-alpine

RUN adduser -D -g '' appuser

WORKDIR /app

COPY --from=builder --chown=appuser:appuser /build/.output /app/.output

USER appuser

ENV NODE_ENV=production
ENV HOST=0.0.0.0
ENV PORT=3000

EXPOSE 3000

CMD ["node", "/app/.output/server/index.mjs"]
