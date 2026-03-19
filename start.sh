#!/bin/bash

# 启动脚本

echo "Starting Token Bank System..."

# 检查是否安装了Docker
if ! command -v docker &> /dev/null; then
    echo "Docker is not installed. Please install Docker first."
    exit 1
fi

# 检查是否安装了Docker Compose
if ! command -v docker-compose &> /dev/null; then
    echo "Docker Compose is not installed. Please install Docker Compose first."
    exit 1
fi

# 启动Docker Compose
echo "Starting Docker containers..."
docker-compose up -d

# 检查启动状态
echo "Checking container status..."
docker-compose ps

# 显示访问地址
echo "Token Bank System is running!"
echo "API URL: http://localhost:8080"
echo "Prometheus: http://localhost:9090"
echo "Grafana: http://localhost:3000"
echo "MongoDB: mongodb://localhost:27017"

# 显示日志
echo "To view logs, run: docker-compose logs -f"