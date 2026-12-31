FROM node:alpine AS base
WORKDIR /usr/src/app
HEALTHCHECK CMD curl --fail http://localhost:3000 || exit 1

FROM base AS deps
COPY package*.json ./
RUN npm install

FROM deps
COPY . .
CMD ["node","app.js"]
