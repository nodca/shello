package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const ollamaURL = "http://localhost:11434/api/chat"

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Stream   bool          `json:"stream"`
	Think    bool          `json:"think"`
}

type ChatResponse struct {
	Message ChatMessage `json:"message"`
	Done    bool        `json:"done"`
}

// 向Ollama发送请求，返回完整响应文本
// 同时逐 token 写入 progress
func StreamChat(model string, message []ChatMessage, think bool) (string, error) {
	reqBody := ChatRequest{
		Model:    model,
		Messages: message,
		Stream:   true,
		Think:    think,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("Json序列化失败: %w", err)
	}

	resp, err := http.Post(ollamaURL, "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("连接Ollama失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("Ollama请求出错：%d", resp.StatusCode)
	}

	var result strings.Builder
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var chunk ChatResponse
		if err := json.Unmarshal(line, &chunk); err != nil {
			continue
		}

		if chunk.Done {
			break
		}
		result.WriteString(chunk.Message.Content)
	}
	if err := scanner.Err(); err != nil {
		return result.String(), err
	}
	return result.String(), nil
}
