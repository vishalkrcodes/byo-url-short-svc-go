FROM golang:1.25.4-alpine as build

WORKDIR /go/src/app
COPY ./src/* .
RUN go mod download
RUN GOOS=linux go build -ldflags="-s" -o /go/bin/app -v .

FROM scratch

COPY --from=build /go/bin/app /go/bin/app

EXPOSE 8080
ENTRYPOINT [ "go/bin/app" ]