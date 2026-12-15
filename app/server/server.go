package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	appName       = "helloworld"
	gatewayPrefix = "/app/" + appName // 反代前缀
	rootDir       = "/var/apps/" + appName + "/target/www"
	sockPath      = "/var/apps/" + appName + "/target/app.sock"
)

// stripPrefixMiddleware: 处理网关保留前缀转发
// - /app/helloworld        -> 302 到 /app/helloworld/
// - /app/helloworld/x.html -> 剥成 /x.html 交给下一层
// - /app/helloworld/       -> 剥成 / 交给下一层
func stripPrefixMiddleware(prefix string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 无尾斜杠的根路径 -> 重定向加斜杠
		if r.URL.Path == prefix {
			http.Redirect(w, r, prefix+"/", http.StatusFound)
			return
		}

		// 剥离前缀
		if strings.HasPrefix(r.URL.Path, prefix) {
			r.URL.Path = strings.TrimPrefix(r.URL.Path, prefix)
			if r.URL.Path == "" {
				r.URL.Path = "/"
			}
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	// 清理旧 socket（进程异常退出时可能残留）
	if err := os.Remove(sockPath); err != nil && !os.IsNotExist(err) {
		log.Fatalf("remove old socket: %v", err)
	}

	// 监听 Unix Socket
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	// 收紧权限：只允许属主访问，避免同机任意用户连接
	if err := os.Chmod(sockPath, 0o600); err != nil {
		log.Fatalf("chmod socket: %v", err)
	}

	log.Printf("listening on %s ", sockPath)

	// 内部 handler: 静态文件服务
	fileServer := http.FileServer(http.Dir(rootDir))
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 根路径显式落到 index.html，防止 http.FileServer 在 rootDir 没有 index.html 时把目录里所有文件名列出来。
		if r.URL.Path == "/" {
			http.ServeFile(w, r, filepath.Join(rootDir, "index.html"))
			return
		}
		fileServer.ServeHTTP(w, r)
	})

	// 剥前缀
	handler := stripPrefixMiddleware(gatewayPrefix, inner)

	// 构造 http.Server，配置超时与优雅关闭
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second, // 防慢速头攻击
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// 优雅关闭
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		log.Println("shutting down...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("serve: %v", err)
	}
}
