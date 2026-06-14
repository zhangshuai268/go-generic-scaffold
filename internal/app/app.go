package app

import (
	"context"
	"fmt"
	"go-web-scaffold/internal/config"
	"go-web-scaffold/internal/handler"
	"go-web-scaffold/internal/middleware"
	"go-web-scaffold/internal/model"
	"go-web-scaffold/internal/router"
	"go-web-scaffold/internal/websocket"
	"go-web-scaffold/pkg/httpclient"
	"go-web-scaffold/pkg/logger"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/julienschmidt/httprouter"
)

// App 应用实例
type App struct {
	Config    *config.Config
	Logger    *logger.Logger
	DB        *model.Database
	WSManager *websocket.Manager
	HTTP      *httpclient.Client
	Server    *http.Server
}

// New 创建应用实例
func New() (*App, error) {
	// 确定配置文件路径
	configPath := getConfigPath()

	// 加载配置
	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	// 初始化日志
	log, err := logger.New(cfg.Log.Level, cfg.Log.FilePath, cfg.Log.MaxSize, cfg.Log.MaxAge, cfg.Log.MaxBackups)
	if err != nil {
		return nil, fmt.Errorf("init logger: %w", err)
	}

	app := &App{
		Config: cfg,
		Logger: log,
	}

	// 初始化数据库
	if cfg.Database.Host != "" {
		db, err := model.NewDatabase(cfg.Database, log)
		if err != nil {
			return nil, fmt.Errorf("init database: %w", err)
		}
		app.DB = db
	}

	// 初始化 HTTP 客户端
	app.HTTP = httpclient.New(httpclient.Options{
		ConnectTimeout:        time.Duration(cfg.HTTPClient.ConnectTimeout) * time.Millisecond,
		KeepAlive:             time.Duration(cfg.HTTPClient.KeepAlive) * time.Second,
		MaxIdleConns:          cfg.HTTPClient.MaxIdleConns,
		MaxIdleConnsPerHost:   cfg.HTTPClient.MaxIdleConnsPerHost,
		IdleConnTimeout:       time.Duration(cfg.HTTPClient.IdleConnTimeout) * time.Second,
		ResponseHeaderTimeout: time.Duration(cfg.HTTPClient.ResponseHeaderTimeout) * time.Millisecond,
		TotalTimeout:          time.Duration(cfg.HTTPClient.TotalTimeout) * time.Second,
		Retry:                 cfg.HTTPClient.Retry,
	})

	// 初始化 WebSocket 管理器
	if cfg.WebSocket.Enabled {
		app.WSManager = websocket.NewManager(log)
	}

	return app, nil
}

// Run 启动应用
func (a *App) Run() error {
	r := httprouter.New()
	r.PanicHandler = middleware.PanicHandler(a.Logger)
	r.NotFound = http.HandlerFunc(middleware.NotFoundHandler(a.Logger))

	r.GET(a.Config.Health.Path, handler.HealthCheck)

	router.RegisterRoutes(r, a)

	if a.Config.WebSocket.Enabled && a.WSManager != nil {
		r.GET(a.Config.WebSocket.Path, a.WSManager.HandleUpgrade)
	}

	a.Server = &http.Server{
		Addr:         a.Config.Server.Addr,
		Handler:      middleware.LoggingMiddleware(a.Logger, r),
		ReadTimeout:  time.Duration(a.Config.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(a.Config.Server.WriteTimeout) * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		a.Logger.Info("HTTP server listening on %s", a.Config.Server.Addr)
		if err := a.Server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			a.Logger.Fatal("Server error: %v", err)
		}
	}()

	<-quit
	a.Logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := a.Server.Shutdown(ctx); err != nil {
		a.Logger.Error("Server forced to shutdown: %v", err)
		return err
	}

	if a.DB != nil {
		a.DB.Close()
	}

	a.Logger.Info("Server exited gracefully")
	return nil
}

func getConfigPath() string {
	if path := os.Getenv("CONFIG_PATH"); path != "" {
		return path
	}
	if len(os.Args) > 1 {
		return os.Args[1]
	}
	return "./configs/config.yaml"
}
