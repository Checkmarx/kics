FROM node:20.18.1-alpine AS build
WORKDIR /code
RUN npm install -g pnpm@9.12.0
COPY . .
RUN pnpm install --frozen-lockfile && pnpm run build
RUN pnpm i --frozen-lockfile
RUN pnpm add lodash@4.17.21
RUN --mount=type=secret,id=npmrc,dst=/root/.npmrc pnpm install --frozen-lockfile && cd /code/backend && echo done
USER node
HEALTHCHECK CMD node -v
