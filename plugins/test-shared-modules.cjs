#!/usr/bin/env node

// 测试脚本：验证共享 node_modules 工作

const path = require('path');
const Module = require('module');

console.log('=== 测试共享 node_modules ===\n');

// 设置共享 node_modules 路径
const sharedNodeModulesPath = path.join(__dirname, 'node_modules');
console.log(`共享 node_modules 路径: ${sharedNodeModulesPath}`);

// 检查目录是否存在
const fs = require('fs');
if (!fs.existsSync(sharedNodeModulesPath)) {
  console.log('\n⚠️  node_modules 目录不存在，正在创建...');
  fs.mkdirSync(sharedNodeModulesPath, { recursive: true });
  console.log('✅ node_modules 目录已创建');
}

// 劫持模块解析
const originalResolveFilename = Module._resolveFilename;
Module._resolveFilename = function(request, parent, isMain) {
  // 相对路径保持原样
  if (request.startsWith('.') || request.startsWith('/')) {
    return originalResolveFilename.call(this, request, parent, isMain);
  }
  
  // 尝试从共享 node_modules 解析
  try {
    const sharedPath = path.join(sharedNodeModulesPath, request);
    console.log(`🔍 尝试解析: ${request} → ${sharedPath}`);
    return originalResolveFilename.call(this, sharedPath, parent, isMain);
  } catch (e) {
    console.log(`⚠️  共享目录未找到 ${request}，回退默认解析`);
    return originalResolveFilename.call(this, request, parent, isMain);
  }
};

console.log('\n✅ 模块劫持已设置');
console.log('\n=== 测试结束 ===');
console.log('\n下一步：运行 npm install 安装共享依赖');
