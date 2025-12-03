package main

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	"github.com/kardianos/service"
)

// program 实现 service.Interface，用于 Windows 服务运行
type program struct {
	configPath string
	logger     *log.Logger
	monitor    *Monitor
}

func newProgram(configPath string) *program {
	// 默认输出到 stdout
	logger := log.New(os.Stdout, "[monitor] ", log.LstdFlags|log.Lshortfile)

	// 尝试将日志写到可执行文件同目录下，便于诊断服务启动失败（1067）原因
	if exePath, err := os.Executable(); err == nil {
		logDir := filepath.Dir(exePath)
		logFile := filepath.Join(logDir, "monitor-forward.log")
		if f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644); err == nil {
			logger = log.New(f, "[monitor] ", log.LstdFlags|log.Lshortfile)
		}
	}

	return &program{
		configPath: configPath,
		logger:     logger,
	}
}

// Start 在服务启动时调用
func (p *program) Start(s service.Service) error {
	go p.run()
	return nil
}

// Stop 在服务停止时调用
func (p *program) Stop(s service.Service) error {
	if p.monitor != nil {
		p.logger.Println("service stopping monitor...")
		p.monitor.Stop()
	}
	p.logger.Println("service stopped")
	return nil
}

// run 执行与原 main 类似的逻辑
func (p *program) run() {
	cfg, err := LoadConfig(p.configPath)
	if err != nil {
		p.logger.Fatalf("load config failed: %v", err)
	}

	if cfg.MySQL.DSN == "" {
		p.logger.Fatalf("mysql.dsn must not be empty")
	}
	if cfg.Feishu.WebhookURL == "" {
		p.logger.Fatalf("feishu.webhook_url must not be empty")
	}

	db, err := sql.Open("mysql", cfg.MySQL.DSN)
	if err != nil {
		p.logger.Fatalf("open mysql failed: %v", err)
	}
	// 注意：Windows 服务场景下不使用 defer 关闭，由系统回收；Stop 中会触发 monitor.Stop

	if err := db.Ping(); err != nil {
		p.logger.Fatalf("ping mysql failed: %v", err)
	}

	feishuClient := NewFeishuClient(cfg.Feishu)

	p.monitor = NewMonitor(db, cfg, feishuClient, p.logger)
	p.monitor.Start()

	p.logger.Println("monitor service started")
}
