# The Jokku website: built with Node, then served as static files by Caddy.
# On a Jokku server, deploy it from the repo root with build-dir set to
# website (see README.md).
#
# The base images are pinned by digest, so a tag moving upstream never turns
# a deploy into a cold, uncached build. To update one, run
#   docker buildx imagetools inspect node:26-alpine
# and paste the new digest.

FROM node:26-alpine@sha256:454d0b047f8c94058fee4e5c4c05c6ff84eb61989321c334cbb6f343f295a9eb AS build
WORKDIR /app
COPY package.json package-lock.json ./
# The server's BuildKit keeps this npm cache between builds, so a changed
# lockfile only downloads the packages that changed.
RUN --mount=type=cache,target=/root/.npm \
    npm ci --no-audit --no-fund --prefer-offline
COPY . .
RUN npm run build

FROM caddy:2-alpine@sha256:003a97808e781aa9f7e75cc2f43d34d461099031faf5e20faefb9f61126836f0
COPY Caddyfile /etc/caddy/Caddyfile
COPY --from=build /app/dist/public /srv
# The newest EXPOSE is the port Jokku routes to; the Caddyfile listens on
# $PORT, which Jokku sets to it.
EXPOSE 8080
