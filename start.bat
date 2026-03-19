@echo off

:: 启动脚本（Windows）

echo Starting Token Bank System...

:: 检查是否安装了Docker
docker --version >nul 2>&1
if %errorlevel% neq 0 (
    echo Docker is not installed. Please install Docker first.
    exit /b 1
)

:: 检查是否安装了Docker Compose
docker-compose --version >nul 2>&1
if %errorlevel% neq 0 (
    echo Docker Compose is not installed. Please install Docker Compose first.
    exit /b 1
)

:: 启动Docker Compose
echo Starting Docker containers...
docker-compose up -d

:: 检查启动状态
echo Checking container status...
docker-compose ps

:: 显示访问地址
echo Token Bank System is running!
echo API URL: http://localhost:8080
echo Prometheus: http://localhost:9090
echo Grafana: http://localhost:3000
echo MongoDB: mongodb://localhost:27017

:: 显示日志
echo To view logs, run: docker-compose logs -f