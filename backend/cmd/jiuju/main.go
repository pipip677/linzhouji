// 神木酒局服务入口：装配配置、存储、模块清单与 HTTP 路由，不含业务逻辑。
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/pipip677/shenmu-jiuju/internal/config"
	"github.com/pipip677/shenmu-jiuju/internal/modules"
	"github.com/pipip677/shenmu-jiuju/internal/modules/drink"
	"github.com/pipip677/shenmu-jiuju/internal/storage"
)

func main() {
	cfg := config.Load()
	if cfg.JWTSecret == "" {
		log.Fatal("缺少 JIUJU_JWT_SECRET 环境变量（见 .env.example）")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := storage.Open(ctx, cfg.DBPath)
	if err != nil {
		log.Fatalf("存储初始化失败: %v", err)
	}
	defer db.Close()

	// 模块清单：新模块在此加一行即可，平台代码零改动。
	mods := []modules.Module{drink.New()}
	if err := storage.Migrate(ctx, db, mods); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	mux := http.NewServeMux()
	registerHealth(mux, db)
	registerModules(mux, mods)
	for _, mod := range mods {
		mod.RegisterRoutes(mux)
	}

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           withLogging(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("神木酒局 API 监听 %s，已装载模块 %d 个", cfg.HTTPAddr, len(mods))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP 服务退出: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("收到退出信号，优雅关闭…")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("关闭超时: %v", err)
	}
}

func registerHealth(mux *http.ServeMux, db interface{ PingContext(context.Context) error }) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, req *http.Request) {
		if err := db.PingContext(req.Context()); err != nil {
			http.Error(w, "db unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready\n"))
	})
}

func registerModules(mux *http.ServeMux, mods []modules.Module) {
	infos := make([]modules.Info, 0, len(mods))
	for i, mod := range mods {
		infos = append(infos, modules.Descriptor(mod, true, "/pages/room/join", i+1))
	}
	mux.HandleFunc("GET /v1/modules", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"modules": infos})
	})
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, req)
		log.Printf("%s %s %s", req.Method, req.URL.Path, time.Since(start))
	})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("写响应失败: %v", err)
	}
}
