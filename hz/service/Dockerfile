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


# Assemble a shell-free runtime from the exact pinned distribution. Copy only
# the Node executable, its loader/linked libraries and TLS trust bundle.
# Preserve the original APK records of every shipped library/certificate owner
# so vulnerability scanners still see the actual operating-system packages.
RUN mkdir -p /runtime/usr/local/bin /runtime/etc/ssl/certs /runtime/lib/apk/db /runtime/tmp \
    && chmod 1777 /runtime/tmp \
    && cp /usr/local/bin/node /runtime/usr/local/bin/node \
    && ldd /usr/local/bin/node > /tmp/node-linked-libraries \
    && awk '{for(i=1;i<=NF;i++) if($i ~ /^\//) print $i}' /tmp/node-linked-libraries | sort -u > /tmp/runtime-libraries \
    && test -s /tmp/runtime-libraries \
    && printf '%s\n' /etc/ssl/certs/ca-certificates.crt >> /tmp/runtime-libraries \
    && while IFS= read -r f; do \
         test -f "$f" && mkdir -p "/runtime$(dirname "$f")" && cp -L "$f" "/runtime$f" && \
         apk info --who-owns "$(readlink -f "$f")" >> /tmp/runtime-owners || exit 1; \
       done < /tmp/runtime-libraries \
    && cp /etc/alpine-release /runtime/etc/alpine-release \
    && node --input-type=module -e 'import fs from "node:fs";const owners=fs.readFileSync("/tmp/runtime-owners","utf8").trim().split("\n").map(x=>x.split(" is owned by ")[1]);if(owners.some(x=>!x))throw Error("unknown runtime owner");const db=fs.readFileSync("/lib/apk/db/installed","utf8").split("\n\n");const matches=db.filter(x=>{const n=x.match(/^P:(.+)$/m)?.[1],v=x.match(/^V:(.+)$/m)?.[1];return owners.includes(n+"-"+v)});for(const o of owners)if(!matches.some(x=>x.match(/^P:(.+)$/m)?.[1]+"-"+x.match(/^V:(.+)$/m)?.[1]===o))throw Error("missing runtime provenance "+o);fs.writeFileSync("/runtime/lib/apk/db/installed",matches.join("\n\n")+"\n");fs.writeFileSync("/runtime/etc/runtime-package-owners.txt",owners.join("\n")+"\n");' \
    && printf 'node:x:1000:1000:Node:/tmp:/sbin/nologin\n' > /runtime/etc/passwd \
    && printf 'node:x:1000:\n' > /runtime/etc/group

FROM scratch AS runtime
COPY --from=build /runtime/ /
COPY --from=build --chown=0:0 /app /app
WORKDIR /app/hz/service
USER 1000:1000
ENV PATH=/usr/local/bin NODE_ENV=production HZ_ENV=production
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s CMD ["node","-e","fetch('http://127.0.0.1:'+process.env.PORT+'/readyz').then(r=>{if(!r.ok)process.exit(1)}).catch(()=>process.exit(1))"]
CMD ["node","src/start.mjs"]
