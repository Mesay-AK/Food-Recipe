# syntax=docker/dockerfile:1

# ---- build: install, generate GraphQL types, build the Nuxt server ----
FROM node:22-alpine AS build
WORKDIR /app

COPY package.json package-lock.json .npmrc ./
# No install scripts yet: the "postinstall" (nuxt prepare) needs the sources that are copied next.
RUN npm ci --ignore-scripts

COPY . .
RUN npm run build

# ---- runtime: Nuxt's self-contained server, non-root ----
# .output bundles the server and the few dependencies it needs; no node_modules, no sources.
FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production HOST=0.0.0.0 PORT=3000
COPY --from=build --chown=node:node /app/.output ./.output
USER node

EXPOSE 3000
HEALTHCHECK --interval=15s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:3000/healthz >/dev/null || exit 1
CMD ["node", ".output/server/index.mjs"]
