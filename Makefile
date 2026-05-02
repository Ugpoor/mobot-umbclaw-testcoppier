# Makefile for UMBClaw

.PHONY: build install clean test run

# 构建应用
build:
	@echo "Building UMBClaw..."
	@mkdir -p bin
	@go build -o bin/umbclaw ./cmd/umbclaw
	@echo "Build completed successfully!"

# 安装到系统
install:
	@echo "Installing UMBClaw..."
	@cp bin/umbclaw /usr/local/bin/
	@mkdir -p ~/.umbclaw/skills/open ~/.umbclaw/skills/encrypted ~/.umbclaw/plugins ~/.umbclaw/i18n
	@echo "Installation completed successfully!"

# 清理构建产物
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@echo "Clean completed!"

# 运行测试
test:
	@echo "Running tests..."
	@go test ./...
	@echo "Tests completed!"

# 运行应用
run:
	@echo "Running UMBClaw..."
	@./bin/umbclaw

# 查看帮助
help:
	@echo "UMBClaw Makefile"
	@echo ""
	@echo "Available commands:"
	@echo "  make build    - Build the application"
	@echo "  make install  - Install the application to system"
	@echo "  make clean    - Clean build artifacts"
	@echo "  make test     - Run tests"
	@echo "  make run      - Run the application"
	@echo "  make help     - Show this help message"
