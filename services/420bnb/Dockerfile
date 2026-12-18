ARG PYTHON_IMAGE=python:3.12-slim
FROM ${PYTHON_IMAGE}
ARG BNB_BUILD_SHA
LABEL org.opencontainers.image.revision=$BNB_BUILD_SHA
ENV BNB_BUILD_SHA=$BNB_BUILD_SHA
WORKDIR /app
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
COPY services/420bnb/requirements.txt /app/requirements.txt
RUN pip install --no-cache-dir -r /app/requirements.txt && useradd -r -u 10001 bnb
COPY services/420bnb/production.py /app/production.py
COPY services/420bnb/activation.py /app/activation.py
COPY services/420bnb/migrate.py /app/migrate.py
COPY services/420bnb/migrations/ /app/migrations/
COPY services/420bnb/api.py /app/api.py
COPY services/420bnb/arbitration_binding.py /app/arbitration_binding.py
COPY services/420bnb/arbitration_runtime.py /app/arbitration_runtime.py
COPY services/420bnb/communication_binding.py /app/communication_binding.py
COPY services/420bnb/communication_transport.py /app/communication_transport.py
COPY services/420bnb/booking_saga.py /app/booking_saga.py
COPY services/420bnb/casework_policy.py /app/casework_policy.py
COPY services/420bnb/identity.py /app/identity.py
COPY services/420bnb/authority.py /app/authority.py
COPY services/420bnb/property_authority.py /app/property_authority.py
COPY services/420bnb/token_timestamps.py /app/token_timestamps.py
COPY services/420bnb/protocol_binding.py /app/protocol_binding.py
COPY services/420bnb/issuer_keyset.py /app/issuer_keyset.py
COPY services/420bnb/calendar_engine.py /app/calendar_engine.py
COPY services/420bnb/availability_projection.py /app/availability_projection.py
COPY services/420bnb/discovery_feed.py /app/discovery_feed.py
COPY services/420bnb/discovery_sync.py /app/discovery_sync.py
COPY services/420bnb/outbox.py /app/outbox.py
COPY services/420bnb/consumer_delivery.py /app/consumer_delivery.py
COPY services/420bnb/projection_refresh.py /app/projection_refresh.py
COPY services/420bnb/worker.py /app/worker.py
COPY services/420bnb/pricing.py /app/pricing.py
COPY services/420bnb/economic_quote.py /app/economic_quote.py
COPY services/420bnb/travel_location.py /app/travel_location.py
COPY services/420bnb/discovery_provenance.py /app/discovery_provenance.py
COPY services/420bnb/discovery_read_consumer.py /app/discovery_read_consumer.py
COPY services/420bnb/discovery_consumer_service.py /app/discovery_consumer_service.py
COPY services/420bnb/discovery_transport.py /app/discovery_transport.py
USER bnb
EXPOSE 8080
CMD ["uvicorn","api:app","--host","0.0.0.0","--port","8080","--no-proxy-headers","--no-access-log"]
