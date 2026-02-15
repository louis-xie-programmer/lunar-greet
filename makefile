BIN := bin/lunar-greet
GO := go

.PHONY: build
build:
	$(GO) build -o $(BIN) ./cmd/greet

.PHONY: run
run: build
	./$(BIN)

.PHONY: install
install: build
	mkdir -p $(HOME)/go/bin
	cp $(BIN) $(HOME)/go/bin/lunar-greet

.PHONY: clean
clean:
	rm -rf bin/

.PHONY: fmt
fmt:
	$(GO) fmt ./...

.PHONY: test
test:
	$(GO) test ./... -v

.PHONY: help
help:
	@echo "make build    - 构建二进制"
	@echo "make run      - 构建并运行"
	@echo "make install  - 安装到 ~/go/bin"
	@echo "make clean    - 清理构建产物"
	@echo "make fmt      - 格式化代码"
	@echo "make test     - 运行测试"