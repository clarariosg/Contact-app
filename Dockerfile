FROM golang:1.26.8 

WORKDIR /project

COPY . .

RUN go build -o ejecutable .

EXPOSE 8080

CMD ["./ejecutable"]