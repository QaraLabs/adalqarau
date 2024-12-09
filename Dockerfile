FROM node:21

WORKDIR /app

COPY package.json package-lock.json ./

RUN npm install

COPY . .

RUN npm run build 

EXPOSE 4173

COPY --from=builder /app/dist .

CMD ["npm", "run", "preview", "--", "--host", "0.0.0.0"]
