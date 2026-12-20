# Root repository context is required for the canonical Wallet Keccak import.
FROM node:22-bookworm-slim AS dependencies
WORKDIR /app/rideshare
COPY rideshare/package.json rideshare/package-lock.json ./
RUN npm ci --omit=dev --ignore-scripts && npm cache clean --force
FROM node:22-bookworm-slim
ENV NODE_ENV=production
WORKDIR /app
COPY --from=dependencies /app/rideshare/node_modules ./rideshare/node_modules
COPY --chown=node:node rideshare/package.json rideshare/package-lock.json ./rideshare/
COPY --chown=node:node rideshare/src ./rideshare/src
COPY --chown=node:node rideshare/migrations ./rideshare/migrations
COPY --chown=node:node rideshare/scripts/start-admitted-runtime.mjs rideshare/scripts/probe-admitted-runtime.mjs ./rideshare/scripts/
COPY --chown=node:node wallet/web/package.json ./wallet/web/package.json
COPY --chown=node:node wallet/web/core/keccak.js ./wallet/web/core/keccak.js
USER node
EXPOSE 8080
# Managed configuration, loopback-only listener, and default-deny admission are mandatory.
CMD ["node", "rideshare/src/runtime-entrypoint.mjs"]
