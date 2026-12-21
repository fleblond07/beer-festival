FROM golang:1.23-alpine AS build

WORKDIR /app

COPY go.mod ./
COPY *.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -tags timetzdata -o beer-scraper .

FROM node:24-slim

ARG CODEX_VERSION=0.179.0

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && npm install -g --ignore-scripts "@openai/codex@${CODEX_VERSION}" \
    && codex --version \
    && npm cache clean --force

COPY --from=build /app/beer-scraper /usr/local/bin/beer-scraper

RUN useradd --create-home --uid 10001 scraper
USER scraper
WORKDIR /home/scraper

ENV CODEX_HOME=/home/scraper/.codex

ENTRYPOINT ["beer-scraper"]
