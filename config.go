package main

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// CompareOp 定义阈值比较符号
type CompareOp string

const (
	CompareGT  CompareOp = ">"
	CompareGTE CompareOp = ">="
	CompareLT  CompareOp = "<"
	CompareLTE CompareOp = "<="
	CompareEQ  CompareOp = "=="
	CompareNEQ CompareOp = "!="
)

// Rule 单条监控规则
type Rule struct {
	Name        string    `yaml:"name"`
	Description string    `yaml:"description"`
	SQL         string    `yaml:"sql"`
	Threshold   float64   `yaml:"threshold"`
	Compare     CompareOp `yaml:"compare"`
}

// MySQLConfig MySQL 连接配置
type MySQLConfig struct {
	DSN string `yaml:"dsn"`
}

// FeishuConfig 飞书配置
type FeishuConfig struct {
	WebhookURL  string `yaml:"webhook_url"`
	TitlePrefix string `yaml:"title_prefix"`
}

// Config 总配置
type Config struct {
	MySQL           MySQLConfig  `yaml:"mysql"`
	MonitorInterval string       `yaml:"monitor_interval"`
	Feishu          FeishuConfig `yaml:"feishu"`
	Rules           []Rule       `yaml:"rules"`
}

// ParsedConfig 带解析后的配置
type ParsedConfig struct {
	Config
	Interval time.Duration
}

// LoadConfig 从文件加载配置并解析监控间隔
func LoadConfig(path string) (*ParsedConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	if cfg.MonitorInterval == "" {
		cfg.MonitorInterval = "60s"
	}

	interval, err := time.ParseDuration(cfg.MonitorInterval)
	if err != nil {
		return nil, err
	}

	return &ParsedConfig{
		Config:   cfg,
		Interval: interval,
	}, nil
}


