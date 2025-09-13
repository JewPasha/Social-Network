FROM golang:1.17.6-buster

ADD ./ /back

WORKDIR /back

RUN go build -o app

EXPOSE 8080

CMD ["./app"]