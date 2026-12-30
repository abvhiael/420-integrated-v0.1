# Build from repository root: docker build -f doobtube/deploy/Dockerfile .
ARG NODE_IMAGE=node:22.14.0-bookworm-slim
ARG PYTHON_IMAGE=python:3.12.10-slim-bookworm
FROM ${NODE_IMAGE} AS web
ARG NODE_IMAGE
ARG SOURCE_SHA
RUN printf "%s" "$NODE_IMAGE" | grep -Eq "@sha256:[0-9a-f]{64}$"
WORKDIR /src
COPY doobtube/web/ doobtube/web/
RUN DOOBTUBE_RELEASE_BUILD=1 DOOBTUBE_SOURCE_SHA="$SOURCE_SHA" npm --prefix doobtube/web run build
FROM ${PYTHON_IMAGE}
ARG PYTHON_IMAGE
ARG SOURCE_SHA
RUN printf "%s" "$PYTHON_IMAGE" | grep -Eq "@sha256:[0-9a-f]{64}$"
LABEL org.opencontainers.image.revision=$SOURCE_SHA
RUN apt-get update && apt-get install -y --no-install-recommends openssl ca-certificates && rm -rf /var/lib/apt/lists/* && groupadd -g 10001 doobtube && useradd -u 10001 -g 10001 -M -s /usr/sbin/nologin doobtube && mkdir -p /var/lib/doobtube && chown 10001:10001 /var/lib/doobtube
WORKDIR /app
COPY doobtube/deploy/requirements-postgres.txt /tmp/requirements-postgres.txt
RUN pip install --no-cache-dir --only-binary=:all: -r /tmp/requirements-postgres.txt && rm /tmp/requirements-postgres.txt
COPY doobtube/ doobtube/
COPY --from=web /src/doobtube/web/dist/ doobtube/web/dist/
RUN python -m doobtube.ops.release_manifest --source "$SOURCE_SHA" --root /app/doobtube --manifest /app/doobtube/backend-build.json
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 DOOBTUBE_SOURCE_SHA=$SOURCE_SHA
USER 10001:10001
STOPSIGNAL SIGTERM
ENTRYPOINT ["python","-m","doobtube.ops.container_start","--role","backend","--config","/run/doobtube/service.json"]
