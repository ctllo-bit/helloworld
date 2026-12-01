.DEFAULT_GOAL := run

.PHONY: build clean run

APP_NAME = helloworld
FPK_FILE = $(APP_NAME).fpk

clean:
	@echo "==> 正在清理 fpk..."
	@rm -f $(FPK_FILE)

build:
	@echo "==> 正在打包 fpk..."
	@fnpack build --nosign

# 打包 → 卸载旧版本 → 安装新版本 → 清理安装包
run: build
	@echo "==> 正在卸载旧版本..."
	@sudo appcenter-cli uninstall $(APP_NAME) || true
	@echo "==> 正在安装新版本..."
	@sudo appcenter-cli install-fpk $(FPK_FILE)
	@echo "==> 安装完成!"
	@$(MAKE) clean
	@echo "==> 全部完成!"
