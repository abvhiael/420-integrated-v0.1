# Offline maintenance image. Never deployed as a service. Native pg_dump/restore
# are provided by the same digest-pinned PostgreSQL family qualified in R11/R13.
FROM postgres:16@sha256:ca0bd484cb98bf4b24eb1010e73fb3fcbd6714d240fbc1a10eea5b7dbecb641d
ARG REVISION
LABEL org.opencontainers.image.title="420Compliance maintenance" org.opencontainers.image.revision=$REVISION
COPY 420compliance-maintain /420compliance-maintain
COPY 420compliance-recover /420compliance-recover
USER 65532:65532
ENTRYPOINT ["/420compliance-maintain"]
CMD ["migration-inventory"]
