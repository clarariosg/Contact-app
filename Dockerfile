FROM golang:1.26.8 AS build

WORKDIR /project

COPY go.mod go.sum .
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o ejecutable .





FROM scratch

WORKDIR /project

COPY --from=build /project/ejecutable .
COPY --from=build /project/static ./static

CMD ["./ejecutable"]