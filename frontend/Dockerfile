FROM node:24-alpine AS build
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci --ignore-scripts
COPY . .
COPY .env.prod ./.env
RUN npm run build && npm prune --omit=dev --ignore-scripts

FROM node:24-alpine
WORKDIR /app
ENV NODE_ENV=production PORT=1338 API_URL=http://backend:1337
COPY --from=build /app/node_modules ./node_modules
COPY --from=build /app/dist ./dist
COPY --from=build /app/renderer ./renderer
COPY package.json server.mjs ./
USER node
EXPOSE 1338
CMD ["node", "server.mjs"]
