package feishu

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/test-agent/backend/internal/channel"
)

type Adapter struct {
	appID     string
	appSecret string
	client    *http.Client
	apiURL    string
}

func NewAdapter(appID, appSecret string) *Adapter {
	return &Adapter{
		appID:     appID,
		appSecret: appSecret,
		client:    &http.Client{Timeout: 30 * 1000000000},
		apiURL:    "https://open.feishu.cn/open-apis/bot/v2/hook",
	}
}

func (a *Adapter) Name() string {
	return "feishu"
}

func (a *Adapter) Start(ctx context.Context, handler channel.ChannelHandler) error {
	return nil
}

func (a *Adapter) Stop(ctx context.Context) error {
	return nil
}

func (a *Adapter) Send(ctx context.Context, msg channel.OutgoingMessage) error {
	if msg.Type == "" {
		msg.Type = channel.MessageTypeText
	}

	postData := map[string]interface{}{
		"msg_type":   "post",
		"receive_id": "open_id",
		"content": map[string]interface{}{
			"post": map[string]interface{}{
				"zh_cn": map[string]interface{}{
					"title":   msg.Content,
					"content": []map[string]string{{"tag": "text", "text": msg.Content}},
				},
			},
		},
	}

	if msg.MediaURL != "" {
		contentMap := postData["content"].(map[string]interface{})["post"].(map[string]interface{})["zh_cn"].(map[string]interface{})
		contentSlice := contentMap["content"].([]map[string]string)
		if len(contentSlice) > 0 {
			contentSlice[0]["tag"] = "img"
			contentSlice[0]["text"] = msg.MediaURL
		}
	}

	body, err := json.Marshal(postData)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	url := fmt.Sprintf("%s?app_id=%s&app_secret=%s", a.apiURL, a.appID, a.appSecret)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("feishu API error (%d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}

func (a *Adapter) IsConnected() bool {
	return true
}
