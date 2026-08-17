FROM golang:1.23.12

ENV GOTOOLCHAIN=local \
    CGO_ENABLED=0

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN go build ./...

CMD ["bash"]
