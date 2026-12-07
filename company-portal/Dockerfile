FROM node:22-alpine AS build
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
ARG VITE_COMPANY_NAME=СеверТех
ARG VITE_ORG_SLUG=demo
ENV VITE_COMPANY_NAME=${VITE_COMPANY_NAME}
ENV VITE_ORG_SLUG=${VITE_ORG_SLUG}
RUN npm run build

FROM nginx:1.27-alpine
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80
