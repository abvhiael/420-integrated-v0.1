FROM golang:1.23-alpine@sha256:383395b794dffa5b53012a212365d40c8e37109a626ca30d6151c8348d380b5f AS build
ENV GOTOOLCHAIN=local
RUN test "$(go env GOVERSION)" = go1.23.12
WORKDIR /src
COPY . .
ARG SEARCH_RELEASE_SHA
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w -X main.releaseSHA=${SEARCH_RELEASE_SHA}" -o /out/search420 ./search/cmd/search420
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/searchsmoke ./search/cmd/searchsmoke
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/searchlivevalidate ./search/cmd/searchlivevalidate

FROM alpine:3.22@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f
RUN addgroup -S search && adduser -S -G search search
COPY --from=build /out/search420 /usr/local/bin/search420
COPY --from=build /out/searchsmoke /usr/local/bin/searchsmoke
COPY --from=build /out/searchlivevalidate /usr/local/bin/searchlivevalidate
USER search
EXPOSE 8421
ENTRYPOINT ["/usr/local/bin/search420"]
