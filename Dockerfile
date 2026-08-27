ARG GO_IMAGE=docker.m.daocloud.io/library/golang:1.24-alpine
ARG ALPINE_IMAGE=docker.m.daocloud.io/library/alpine:3.22

FROM --platform=$BUILDPLATFORM ${GO_IMAGE} AS builder
ARG TARGETOS
ARG TARGETARCH
ARG GOPROXY=https://goproxy.cn,direct
ENV GOPROXY=$GOPROXY
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o /out/ventpulse ./cmd/ventpulse

FROM ${ALPINE_IMAGE}
RUN adduser -D ventpulse && mkdir /data && chown ventpulse /data
COPY --from=builder /out/ventpulse /usr/local/bin/ventpulse
USER ventpulse
ENV VENTPULSE_ADDR=:8082 VENTPULSE_DATA=/data/ventpulse.json
EXPOSE 8082
ENTRYPOINT ["ventpulse"]
