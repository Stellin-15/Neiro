# Build in one image, run in a much smaller one.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.25
# ffmpeg provides ffprobe, which checks every upload.
RUN apk upgrade --no-cache && apk add --no-cache ffmpeg && adduser -D -H -u 10001 neiro \
    && mkdir -p /data/music && chown neiro /data/music
COPY --from=build /out/api /usr/local/bin/api
USER neiro
EXPOSE 8080
ENTRYPOINT ["api"]
