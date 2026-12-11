FROM golang:alpine AS build

RUN apk update --no-cache && \
    apk add --no-cache git build-base

WORKDIR /app

COPY . .

ENV CGO_ENABLED=1

RUN go test -race ./...
RUN mkdir -p bin
RUN go build \
  -ldflags="-linkmode external -extldflags '-static'" \
  -o bin/getskills ./cmd/getskills

FROM scratch

COPY --from=build /app/bin/getskills /bin/getskills

WORKDIR /data

ENTRYPOINT ["/bin/getskills"]
