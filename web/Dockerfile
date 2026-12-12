# syntax=docker/dockerfile:1

# Pinned by digest; update the tag and digest together.
FROM node:26-alpine@sha256:86e5f875d14818ce8131f24a3e8936c20694140045b8f03b645e60534852424e AS deps
WORKDIR /app
# .npmrc turns off install scripts and refuses brand-new releases.
COPY package.json package-lock.json .npmrc ./
RUN npm ci

# ---- dev: Vite dev server with hot reload (used by compose.yaml) ----
FROM deps AS dev
COPY . .
EXPOSE 5173
ENV VITE_HOST=0.0.0.0
CMD ["npm", "run", "dev"]

# ---- build: static files in /app/dist ----
# A later deploy ticket adds a production stage that serves these files.
FROM deps AS build
COPY . .
RUN npm run build
