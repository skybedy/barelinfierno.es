FROM golang:1.23 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -o /elinfierno ./cmd/elinfierno

FROM alpine:3.20
RUN addgroup -S -g 10001 app && adduser -S -u 10001 -G app app && mkdir /data && chown app:app /data
COPY --from=build /elinfierno /usr/local/bin/elinfierno
USER app
VOLUME /data
ENV ADDR=0.0.0.0:8090 DATABASE_PATH=/data/elinfierno.db
EXPOSE 8090
ENTRYPOINT ["/usr/local/bin/elinfierno"]
