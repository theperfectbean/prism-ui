FROM node:22-alpine AS builder

USER root
WORKDIR /app
COPY package*.json ./
RUN npm ci

COPY . .
RUN npm run build

FROM node:22-alpine

USER root
RUN adduser -D -u 10001 prism || true
WORKDIR /app

COPY --from=builder --chown=prism:prism /app/build ./build
COPY --from=builder --chown=prism:prism /app/package.json ./package.json
COPY --from=builder --chown=prism:prism /app/node_modules ./node_modules

USER prism
EXPOSE 3000
ENV ORIGIN=http://localhost:3000

CMD ["node", "build"]
