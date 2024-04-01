FROM alpine:edge AS build
  RUN apk add --no-cache --update go gcc g++
  ENV GOPATH /app
  COPY . /app/
  WORKDIR /app
  RUN CGO_ENABLED=1 GOOS=linux go install --tags fts5 -a ./...

FROM alpine:edge
  WORKDIR /app
  RUN cd /app
  COPY --from=build /app/bin/lap-open-wire-db /app/bin/lap-open-wire-db
  COPY db.db .
  COPY startup.sh .
  CMD ["./startup.sh"]
