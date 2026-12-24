# Offline client-only maintenance image; no PostgreSQL server, Debian, Perl,
# or inherited server entrypoint. Alpine signed packages are locked externally.
FROM alpine:3.24.4@sha256:0f49f331d9212aff11b932863be4eb01cdf962969aa86dab7d1ee21ac6f5f52b
ARG REVISION
LABEL org.opencontainers.image.title="420Compliance maintenance" org.opencontainers.image.revision=$REVISION
RUN --mount=type=bind,source=apk,target=/apk,readonly \
    cd /apk && sha256sum -c SHA256SUMS && \
    apk add --no-network --repositories-file /dev/null /apk/*.apk && \
    apk info -e postgresql16-client && ! apk info -e postgresql16 && \
    ! apk info -e perl && test -x /usr/libexec/postgresql16/pg_dump && \
    test -x /usr/libexec/postgresql16/pg_restore
ENV PATH=/usr/libexec/postgresql16:/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
COPY 420compliance-maintain /420compliance-maintain
COPY 420compliance-recover /420compliance-recover
USER 65532:65532
ENTRYPOINT ["/420compliance-maintain"]
CMD ["migration-inventory"]
