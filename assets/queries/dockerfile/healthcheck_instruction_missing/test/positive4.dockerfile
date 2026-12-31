FROM node:alpine AS base
WORKDIR /usr/src/app
HEALTHCHECK CMD curl --fail http://localhost:3000 || exit 1

FROM node:alpine AS final
COPY --from=base /usr/src/app /usr/src/app
CMD ["node","app.js"]
