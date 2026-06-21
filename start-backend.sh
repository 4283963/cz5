#!/bin/bash

cd backend

echo "📦 下载 Go 依赖..."
go mod download

echo "🔧 构建后端服务..."
go build -o grain-dryer-server ./cmd/server

echo "🚀 启动后端服务 (端口 8080)..."
./grain-dryer-server
