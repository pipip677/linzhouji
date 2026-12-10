# 麟州集 H5 静态镜像：node 构建 uni-app H5，nginx 托管。
FROM node:20-alpine AS build
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build:h5

FROM nginx:1.27-alpine
COPY --from=build /app/dist/build/h5 /usr/share/nginx/html
COPY deploy/nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 80
