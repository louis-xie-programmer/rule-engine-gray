FROM golang:1.24-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN cd cmd/webhook-server && go build -o /app/bin/webhook-server main.go

FROM alpine
WORKDIR /app
COPY --from=build /app/bin/webhook-server .

CMD ["./webhook-server"]
