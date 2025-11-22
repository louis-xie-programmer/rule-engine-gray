# --- build stage ---
FROM golang:1.24-alpine AS build

WORKDIR /app

# 复制依赖文件并拉取依赖
COPY go.mod go.sum ./
RUN go mod download

# 复制整个仓库
COPY . .

# 构建 Edge
RUN cd cmd/edge && go build -o /app/bin/edge main.go

# --- runtime stage ---
FROM alpine

WORKDIR /app
COPY --from=build /app/bin/edge .

CMD ["./edge"]
