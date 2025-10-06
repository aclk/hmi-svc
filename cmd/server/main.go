package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// 初始化应用程序
	app, err := InitializeApplication()
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}

	// 获取配置
	port := app.Config.GetString("server.port")
	if port == "" {
		port = "8080"
	}

	// 设置路由
	app.Router.Setup()

	// 设置HTTP服务器
	server := &http.Server{
		Addr:              "0.0.0.0:" + port,
		Handler:           app.Router.Engine(),
		ReadHeaderTimeout: 60 * time.Second, // 防止Slowloris攻击
		ReadTimeout:       5 * time.Minute,
		WriteTimeout:      10 * time.Minute,
		IdleTimeout:       120 * time.Second,
	}

	// 启动服务器
	go func() {
		app.Logger.Info(fmt.Sprintf("Starting VLM HMI Backend v1 on port %s", port))
		app.Logger.Info("API Documentation available at: http://localhost:" + port + "/swagger/index.html")
		app.Logger.Info("Health Check available at: http://localhost:" + port + "/health")
		app.Logger.Info("WebSocket available at: ws://localhost:" + port + "/ws")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	app.Logger.Info("Shutting down server...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 关闭服务注册表
	if err := app.Registry.Shutdown(ctx); err != nil {
		app.Logger.Error("Failed to shutdown service registry: " + err.Error())
	}

	// 关闭HTTP服务器
	if err := server.Shutdown(ctx); err != nil {
		app.Logger.Error("Failed to shutdown server: " + err.Error())
	}

	app.Logger.Info("Server shutdown completed")
}