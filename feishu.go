package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// FeishuClient 负责向飞书发送卡片消息
type FeishuClient struct {
	webhookURL  string
	titlePrefix string
	httpClient  *http.Client
}

// NewFeishuClient 创建飞书客户端
func NewFeishuClient(cfg FeishuConfig) *FeishuClient {
	return &FeishuClient{
		webhookURL:  cfg.WebhookURL,
		titlePrefix: cfg.TitlePrefix,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// AlarmPayload 飞书机器人交互卡片消息结构
// 这里只定义需要用到的字段即可
type AlarmPayload struct {
	MsgType string      `json:"msg_type"`
	Card    interface{} `json:"card"`
}

// SendAlarm 发送报警卡片
func (c *FeishuClient) SendAlarm(ctx context.Context, rule Rule, value float64, now time.Time) error {
	if c.webhookURL == "" {
		return fmt.Errorf("feishu webhook_url is empty")
	}

	title := fmt.Sprintf("%s%s - 触发阈值", c.titlePrefix, rule.Name)
	timeStr := now.Format("2006-01-02 15:04:05")

	card := map[string]interface{}{
		"config": map[string]interface{}{
			"wide_screen_mode": true,
		},
		"header": map[string]interface{}{
			"title": map[string]interface{}{
				"tag":     "plain_text",
				"content": title,
			},
		},
		"elements": []interface{}{
			map[string]interface{}{
				"tag": "div",
				"text": map[string]interface{}{
					"tag":     "lark_md",
					"content": fmt.Sprintf("**规则名称：** %s", rule.Name),
				},
			},
			map[string]interface{}{
				"tag": "div",
				"text": map[string]interface{}{
					"tag":     "lark_md",
					"content": fmt.Sprintf("**报警描述：** %s", rule.Description),
				},
			},
			map[string]interface{}{
				"tag": "div",
				"text": map[string]interface{}{
					"tag": "lark_md",
					"content": fmt.Sprintf("**当前值：** %.2f\n**阈值条件：** %s %.2f",
						value, string(rule.Compare), rule.Threshold),
				},
			},
			map[string]interface{}{
				"tag": "div",
				"text": map[string]interface{}{
					"tag":     "lark_md",
					"content": fmt.Sprintf("**SQL：** `%s`", rule.SQL),
				},
			},
			map[string]interface{}{
				"tag": "hr",
			},
			map[string]interface{}{
				"tag": "note",
				"elements": []interface{}{
					map[string]interface{}{
						"tag":     "plain_text",
						"content": fmt.Sprintf("时间：%s", timeStr),
					},
				},
			},
		},
	}

	payload := AlarmPayload{
		MsgType: "interactive",
		Card:    card,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.webhookURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("feishu webhook returned status %s", resp.Status)
	}

	return nil
}


