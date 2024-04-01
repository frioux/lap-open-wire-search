FROM alpine:edge AS build
  RUN apk add --no-cache --update go gcc g++
  WORKDIR /app
  ENV GOPATH /app
  COPY . /app/
  RUN go get --tags fts5 lap-open-wire-db
  RUN CGO_ENABLED=1 GOOS=linux go install --tags fts5 -a lap-open-wire-db

FROM alpine:edge
  WORKDIR /app
  RUN cd /app
  COPY --from=build /app/bin/lap-open-wire-db /app/bin/lap-open-wire-db
  CMD ["bin/lap-open-wire-db"]
