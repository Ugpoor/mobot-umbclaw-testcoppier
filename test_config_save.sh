#!/bin/bash

# 删除旧的配置文件
rm -rf config/*.yaml 2>/dev/null

# 启动配置服务器（后台运行）
printf "1\n2\n" | ./umbclaw onboard &
SERVER_PID=$!

# 等待服务器启动
sleep 2

# 使用 curl 发送 POST 请求测试配置保存
echo "=== 发送配置保存请求 ==="
curl -X POST http://localhost:8080/save \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "systemName=测试系统&port=8080&auth=false&workspace=./workspace&llmProvider=openai&llmModel=gpt-4o&llmApiKey=test-api-key&llmBaseUrl=&storageType=local&storagePath=./data&redisUrl=&logLevel=info&logFile=./logs/app.log&logRotate=true&skillsEnabled=true&skillsPath=./skills&skillsAllowlist=&pluginsEnabled=true&pluginsPath=./plugins&pluginsAllowlist=&channelsEnabled=true&channelsAllowFrom=&channelsDmScope=global&agentsEnabled=true&agentsDefaultsModel=gpt-4o&agentsDefaultsWorkspace=./workspace&agentsDefaultsTimeout=300"

echo ""
echo ""
echo "=== 验证配置文件 ==="
ls -la config/
echo ""
echo "=== config.yaml 内容 ==="
cat config/config.yaml
echo ""
echo "=== llm.yaml 内容 ==="
cat config/llm.yaml

# 停止服务器
kill $SERVER_PID 2>/dev/null
