#!/bin/bash

echo "=== 测试配置保存功能 ==="

# 删除旧的配置文件
rm -rf config/*.yaml 2>/dev/null

# 创建输入文件
cat > /tmp/input.txt << EOF
1
2
EOF

# 使用 expect 或直接发送输入给后台进程
# 启动配置服务器（后台运行，等待输入）
{ echo "1"; sleep 0.5; echo "2"; sleep 0.5; } | ./umbclaw onboard &
SERVER_PID=$!

# 等待服务器启动
echo "等待服务器启动..."
sleep 5

# 检查服务器是否启动
if curl -s http://localhost:8080/config > /dev/null; then
    echo "✓ 服务器启动成功"
    
    # 使用 curl 发送 POST 请求测试配置保存
    echo "=== 发送配置保存请求 ==="
    RESPONSE=$(curl -s -X POST http://localhost:8080/save \
      -H "Content-Type: application/x-www-form-urlencoded" \
      -d "systemName=测试系统&port=8080&auth=false&workspace=./workspace&llmProvider=openai&llmModel=gpt-4o&llmApiKey=test-api-key&llmBaseUrl=&storageType=local&storagePath=./data&redisUrl=&logLevel=info&logFile=./logs/app.log&logRotate=true&skillsEnabled=true&skillsPath=./skills&skillsAllowlist=&pluginsEnabled=true&pluginsPath=./plugins&pluginsAllowlist=&channelsEnabled=true&channelsAllowFrom=&channelsDmScope=global&agentsEnabled=true&agentsDefaultsModel=gpt-4o&agentsDefaultsWorkspace=./workspace&agentsDefaultsTimeout=300")
    
    echo "响应: $RESPONSE"
    
    echo ""
    echo "=== 验证配置文件 ==="
    if [ -f config/config.yaml ]; then
        echo "✓ config.yaml 已创建"
        echo "内容:"
        cat config/config.yaml
    else
        echo "✗ config.yaml 未创建"
    fi
    
    if [ -f config/llm.yaml ]; then
        echo ""
        echo "✓ llm.yaml 已创建"
        echo "内容:"
        cat config/llm.yaml
    else
        echo ""
        echo "✗ llm.yaml 未创建"
    fi
    
    if [ -f config/storage.yaml ]; then
        echo ""
        echo "✓ storage.yaml 已创建"
        echo "内容:"
        cat config/storage.yaml
    else
        echo ""
        echo "✗ storage.yaml 未创建"
    fi
    
    if [ -f config/channels.yaml ]; then
        echo ""
        echo "✓ channels.yaml 已创建"
        echo "内容:"
        cat config/channels.yaml
    else
        echo ""
        echo "✗ channels.yaml 未创建"
    fi
    
    if [ -f config/agents.yaml ]; then
        echo ""
        echo "✓ agents.yaml 已创建"
        echo "内容:"
        cat config/agents.yaml
    else
        echo ""
        echo "✗ agents.yaml 未创建"
    fi
    
else
    echo "✗ 服务器启动失败"
    echo "检查端口占用:"
    lsof -i :8080 2>/dev/null || echo "端口未被占用"
fi

# 停止服务器
echo "停止服务器..."
kill $SERVER_PID 2>/dev/null
sleep 1
wait $SERVER_PID 2>/dev/null

echo ""
echo "=== 测试完成 ==="
