FROM node:20-slim

ENV NODE_ENV=production \
    DB_PATH=/data/products.db

WORKDIR /app

# Primero las dependencias: aprovecha la caché de capas de Docker
COPY package*.json ./
RUN npm ci --omit=dev

COPY src ./src

# /data es la carpeta donde se monta el volumen con SQLite
RUN mkdir /data && chown -R node:node /data /app
USER node

EXPOSE 8003

CMD ["node", "src/server.js"]
