.PHONY: init
# 初始化项目依赖
init:
	go mod tidy

.PHONY: build
# 编译项目
build:
	go build -o ./bin/qasys ./cmd/qasys

.PHONY: run
# 运行项目
run:
	go run ./cmd/qasys -conf ./configs

.PHONY: wire
# 生成依赖注入代码
wire:
	cd cmd/qasys && wire

.PHONY: clean
# 清理编译产物
clean:
	rm -rf ./bin

.PHONY: test
# 运行测试
test:
	go test -v ./...

.PHONY: help
# 帮助
help:
	@echo "Usage:"
	@echo "  make init   - Initialize dependencies"
	@echo "  make build  - Build the project"
	@echo "  make run    - Run the project"
	@echo "  make wire   - Generate wire code"
	@echo "  make clean  - Clean build artifacts"
	@echo "  make test   - Run tests"
