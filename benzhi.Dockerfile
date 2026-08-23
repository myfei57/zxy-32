FROM golang:1.23.12

ENV GOPROXY=off GOSUMDB=off

WORKDIR /app

COPY vendor ./vendor
COPY go.mod go.sum ./
COPY cmd ./cmd
COPY internal ./internal

RUN go build -mod=vendor -o /vesselflow ./cmd/vesselflow

EXPOSE 8080

CMD ["/vesselflow"]
