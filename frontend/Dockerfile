FROM node:24-alpine AS build

WORKDIR /app

COPY package.json package-lock.json ./

RUN npm ci --ignore-scripts

COPY .env.prod ./.env

COPY . .

RUN npm run build

FROM golang:1.23-alpine AS server

WORKDIR /src

COPY server/go.mod ./

COPY server/*.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/web-server .

FROM alpine:3.22.2

WORKDIR /app

ENV PORT=1338 \
    DIST_DIR=/app/dist

COPY --from=server /out/web-server ./web-server
COPY --from=build /app/dist ./dist

RUN adduser -D beer-festival
USER beer-festival

EXPOSE 1338

CMD ["./web-server"]
