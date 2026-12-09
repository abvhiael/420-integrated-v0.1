FROM golang:1.23-alpine@sha256:383395b794dffa5b53012a212365d40c8e37109a626ca30d6151c8348d380b5f AS build
ENV GOTOOLCHAIN=local
ARG ANALYTICS_RELEASE_SHA
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w -X main.releaseSHA=${ANALYTICS_RELEASE_SHA}" -o /out/analytics420 ./analytics/cmd/analytics420

FROM alpine:3.22@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f
RUN addgroup -S analytics && adduser -S -G analytics analytics
USER analytics
COPY --from=build /out/analytics420 /usr/local/bin/analytics420
EXPOSE 8424
ENTRYPOINT ["/usr/local/bin/analytics420"]
