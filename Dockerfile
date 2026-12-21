# syntax=docker/dockerfile:1

# Dev image: Go + Node in one, source is bind-mounted by docker-compose.dev.yml.
# Based on node:22-alpine, whose `node` user is uid 1000 like most Linux desktops,
# so files written to the bind mount stay owned by you.
FROM node:22-alpine AS dev
COPY --from=golang:1.27-alpine /usr/local/go /usr/local/go
ENV PATH=/usr/local/go/bin:$PATH GOPATH=/cache/go GOCACHE=/cache/gobuild CGO_ENABLED=0
RUN apk add --no-cache git ca-certificates \
    && mkdir -p /srv/app /cache && chown node:node /srv/app /cache
USER node
WORKDIR /srv/app
COPY --chown=node:node package.json package-lock.json ./
RUN npm ci
EXPOSE 8000 5173
CMD ["npm", "run", "dev"]

FROM node:22-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags "-s -w" -o /out/app ./cmd/alexandria

FROM alpine:3.22 AS runtime
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 app
WORKDIR /srv/app
COPY --from=build /out/app ./app
COPY --from=assets /src/public ./public
COPY --from=build /src/bcn-services.json ./
COPY docker/entrypoint.sh /entrypoint.sh
RUN mkdir -p storage/app/private storage/app/public storage/framework/sessions storage/logs \
    && chmod +x /entrypoint.sh \
    && chown -R app:app /srv/app
USER app
ENV SERVER_HOST=0.0.0.0 SERVER_PORT=8000
EXPOSE 8000
ENTRYPOINT ["/entrypoint.sh"]
CMD ["./app"]
