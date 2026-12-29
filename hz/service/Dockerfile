# Build from repository root: docker build -f hz/service/Dockerfile .
FROM node@sha256:83d923b3c7447fd998cbada9d918d67f64efc7375a104f4ce681f0e8cd496400 AS build
WORKDIR /app
COPY --chown=node:node hz/generate/src/ hz/generate/src/
COPY --chown=node:node hz/generate/package.json hz/generate/package.json
COPY --chown=node:node hz/playback/src/ hz/playback/src/
COPY --chown=node:node hz/config/gca-api-interface-contracts-v1.json hz/config/gca-api-interface-contracts-v1.json
COPY --chown=node:node hz/service/package.json hz/service/package.json
COPY --chown=node:node hz/service/package-lock.json hz/service/package-lock.json
COPY --chown=node:node hz/service/sql/ hz/service/sql/
COPY --chown=node:node hz/service/src/ hz/service/src/
COPY --chown=node:node contracts/config/predeploy/ProtocolRegistry-predeploy-state.json contracts/config/predeploy/ProtocolRegistry-predeploy-state.json
COPY --chown=node:node contracts/config/creative-deployment-v1.json contracts/config/creative-deployment-v1.json
WORKDIR /app/hz/service
RUN npm ci --omit=dev --ignore-scripts --no-audit --no-fund && npm run build

FROM node@sha256:83d923b3c7447fd998cbada9d918d67f64efc7375a104f4ce681f0e8cd496400 AS runtime
# Build tooling is not a production dependency. Keep only the runtime and locked
# application files; exact security-fixed OS package revisions are required.
RUN apk add --no-cache busybox=1.38.0-r12 busybox-binsh=1.38.0-r12 ssl_client=1.38.0-r12 \
    && rm -rf /usr/local/lib/node_modules /usr/local/bin/npm /usr/local/bin/npx /usr/local/bin/corepack /opt/yarn* /usr/local/bin/yarn /usr/local/bin/yarnpkg /root/.npm
COPY --from=build --chown=root:root /app /app
WORKDIR /app/hz/service
USER node
ENV NODE_ENV=production HZ_ENV=production
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s CMD node -e "fetch('http://127.0.0.1:'+process.env.PORT+'/readyz').then(r=>{if(!r.ok)process.exit(1)}).catch(()=>process.exit(1))"
CMD ["node","src/start.mjs"]
