// 麟州集服务入口：装配配置、存储、模块清单与 HTTP 路由，不含业务逻辑。
// 全仓库唯一 main 包与路由总注册点（WORKFLOW 第 4.2 节）。
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/pipip677/linzhouji/internal/auth"
	"github.com/pipip677/linzhouji/internal/config"
	"github.com/pipip677/linzhouji/internal/modules"
	"github.com/pipip677/linzhouji/internal/modules/dice"
	"github.com/pipip677/linzhouji/internal/modules/drink"
	"github.com/pipip677/linzhouji/internal/modules/mahjong"
	"github.com/pipip677/linzhouji/internal/modules/wheel"
	"github.com/pipip677/linzhouji/internal/platform"
	"github.com/pipip677/linzhouji/internal/storage"
)

func main() {
	cfg := config.Load()
	if cfg.JWTSecret == "" {
		log.Fatal("缺少 LINZHOUJI_JWT_SECRET 环境变量（见 .env.example）")
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := storage.Open(ctx, cfg.DBPath)
	if err != nil {
		log.Fatalf("存储初始化失败: %v", err)
	}
	defer db.Close()

	// platform 存储是业务模块访问房间/成员能力的统一防腐入口。
	platformStore := platform.NewStore(db)

	// 平台鉴权存储提前创建，供需要用户资料的模块（mahjong）做防腐适配。
	authStore := auth.NewStore(db)

	// 模块清单：新模块在此加一行即可，平台代码零改动。
	mods := []modules.Module{
		drink.New(db, platformStore),
		mahjong.New(db, mahjongUserProvider{store: authStore}),
		dice.New(),
		wheel.New(db),
	}
	if err := storage.Migrate(ctx, db, mods); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 平台鉴权层装配（store → service → server，依赖单向）。
	wxClient := auth.NewHTTPWxClient(cfg.WxAppID, cfg.WxAppSecret)
	authSvc := auth.NewService(authStore, wxClient, cfg.JWTSecret, cfg.JWTTTL, cfg.DevLogin)
	avatarDir := cfg.AvatarDir
	if avatarDir == "" {
		avatarDir = filepath.Join(filepath.Dir(cfg.DBPath), "avatars")
	}
	avatars, err := auth.NewAvatarStore(avatarDir, cfg.PublicAPIURL)
	if err != nil {
		log.Fatalf("头像存储初始化失败: %v", err)
	}
	authSvc.WithAvatars(avatars)
	authSrv := auth.NewServer(authSvc)

	rootMux := http.NewServeMux()
	registerHealth(rootMux, db)
	registerModules(rootMux, mods)

	// 公开路由：登录与健康检查。
	authSrv.RegisterRoutes(rootMux)

	// 受保护路由：模块路由统一挂在鉴权中间件之后。
	protectedMux := http.NewServeMux()
	authSrv.RegisterProfileRoutes(protectedMux)
	protectedMux.HandleFunc("GET /v1/me", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, http.StatusOK, auth.MustCurrentUser(req.Context()))
	})
	// platform 房间生命周期路由；微信凭证齐全时启用小程序码生成。
	roomSvc := platform.NewService(platformStore, cfg.RoomMaxMember)
	if cfg.WxAppID != "" && cfg.WxAppSecret != "" {
		tokenProvider := platform.NewHTTPTokenProvider(cfg.WxAppID, cfg.WxAppSecret)
		qrClient := platform.NewHTTPWxacodeClient(tokenProvider, cfg.WxJoinPage)
		roomSvc.WithWxacode(qrClient, cfg.WxJoinPage)
	} else {
		log.Print("未配置微信 AppID/Secret，房间小程序码接口将返回 503")
	}
	platform.NewServer(roomSvc).RegisterRoutes(protectedMux)
	for _, mod := range mods {
		mod.RegisterRoutes(protectedMux)
	}
	guarded := authSrv.Middleware(protectedMux)
	// 精确路径与子树同时挂载，避免 ServeMux 把 /v1/rooms 307 到带斜杠形式。
	rootMux.Handle("/v1/rooms", guarded)
	rootMux.Handle("/v1/rooms/", guarded)
	rootMux.Handle("/v1/me", guarded)
	rootMux.Handle("/v1/me/", guarded)
	// mahjong 模块用独立前缀 /v1/mahjong/*。
	rootMux.Handle("/v1/mahjong/", guarded)
	rootMux.Handle("/v1/wheel/", guarded)

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           withLogging(rootMux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("麟州集 API 监听 %s，已装载模块 %d 个，dev-login=%v",
			cfg.HTTPAddr, len(mods), cfg.DevLogin)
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
	entryPaths := map[string]string{
		"drink":   "/pages/room/join",
		"mahjong": "/pages/mahjong/index",
		"dice":    "/modules/dice/pages/index",
		"wheel":   "/modules/wheel/pages/index",
	}
	infos := make([]modules.Info, 0, len(mods))
	for i, mod := range mods {
		infos = append(infos, modules.Descriptor(mod, true, entryPaths[mod.Name()], i+1))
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
