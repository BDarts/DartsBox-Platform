FROM node:26.15.1-alpine AS assets
WORKDIR /src
RUN npm install --global npm@11.19.1
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=assets /src/public/build ./public/build
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 dartsbox \
    && adduser -S -D -H -u 10001 -G dartsbox dartsbox
WORKDIR /app
COPY --from=build --chown=dartsbox:dartsbox /out/app ./app
COPY --from=build --chown=dartsbox:dartsbox /src/public ./public
COPY --from=build --chown=dartsbox:dartsbox /src/database ./database
USER 10001:10001
ENV SERVER_HOST=0.0.0.0 SERVER_PORT=8080
EXPOSE 8080
ENTRYPOINT ["./app"]
