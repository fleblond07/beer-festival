FROM golang:1.23-alpine AS build

WORKDIR /app

COPY go.mod ./
COPY *.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -tags timetzdata -o beer-scraper .

FROM node:24-slim

ARG CLAUDE_CODE_VERSION=2.1.337

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && npm install -g --ignore-scripts "@anthropic-ai/claude-code@${CLAUDE_CODE_VERSION}" \
    && cd "$(npm root -g)/@anthropic-ai/claude-code" \
    && node install.cjs \
    && npm cache clean --force

COPY --from=build /app/beer-scraper /usr/local/bin/beer-scraper

RUN useradd --create-home --uid 10001 scraper
USER scraper
WORKDIR /home/scraper

ENV DISABLE_AUTOUPDATER=1 \
    DISABLE_TELEMETRY=1 \
    CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1

ENTRYPOINT ["beer-scraper"]
