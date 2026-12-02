# Web app only — jsreport runs in its own container (see docker-compose.yml).
FROM node:22-alpine

WORKDIR /app
COPY package.json package-lock.json ./
# Alpine/musl has no prebuilt better-sqlite3 binary; compile it with temporary build deps.
RUN apk add --no-cache --virtual .build-deps python3 make g++ \
 && npm ci --omit=dev \
 && apk del .build-deps \
 && npm cache clean --force

COPY server ./server
COPY public ./public
# Templates are sent inline with each render request — jsreport's store stays empty.
COPY templates ./templates

ENV DATA_DIR=/app/data
ENV TEMPLATES_DIR=/app/templates
EXPOSE 3000
CMD ["node", "server/index.js"]
