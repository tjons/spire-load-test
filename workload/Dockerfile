FROM --platform=$BUILDPLATFORM golang:1.26.1 AS app

WORKDIR /app

ENV http_proxy=host.docker.internal:9000
ENV https_proxy=host.docker.internal:9000
ENV HTTP_PROXY=host.docker.internal:9000
ENV HTTPS_PROXY=host.docker.internal:9000

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .

RUN go build -gcflags="all=-N -l" -o ./main main.go && chmod +x ./main

ENTRYPOINT [ "./main" ]