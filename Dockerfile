FROM golang:latest AS build

RUN mkdir /app

COPY . /app

WORKDIR /app

RUN GOOS="linux" GOARCH="amd64" CGO_ENABLED=0 go build -o mappsAsset ./cmd/main/main.go

FROM --platform=linux/amd64 alpine

COPY --from=build /app/mappsAsset /app/mappsAsset

WORKDIR /app

EXPOSE 8083

CMD ["/app/mappsAsset"]
