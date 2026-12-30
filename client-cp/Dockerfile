FROM node:22-alpine AS build

WORKDIR /app
RUN corepack enable && corepack prepare pnpm@9.15.4 --activate

COPY package.json pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile

COPY . .

ARG VITE_API_URL=/api
ARG VITE_ICE_POLICY=all
ENV VITE_API_URL=$VITE_API_URL VITE_ICE_POLICY=$VITE_ICE_POLICY
RUN pnpm build

FROM nginx:1.27-alpine

ENV PORT=8080 \
    CORE_HOST=codepair-core \
    CORE_PORT=9000 \
    PEER_HOST=codepair-peer \
    PEER_PORT=9001

COPY nginx.conf.template /etc/nginx/codepair.conf.template
COPY docker-entrypoint.sh /usr/local/bin/codepair-entrypoint
RUN chmod +x /usr/local/bin/codepair-entrypoint
COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/codepair-entrypoint"]
CMD ["nginx", "-g", "daemon off;"]
