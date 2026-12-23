# Build context must be the checksummed staging directory from package.sh.
# No base image, network package manager, runtime shell or build credentials.
FROM scratch
ARG REVISION
LABEL org.opencontainers.image.title="420Compliance" org.opencontainers.image.revision=$REVISION
COPY 420compliance /420compliance
COPY public/ /public/
COPY public-only.json /config/public-only.json
COPY ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/420compliance"]
CMD ["-config","/config/public-only.json"]
