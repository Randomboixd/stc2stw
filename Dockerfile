# builds the wasm and serves web/ with nginx
# docker build -t stc2stw-web . && docker run --rm -p 8080:80 stc2stw-web

FROM golang:1.25 AS build
WORKDIR /src
ENV CGO_ENABLED=0

COPY scripts ./scripts
COPY cmd ./cmd
COPY internal ./internal
COPY go.mod ./
COPY web ./web

RUN ./scripts/build-web.sh

FROM nginx:alpine
COPY --from=build /src/web /usr/share/nginx/html

EXPOSE 80
