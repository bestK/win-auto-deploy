package server

import (
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"github.com/bestk/win-auto-deploy/pkg/models"
	"github.com/gofiber/fiber/v2"
)

type Server struct {
	Port     int
	ConfPath string
}

func New(port int, confPath string) *Server {
	return &Server{
		Port:     port,
		ConfPath: confPath,
	}
}

func (s *Server) Start() error {
	if s.ConfPath == "" {
		pwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("获取当前目录失败: %v", err)
		}
		s.ConfPath = filepath.Join(pwd, "config.json")
	}

	log.Printf("服务器模式启动 - 端口: %d, 配置文件: %s", s.Port, s.ConfPath)

	app := fiber.New(fiber.Config{
		AppName: "WIN-AUTO-DEPLOY",
	})

	api := app.Group("/api")
	s.registerRoutes(api)

	addr := fmt.Sprintf(":%d", s.Port)
	return app.Listen(addr)
}

func (s *Server) registerRoutes(api fiber.Router) {
	api.Get("/probe", s.handleProbe)
	api.Post("/deploy", s.handleDeploy)
	api.Post("/upload/:folder", s.handleUpload)
}

// handleProbe 探针 返回 server 的配置信息
func (s *Server) handleProbe(c *fiber.Ctx) error {
	conf, err := os.ReadFile(s.ConfPath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "读取配置文件失败",
		})
	}

	confMap := make(map[string]interface{})
	err = json.Unmarshal(conf, &confMap)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "解析配置文件失败",
		})
	}
	return c.JSON(fiber.Map{
		"status": "ok",
		"data":   confMap,
	})
}

// handleDeploy 部署请求
func (s *Server) handleDeploy(c *fiber.Ctx) error {
	params := new(models.DeployRequest)
	if err := c.BodyParser(params); err != nil {
		slog.Error("部署请求参数解析失败", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  http.StatusBadRequest,
			"message": "解析请求参数失败",
			"error":   err.Error(),
		})
	}

	if err := params.Validate(); err != nil {
		slog.Error("部署请求参数验证失败", "error", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  http.StatusBadRequest,
			"message": "解析请求参数失败",
			"error":   err.Error(),
		})
	}

	slog.Info("部署请求", "params", params)

	return c.JSON(fiber.Map{
		"status": "ok",
		"data":   params,
	})
}

// handleUpload 上传请求
func (s *Server) handleUpload(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status": "ok",
		"data":   "upload",
	})
}
