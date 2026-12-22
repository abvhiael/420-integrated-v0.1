ARG PYTHON_BASE
FROM ${PYTHON_BASE}
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1 DOOBR_REGULATED_OPERATIONS=false DOOBR_HEALTH_FILE=/run/doobr/health.json
WORKDIR /app
COPY apks /tmp/apks
RUN apk add --no-network --no-cache --upgrade /tmp/apks/*.apk && rm -rf /tmp/apks
COPY requirements.lock /tmp/requirements.lock
COPY wheels /tmp/wheels
RUN python -m pip install --no-index --no-cache-dir --no-compile --find-links=/tmp/wheels -r /tmp/requirements.lock && python -m pip check && rm -rf /tmp/wheels /tmp/requirements.lock
COPY doobr /app/doobr
COPY web/doobr-private /app/web/doobr-private
RUN mkdir -p /run/doobr && chown 10001:10001 /run/doobr
USER 10001:10001
HEALTHCHECK --interval=15s --timeout=5s --start-period=30s --retries=4 CMD ["python","-m","doobr.healthcheck"]
ENTRYPOINT ["python","-m","doobr.runtime"]
