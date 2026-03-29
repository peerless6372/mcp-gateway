package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

var logger *zap.Logger

func main() {
	// 初始化配置
	configFile := os.Getenv("MCP_CONFIG")
	if configFile == "" {
		configFile = "config.yaml"
	}

	viper.SetConfigFile(configFile)
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("读取配置失败：%v", err)
	}

	// 初始化日志
	var err error
	logger, err = zap.NewProduction()
	if err != nil {
		log.Fatalf("初始化日志失败：%v", err)
	}
	defer logger.Sync()

	// 初始化 Gin
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(loggerMiddleware())

	// 注册路由
	setupRoutes(r)

	// 启动服务
	port := viper.GetString("server.port")
	if port == "" {
		port = "8080"
	}

	logger.Info("MCP Gateway 启动", zap.String("port", port))
	fmt.Printf("🚀 MCP Gateway 运行在 http://localhost:%s\n", port)
	fmt.Printf("📡 MCP 端点：http://localhost:%s/mcp\n", port)
	fmt.Printf("📊 健康检查：http://localhost:%s/health\n", port)

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("启动服务失败：%v", err)
	}
}

func loggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		logger.Info("请求",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.Path),
			zap.String("ip", c.ClientIP()),
		)
		c.Next()
	}
}

func setupRoutes(r *gin.Engine) {
	// 健康检查
	r.GET("/health", func(c *gin.JSON) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// MCP 端点
	r.GET("/mcp", handleMCP)
	r.POST("/mcp", handleMCP)

	// 工具列表
	r.GET("/tools", handleListTools)

	// 调用工具
	r.POST("/tools/:name/call", handleCallTool)

	// 仪表盘
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"name":    "MCP Gateway",
			"version": "0.1.0",
			"status":  "running",
		})
	})
}

func handleMCP(c *gin.Context) {
	// MCP 协议处理
	c.JSON(200, gin.H{
		"jsonrpc": "2.0",
		"result": gin.H{
			"protocolVersion": "2024-11-05",
			"serverInfo": gin.H{
				"name":    "mcp-gateway",
				"version": "0.1.0",
			},
			"capabilities": gin.H{
				"tools": gin.H{
					"listChanged": true,
				},
			},
		},
	})
}

func handleListTools(c *gin.Context) {
	// TODO: 从配置加载工具列表
	tools := []gin.H{
		{
			"name":        "weather",
			"description": "查询天气信息",
			"inputSchema": gin.H{
				"type": "object",
				"properties": gin.H{
					"location": gin.H{
						"type":        "string",
						"description": "城市名称",
					},
				},
				"required": []string{"location"},
			},
		},
	}
	c.JSON(200, gin.H{"tools": tools})
}

func handleCallTool(c *gin.Context) {
	toolName := c.Param("name")
	
	var req struct {
		Arguments map[string]interface{} `json:"arguments"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// TODO: 根据工具名调用对应的 API
	logger.Info("调用工具",
		zap.String("tool", toolName),
		zap.Any("args", req.Arguments),
	)

	c.JSON(200, gin.H{
		"content": []gin.H{
			{
				"type": "text",
				"text": fmt.Sprintf("工具 %s 调用成功", toolName),
			},
		},
	})
}
