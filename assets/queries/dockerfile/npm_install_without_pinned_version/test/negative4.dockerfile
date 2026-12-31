FROM node:20.18.1-alpine
RUN npm i sax@0.1.1
RUN npm i -g sax@0.1.1
RUN npm add sax@0.1.1
RUN ["npm","add","sax@0.1.1"]
RUN sudo npm install sax@0.1.1
RUN pnpm install --frozen-lockfile && npm i sax@0.1.1
