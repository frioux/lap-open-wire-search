# The Fly.io app only redirects to the static site on GitHub Pages.
FROM golang:alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd/redirect ./cmd/redirect
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /redirect ./cmd/redirect

FROM scratch
COPY --from=build /redirect /redirect
CMD ["/redirect"]
