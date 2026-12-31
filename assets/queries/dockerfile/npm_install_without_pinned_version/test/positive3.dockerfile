FROM node:20.18.1-alpine
RUN npm install sax
RUN npm install sax
RUN pnpm install --frozen-lockfile && npm i sax
RUN /usr/local/bin/npm add sax
RUN sh -c "npm install sax"
