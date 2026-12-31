FROM node:alpine AS base
WORKDIR /usr/src/app

FROM base AS final
COPY . .
CMD ["node","app.js"]
