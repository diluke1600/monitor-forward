package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// Monitor 负责周期性执行 SQL 并根据规则判断是否报警
type Monitor struct {
	db          *sql.DB
	cfg         *ParsedConfig
	feishu      *FeishuClient
	logger      *log.Logger
	stopChan    chan struct{}
	stoppedChan chan struct{}
}

// NewMonitor 创建 Monitor
func NewMonitor(db *sql.DB, cfg *ParsedConfig, feishu *FeishuClient, logger *log.Logger) *Monitor {
	return &Monitor{
		db:          db,
		cfg:         cfg,
		feishu:      feishu,
		logger:      logger,
		stopChan:    make(chan struct{}),
		stoppedChan: make(chan struct{}),
	}
}

// Start 启动监控协程
func (m *Monitor) Start() {
	go m.loop()
}

// Stop 停止监控
func (m *Monitor) Stop() {
	close(m.stopChan)
	<-m.stoppedChan
}

func (m *Monitor) loop() {
	defer close(m.stoppedChan)
	ticker := time.NewTicker(m.cfg.Interval)
	defer ticker.Stop()

	m.logger.Printf("monitor started, interval=%s, rules=%d\n", m.cfg.Interval, len(m.cfg.Rules))

	for {
		select {
		case <-m.stopChan:
			m.logger.Println("monitor stopping...")
			return
		case now := <-ticker.C:
			m.runOnce(now)
		}
	}
}

// runOnce 执行一轮所有规则检查
func (m *Monitor) runOnce(now time.Time) {
	ctx, cancel := context.WithTimeout(context.Background(), m.cfg.Interval/2)
	defer cancel()

	for _, rule := range m.cfg.Rules {
		val, err := m.execRule(ctx, rule)
		if err != nil {
			m.logger.Printf("rule [%s] exec error: %v\n", rule.Name, err)
			continue
		}

		if compareValue(val, rule.Threshold, rule.Compare) {
			m.logger.Printf("rule [%s] triggered: value=%.2f, threshold=%s %.2f\n",
				rule.Name, val, string(rule.Compare), rule.Threshold)

			if err := m.feishu.SendAlarm(ctx, rule, val, now); err != nil {
				m.logger.Printf("send feishu alarm failed for rule [%s]: %v\n", rule.Name, err)
			}
		} else {
			m.logger.Printf("rule [%s] ok: value=%.2f, threshold=%s %.2f\n",
				rule.Name, val, string(rule.Compare), rule.Threshold)
		}
	}
}

// execRule 执行单条 SQL，返回首行首列的数值
func (m *Monitor) execRule(ctx context.Context, rule Rule) (float64, error) {
	if rule.SQL == "" {
		return 0, errors.New("sql is empty")
	}

	row := m.db.QueryRowContext(ctx, rule.SQL)

	// 尝试按 float64 扫描
	var fVal float64
	if err := row.Scan(&fVal); err == nil {
		return fVal, nil
	}

	// 再尝试按 int64 扫描
	var iVal int64
	if err := row.Scan(&iVal); err == nil {
		return float64(iVal), nil
	}

	return 0, fmt.Errorf("cannot scan result for rule [%s]", rule.Name)
}

// compareValue 根据操作符比较 value 与阈值
func compareValue(value, threshold float64, op CompareOp) bool {
	switch op {
	case CompareGT:
		return value > threshold
	case CompareGTE:
		return value >= threshold
	case CompareLT:
		return value < threshold
	case CompareLTE:
		return value <= threshold
	case CompareEQ:
		return value == threshold
	case CompareNEQ:
		return value != threshold
	default:
		// 未知操作符，默认不触发
		return false
	}
}
