# Image multi-arch (amd64 pour ARISE, arm64 pour la Raspberry Pi du BDS).
# Binaire statique, image finale < 100 Mo.

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY assets ./assets
COPY internal ./internal
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /gumbel ./cmd/gumbel

FROM alpine:3.20
RUN apk add --no-cache ca-certificates wget
COPY --from=build /gumbel /usr/local/bin/gumbel
COPY conf.txt /etc/gumbel/conf.txt
COPY contenu /app/contenu
WORKDIR /app
ENV GUMBEL_CONF=/etc/gumbel/conf.txt
VOLUME ["/app/contenu", "/app/data"]
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s CMD wget -qO- http://127.0.0.1:8080/sante || exit 1
ENTRYPOINT ["gumbel"]
