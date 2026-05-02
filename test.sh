#!/bin/bash

# 测试脚本 - UMBClaw 系统测试

echo "=== UMBClaw 系统测试 ==="

# 1. 测试目录结构
echo "\n1. 测试目录结构"
ls -la
ls -la cmd/
ls -la internal/
ls -la python/
ls -la skills/
ls -la plugins/
ls -la i18n/

# 2. 测试 Go 模块
echo "\n2. 测试 Go 模块"
go mod tidy
go mod verify

# 3. 测试编译
echo "\n3. 测试编译"
make build
ls -la bin/

# 4. 测试 CLI 命令
echo "\n4. 测试 CLI 命令"
./bin/umbclaw help
./bin/umbclaw version

# 5. 测试国际化
echo "\n5. 测试国际化"
ls -la i18n/
cat i18n/en.json | head -n 20
cat i18n/zh.json | head -n 20

# 6. 测试技能系统
echo "\n6. 测试技能系统"
mkdir -p skills/open
cat > skills/open/test-skill.json << EOF
{
  "id": "test-skill",
  "name": "Test Skill",
  "description": "A test skill",
  "version": "1.0.0",
  "config": {}
}
EOF
./bin/umbclaw skill list

# 7. 测试插件系统
echo "\n7. 测试插件系统"
mkdir -p plugins/test-plugin
cat > plugins/test-plugin/plugin.json << EOF
{
  "id": "test-plugin",
  "name": "Test Plugin",
  "description": "A test plugin",
  "version": "1.0.0",
  "author": "UMBClaw Team"
}
EOF
./bin/umbclaw plugin list

# 8. 测试配置管理
echo "\n8. 测试配置管理"
./bin/umbclaw config set language en
./bin/umbclaw config get language
./bin/umbclaw config list

# 9. 测试 Docker 服务
echo "\n9. 测试 Docker 服务"
docker-compose up -d
sleep 5
docker-compose ps

# 10. 测试完成
echo "\n10. 测试完成"
echo "=== UMBClaw 系统测试完成 ==="
