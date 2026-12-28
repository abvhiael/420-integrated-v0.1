# Build from repository root: docker build -f hz/service/Dockerfile .
FROM node:22.16.0-bookworm-slim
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
RUN npm ci --omit=dev --ignore-scripts && npm run build
USER node
ENV NODE_ENV=production HZ_ENV=production
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s CMD node -e "fetch('http://127.0.0.1:'+process.env.PORT+'/readyz').then(r=>{if(!r.ok)process.exit(1)}).catch(()=>process.exit(1))"
CMD ["node","src/start.mjs"]
