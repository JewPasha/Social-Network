FROM node:18.1.0

ADD . ./app

WORKDIR /app

RUN npm install

EXPOSE 3000

CMD ["npm", "start", "serve"]