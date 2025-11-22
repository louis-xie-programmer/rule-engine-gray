FROM golang:1.24-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN cd cmd/dashboard && go build -o /app/bin/dashboard main.go

FROM alpine
WORKDIR /app
COPY --from=build /app/bin/dashboard .

CMD ["./dashboard"]
