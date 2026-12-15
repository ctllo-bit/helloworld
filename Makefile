.DEFAULT_GOAL := run

.PHONY: build amd arm clean run

ARCH ?= amd64
APP_NAME = helloworld
FPK_FILE = $(APP_NAME).fpk

GO_ENV = CGO_ENABLED=0 GOOS=linux GOARCH=$(ARCH)

amd:
	$(MAKE) build ARCH=amd64
arm:
	$(MAKE) build ARCH=arm64

clean:
	@echo "==> 正在清理产物..."
	@rm -f $(APP_NAME)-*.fpk
	@rm -f app/server/gameServer

build:
	@echo "==> golang编译 linux-$(ARCH)..."
	@cd app/server && $(GO_ENV) go build -o gameServer ./
	@echo "==> 正在打包 fpk..."
	@fnpack build --nosign
	@test -f $(FPK_FILE) || (echo "错误: 未找到 $(FPK_FILE)"; exit 1)
	@mv $(FPK_FILE) $(APP_NAME)-$(ARCH).fpk

# 打包 → 卸载旧版本 → 安装新版本 → 清理安装包
run: build
	@echo "==> 正在卸载旧版本..."
	@sudo appcenter-cli uninstall $(APP_NAME) || true
	@echo "==> 正在安装新版本..."
	@sudo appcenter-cli install-fpk $(APP_NAME)-$(ARCH).fpk
	@echo "==> 安装完成!"
	@$(MAKE) clean
	@echo "==> 全部完成!"
