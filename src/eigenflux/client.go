package eigenflux

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Client EigenFlux客户端
type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

// NewClient 创建EigenFlux客户端实例
func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Message EigenFlux消息结构
type Message struct {
	ID        string                 `json:"id"`
	Type      string                 `json:"type"`
	Sender    string                 `json:"sender"`
	Recipient string                 `json:"recipient"`
	Content   map[string]interface{} `json:"content"`
	Timestamp time.Time              `json:"timestamp"`
}

// Response EigenFlux API响应
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// SendMessage 发送消息到EigenFlux
func (c *Client) SendMessage(message Message) (*Response, error) {
	// 设置消息ID和时间戳
	if message.ID == "" {
		message.ID = fmt.Sprintf("msg-%d", time.Now().UnixNano())
	}
	if message.Timestamp.IsZero() {
		message.Timestamp = time.Now()
	}

	// 序列化消息
	payload, err := json.Marshal(message)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal message: %w", err)
	}

	// 创建请求
	req, err := http.NewRequest("POST", c.BaseURL+"/api/messages", bytes.NewBuffer(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", c.APIKey)

	// 发送请求
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 解析响应
	var response Response
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &response, nil
}

// GetMessages 获取消息
func (c *Client) GetMessages(recipient string) ([]Message, error) {
	// 创建请求
	req, err := http.NewRequest("GET", c.BaseURL+"/api/messages", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// 设置查询参数
	q := req.URL.Query()
	q.Add("recipient", recipient)
	req.URL.RawQuery = q.Encode()

	// 设置请求头
	req.Header.Set("X-API-Key", c.APIKey)

	// 发送请求
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 解析响应
	var response struct {
		Success bool      `json:"success"`
		Message string    `json:"message"`
		Data    []Message `json:"data,omitempty"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return response.Data, nil
}

// BroadcastMessage 广播消息到所有代理
func (c *Client) BroadcastMessage(message Message) (*Response, error) {
	// 设置消息类型为广播
	message.Type = "broadcast"
	message.Recipient = "all"

	// 发送消息
	return c.SendMessage(message)
}
