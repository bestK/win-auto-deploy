package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/bestk/win-auto-deploy/cmd/wad/client"
	"github.com/bestk/win-auto-deploy/cmd/wad/server"
	"github.com/bestk/win-auto-deploy/pkg/logger"
)

func main() {
	mode := flag.String("mode", "server", "运行模式 (deploy|server)")
	port := flag.Int("port", 8080, "服务器端口")
	confPath := flag.String("conf", "", "配置文件路径")
	flag.Parse()

	if err := logger.InitWithDefaultPath(); err != nil {
		fmt.Printf("初始化日志失败: %v\n", err)
		os.Exit(1)
	}

	slog.Info("启动程序", "mode", *mode, "port", *port)

	var err error

	switch *mode {
	case "server":
		srv := server.New(*port, *confPath)
		err = srv.Start()
	case "deploy":
		cli := client.New()
		err = cli.Start()
	default:
		err = fmt.Errorf("未知的运行模式: %s", *mode)
	}

	if err != nil {
		slog.Error("启动失败", "error", err)
		os.Exit(1)
	}
}
