# 使用Go 1.20作为基础镜像
FROM golang:1.20-alpine

# 设置工作目录
WORKDIR /app

# 复制go.mod和go.sum文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod tidy

# 复制所有源代码
COPY . .

# 构建应用
RUN go build -o token-bank .

# 暴露端口
EXPOSE 8080

# 运行应用
CMD ["./token-bank"]
