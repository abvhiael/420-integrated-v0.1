FROM python:3.13.11-slim-trixie@sha256:2b9c9803c6a287cafa0a8c917211dddd23dcd2016f049690ee5219f5d3f1636e AS base

WORKDIR /opt/random420
ENV PYTHONUNBUFFERED=1 PYTHONDONTWRITEBYTECODE=1
COPY requirements.txt ./
RUN python -m pip install --no-cache-dir --only-binary=:all: -r requirements.txt

FROM base AS builder
RUN apt-get update && apt-get install -y --no-install-recommends \
    binutils ca-certificates curl gcc git libc6-dev xz-utils \
    && rm -rf /var/lib/apt/lists/*
COPY native/ ./native/
RUN ./native/build.sh /opt/random420/lib

FROM base
COPY --from=builder /opt/random420/lib/ ./lib/
COPY *.py ./
EXPOSE 10000
CMD ["python", "deploy_service420.py"]
