FROM golang:1.24-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN cd cmd/publisher && go build -o /app/bin/publisher main.go

FROM alpine
WORKDIR /app
COPY --from=build /app/bin/publisher .

CMD ["./publisher"]
