#!/bin/bash
# 清理插件中重复的 node_modules，为共享 node_modules 做准备

set -e

PLUGINS_DIR="$(cd "$(dirname "$0")/.." && pwd)/plugins"
echo "Plugins directory: $PLUGINS_DIR"

# 统计清理前的大小
echo ""
echo "=== 清理前统计 ==="
total_size=$(du -sh "$PLUGINS_DIR" | cut -f1)
echo "总大小: $total_size"

# 找出所有包含 node_modules 的插件
echo ""
echo "=== 包含 node_modules 的插件 ==="
find "$PLUGINS_DIR" -maxdepth 2 -name "node_modules" -type d | while read dir; do
    plugin_name=$(basename "$(dirname "$dir")")
    size=$(du -sh "$dir" | cut -f1)
    echo "  $plugin_name: $size"
done

# 检查是否有嵌套的 openclaw
echo ""
echo "=== 检查嵌套的 openclaw ==="
find "$PLUGINS_DIR" -path "*/node_modules/openclaw" -type d | while read dir; do
    plugin_name=$(basename "$(dirname "$(dirname "$dir")")")
    size=$(du -sh "$dir" | cut -f1)
    echo "  $plugin_name/node_modules/openclaw: $size"
done

# 询问是否清理嵌套的 openclaw
echo ""
read -p "是否删除所有插件中嵌套的 openclaw? (y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "正在删除嵌套的 openclaw..."
    find "$PLUGINS_DIR" -path "*/node_modules/openclaw" -type d -exec rm -rf {} + 2>/dev/null || true
    echo "✅ 嵌套的 openclaw 已删除"
fi

# 询问是否清理所有 node_modules
echo ""
read -p "是否删除所有插件的 node_modules (准备使用共享 node_modules)? (y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "正在删除所有 node_modules..."
    find "$PLUGINS_DIR" -maxdepth 2 -name "node_modules" -type d -exec rm -rf {} + 2>/dev/null || true
    echo "✅ 所有 node_modules 已删除"
fi

# 统计清理后的大小
echo ""
echo "=== 清理后统计 ==="
final_size=$(du -sh "$PLUGINS_DIR" | cut -f1)
echo "总大小: $final_size"

echo ""
echo "=== 建议 ==="
echo "1. 运行 go run ./cmd/umbclaw/main.go 启动系统"
echo "2. 系统会自动在 plugins/node_modules 创建共享依赖目录"
echo "3. 使用 HybridManager 的 SyncPluginDependencies 方法同步依赖"
