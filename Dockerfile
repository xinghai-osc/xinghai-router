##################################################
#                Go Router Build
##################################################

FROM golang:1.26.10-alpine AS router-build

ARG GOPROXY
ENV GOPROXY=${GOPROXY:-https://proxy.golang.org,direct}

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
COPY . .

RUN CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    go build \
    -mod=readonly \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/xinghai-router \
    ./cmd/router

##################################################
#                Go Router Runtime
##################################################

FROM alpine:3.22 AS router


RUN apk add --no-cache ca-certificates tzdata wget \
    && addgroup -S router \
    && adduser -S -G router router

COPY --from=router-build \
    /out/xinghai-router \
    /usr/local/bin/xinghai-router

RUN chown router:router /usr/local/bin/xinghai-router
USER router
ENV TZ=UTC
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/xinghai-router"]

##################################################
#                Web Dependencies
##################################################

FROM node:22-alpine AS web-dependencies

WORKDIR /src/web

ENV PNPM_HOME=/pnpm
ENV PATH=$PNPM_HOME:$PATH

# 安装 pnpm
RUN npm install -g pnpm@12.14.0 \
    --registry=https://registry.npmmirror.com
# 设置 pnpm 国内源
RUN pnpm config set registry https://registry.npmmirror.com
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
COPY web/patches ./patches
COPY web-legacy/package.json web-legacy/pnpm-lock.yaml web-legacy/pnpm-workspace.yaml /src/web-legacy/
COPY web-legacy/patches /src/web-legacy/patches
# pnpm store缓存
RUN --mount=type=cache,id=xinghai-pnpm-store,target=/pnpm/store \
    pnpm config set store-dir /pnpm/store \
    && pnpm install --frozen-lockfile \
    && (cd /src/web-legacy && pnpm install --frozen-lockfile)

##################################################
#                Web Build
##################################################

FROM web-dependencies AS web-build

ARG NUXT_PUBLIC_SITE_URL
ENV NUXT_PUBLIC_SITE_URL=${NUXT_PUBLIC_SITE_URL}

COPY web ./
COPY web-legacy /src/web-legacy/

RUN pnpm run build

##################################################
#                Web Runtime
##################################################

FROM node:22-alpine AS web

WORKDIR /app

ENV NODE_ENV=production
ENV HOST=0.0.0.0
ENV PORT=3000

COPY --from=web-build \
    /src/web/.output \
    ./.output

RUN addgroup -S web \
    && adduser -S -G web web \
    && chown -R web:web /app

USER web

EXPOSE 3000

CMD ["node",".output/server/index.mjs"]
