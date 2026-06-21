#!/bin/bash

echo "🚀 启动 PostgreSQL 数据库..."
docker-compose up -d postgres

echo "⏳ 等待数据库启动..."
sleep 5

echo "✅ 数据库启动完成！"
echo "   主机: localhost:5432"
echo "   数据库: grain_dryer"
echo "   用户: postgres"
echo "   密码: postgres"
echo ""
echo "📋 数据库表已自动初始化"
