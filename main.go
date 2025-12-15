package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/IMBotPlatform/example/app"
	"github.com/IMBotPlatform/IMBotCore/pkg/command"
	"github.com/IMBotPlatform/IMBotCore/pkg/platform/wecom"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

// config 描述机器人运行所需的全部命令行参数。
type config struct {
	token          string        // 企业微信回调 token，必填项。
	encodingAESKey string        // 企业微信 EncodingAESKey，用于消息加解密，必填项。
	corpID         string        // 企业微信 CorpID，用于身份校验，必填项。
	sessionTTL     time.Duration // 会话保持时长，控制 Bot 缓存周期。
	refreshTimeout time.Duration // 刷新会话的最大等待时间，控制超时策略。
	listenAddr     string        // HTTP 服务监听地址。
	logFile        string        // 日志文件输出路径（终端双写）。
}

// parseConfig 解析环境配置，返回经校验的配置。
func parseConfig() (*config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")

	// 1. 设置默认值
	v.SetDefault("server.addr", ":8080")
	v.SetDefault("logging.file", "logs/bot.log")
	v.SetDefault("bot.session_ttl", time.Minute)
	v.SetDefault("bot.refresh_timeout", 2*time.Second)

	// 2. 绑定环境变量
	_ = v.BindEnv("server.addr", "BOT_ADDR")
	_ = v.BindEnv("logging.file", "BOT_LOG_FILE")
	_ = v.BindEnv("bot.session_ttl", "BOT_SESSION_TTL")
	_ = v.BindEnv("bot.refresh_timeout", "BOT_TIMEOUT")
	_ = v.BindEnv("wecom.token", "WECOM_TOKEN")
	_ = v.BindEnv("wecom.encoding_aes_key", "WECOM_ENCODING_AES_KEY")
	_ = v.BindEnv("wecom.corp_id", "WECOM_CORP_ID")

	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("读取配置文件失败: %w", err)
		}
	}

	cfg := &config{
		token:          v.GetString("wecom.token"),
		encodingAESKey: v.GetString("wecom.encoding_aes_key"),
		corpID:         v.GetString("wecom.corp_id"),
		sessionTTL:     v.GetDuration("bot.session_ttl"),
		refreshTimeout: v.GetDuration("bot.refresh_timeout"),
		listenAddr:     v.GetString("server.addr"),
		logFile:        v.GetString("logging.file"),
	}

	// 必填校验
	if cfg.token == "" {
		return nil, fmt.Errorf("必须提供 token，请设置环境变量 WECOM_TOKEN")
	}
	if cfg.encodingAESKey == "" {
		return nil, fmt.Errorf("必须提供 encoding-aes-key，请设置环境变量 WECOM_ENCODING_AES_KEY")
	}
	if cfg.corpID == "" {
		return nil, fmt.Errorf("必须提供 corp-id，请设置环境变量 WECOM_CORP_ID")
	}

	return cfg, nil
}

// setupLogger 创建一个同时写入终端与文件的 logger。
func setupLogger(path string) (*log.Logger, io.Writer, func() error, error) {
	if path == "" {
		path = "logs/bot.log"
	}

	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, nil, nil, fmt.Errorf("创建日志目录失败: %w", err)
		}
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("打开日志文件失败: %w", err)
	}

	multiWriter := io.MultiWriter(os.Stdout, file)
	logger := log.New(multiWriter, "[IMBot] ", log.LstdFlags|log.Lmicroseconds|log.Lshortfile)

	closeFn := func() error {
		return file.Close()
	}

	return logger, multiWriter, closeFn, nil
}

func main() {
	cfg, err := parseConfig()
	if err != nil {
		log.Fatalf("解析命令行参数失败: %v", err)
	}

	logger, logWriter, closeLog, err := setupLogger(cfg.logFile)
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	defer func() {
		if closeLog != nil {
			if closeErr := closeLog(); closeErr != nil {
				log.Printf("关闭日志文件失败: %v", closeErr)
			}
		}
	}()

	log.SetOutput(logWriter)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds | log.Lshortfile)
	logger.Printf("日志初始化完成，输出路径=%s", cfg.logFile)

	// 初始化企业微信bot
	crypt, err := wecom.NewCrypt(cfg.token, cfg.encodingAESKey, cfg.corpID)
	if err != nil {
		log.Fatalf("init crypt: %v", err)
	}

	var bot *wecom.Bot
	bot, err = wecom.NewBot(
		crypt,
		cfg.sessionTTL,
		cfg.refreshTimeout,
		app.NewAppRouter(
			command.NewMemoryStore(),
			app.PipelineOptions{
				Logger: logger,
			},
		),
	)
	if err != nil {
		log.Fatalf("init bot: %v", err)
	}

	// 初始化 HTTP 服务
	gin.DefaultWriter = logWriter
	gin.DefaultErrorWriter = logWriter
	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())
	engine.Any("/callback/command", func(c *gin.Context) {
		start := time.Now()
		bodyPreview := ""
		if c.Request.Body != nil {
			if bodyBytes, readErr := io.ReadAll(c.Request.Body); readErr != nil {
				logger.Printf("HTTP 读取请求体失败: %v", readErr)
			} else {
				if len(bodyBytes) > 512 {
					bodyPreview = string(bodyBytes[:512]) + "...(truncated)"
				} else {
					bodyPreview = string(bodyBytes)
				}
				c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))
			}
		}
		logger.Printf("HTTP 请求开始 method=%s path=%s ip=%s query=%s body=%q", c.Request.Method, c.Request.URL.Path, c.ClientIP(), c.Request.URL.RawQuery, bodyPreview)
		bot.ServeHTTP(c.Writer, c.Request)
		logger.Printf("HTTP 请求结束 path=%s status=%d bytes=%d latency=%s", c.Request.URL.Path, c.Writer.Status(), c.Writer.Size(), time.Since(start))
	})

	logger.Printf("IMBot listening on %s", cfg.listenAddr)
	if err := engine.Run(cfg.listenAddr); err != nil {
		log.Fatalf("listen and serve: %v", err)
	}
}
