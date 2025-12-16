package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/benzfy/llmrouter/pkg/types"
)

func TestNewClient(t *testing.T) {
	client := NewClient("https://api.example.com/v1", "test-key", 30*time.Second)

	if client == nil {
		t.Fatal("client is nil")
	}
	if client.baseURL != "https://api.example.com/v1" {
		t.Errorf("expected baseURL 'https://api.example.com/v1', got %q", client.baseURL)
	}
	if client.apiKey != "test-key" {
		t.Errorf("expected apiKey 'test-key', got %q", client.apiKey)
	}
	if client.httpClient == nil {
		t.Error("httpClient is nil")
	}
}

func TestNewClientTrimsTrailingSlash(t *testing.T) {
	client := NewClient("https://api.example.com/v1/", "test-key", 30*time.Second)

	if client.baseURL != "https://api.example.com/v1" {
		t.Errorf("expected baseURL without trailing slash, got %q", client.baseURL)
	}
}

func TestClientSetReferer(t *testing.T) {
	client := NewClient("https://api.example.com/v1", "test-key", 30*time.Second)

	client.SetReferer("https://custom.com")

	if client.referer != "https://custom.com" {
		t.Errorf("expected referer 'https://custom.com', got %q", client.referer)
	}
}

func TestClientChat(t *testing.T) {
	// 创建测试服务器
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 验证请求
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if r.URL.Path != "/chat/completions" {
			t.Errorf("expected /chat/completions, got %s", r.URL.Path)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("expected Authorization header, got %s", r.Header.Get("Authorization"))
		}

		// 解析请求
		var req types.ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}

		if req.Model != "gpt-4o" {
			t.Errorf("expected model 'gpt-4o', got %q", req.Model)
		}
		if len(req.Messages) != 1 {
			t.Errorf("expected 1 message, got %d", len(req.Messages))
		}

		// 返回响应
		resp := types.ChatResponse{
			ID: "chatcmpl-123",
			Choices: []struct {
				Message      types.Message `json:"message"`
				FinishReason string        `json:"finish_reason"`
			}{
				{
					Message:      types.Message{Role: "assistant", Content: "Hello!"},
					FinishReason: "stop",
				},
			},
		}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key", 30*time.Second)

	req := &types.ChatRequest{
		Model:    "gpt-4o",
		Messages: []types.Message{{Role: "user", Content: "Hi"}},
	}

	resp, err := client.Chat(context.Background(), req)
	if err != nil {
		t.Fatalf("Chat failed: %v", err)
	}

	if resp.ID != "chatcmpl-123" {
		t.Errorf("expected ID 'chatcmpl-123', got %q", resp.ID)
	}
	if len(resp.Choices) != 1 {
		t.Fatalf("expected 1 choice, got %d", len(resp.Choices))
	}
	if resp.Choices[0].Message.Content != "Hello!" {
		t.Errorf("expected content 'Hello!', got %q", resp.Choices[0].Message.Content)
	}
}

func TestClientChatError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error": "bad request"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key", 30*time.Second)

	req := &types.ChatRequest{
		Model:    "gpt-4o",
		Messages: []types.Message{{Role: "user", Content: "Hi"}},
	}

	_, err := client.Chat(context.Background(), req)
	if err == nil {
		t.Fatal("expected error for bad request")
	}
}

func TestClientChatWithReferer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("HTTP-Referer") != "https://myapp.com" {
			t.Errorf("expected HTTP-Referer 'https://myapp.com', got %q", r.Header.Get("HTTP-Referer"))
		}

		resp := types.ChatResponse{ID: "test"}
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key", 30*time.Second)
	client.SetReferer("https://myapp.com")

	req := &types.ChatRequest{
		Model:    "test",
		Messages: []types.Message{{Role: "user", Content: "Hi"}},
	}

	_, err := client.Chat(context.Background(), req)
	if err != nil {
		t.Fatalf("Chat failed: %v", err)
	}
}

func TestClientChatStream(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 验证流式请求头
		if r.Header.Get("Accept") != "text/event-stream" {
			t.Errorf("expected Accept text/event-stream, got %s", r.Header.Get("Accept"))
		}

		// 验证请求体中 stream=true
		var req types.ChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		if !req.Stream {
			t.Error("expected stream=true in request")
		}

		// 发送流式响应
		w.Header().Set("Content-Type", "text/event-stream")
		flusher := w.(http.Flusher)

		chunks := []string{
			`{"choices":[{"delta":{"content":"Hello"}}]}`,
			`{"choices":[{"delta":{"content":" "}}]}`,
			`{"choices":[{"delta":{"content":"World"}}]}`,
			`{"choices":[{"delta":{},"finish_reason":"stop"}]}`,
		}

		for _, chunk := range chunks {
			w.Write([]byte("data: " + chunk + "\n\n"))
			flusher.Flush()
		}
		w.Write([]byte("data: [DONE]\n\n"))
		flusher.Flush()
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key", 30*time.Second)

	req := &types.ChatRequest{
		Model:    "gpt-4o",
		Messages: []types.Message{{Role: "user", Content: "Hi"}},
	}

	var streamedContent string
	callback := func(content string) {
		streamedContent += content
	}

	resp, err := client.ChatStream(context.Background(), req, callback)
	if err != nil {
		t.Fatalf("ChatStream failed: %v", err)
	}

	if streamedContent != "Hello World" {
		t.Errorf("expected streamed content 'Hello World', got %q", streamedContent)
	}

	if len(resp.Choices) == 0 {
		t.Fatal("expected choices in response")
	}
	if resp.Choices[0].Message.Content != "Hello World" {
		t.Errorf("expected final content 'Hello World', got %q", resp.Choices[0].Message.Content)
	}
}

func TestClientChatStreamError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error": "internal error"}`))
	}))
	defer server.Close()

	client := NewClient(server.URL, "test-key", 30*time.Second)

	req := &types.ChatRequest{
		Model:    "gpt-4o",
		Messages: []types.Message{{Role: "user", Content: "Hi"}},
	}

	_, err := client.ChatStream(context.Background(), req, nil)
	if err == nil {
		t.Fatal("expected error for internal server error")
	}
}

func TestMessageSerialization(t *testing.T) {
	msg := types.Message{
		Role:       "assistant",
		Content:    "Hello",
		ToolCallID: "call-123",
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded types.Message
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.Role != msg.Role {
		t.Errorf("role mismatch: %q != %q", decoded.Role, msg.Role)
	}
	if decoded.Content != msg.Content {
		t.Errorf("content mismatch: %q != %q", decoded.Content, msg.Content)
	}
}

func TestToolCallSerialization(t *testing.T) {
	tc := types.ToolCall{
		ID:   "call-123",
		Type: "function",
		Function: types.FuncCall{
			Name:      "search",
			Arguments: `{"query": "test"}`,
		},
	}

	data, err := json.Marshal(tc)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded types.ToolCall
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.ID != tc.ID {
		t.Errorf("ID mismatch")
	}
	if decoded.Function.Name != tc.Function.Name {
		t.Errorf("function name mismatch")
	}
}

func TestChatRequestSerialization(t *testing.T) {
	req := types.ChatRequest{
		Model: "gpt-4o",
		Messages: []types.Message{
			{Role: "user", Content: "Hello"},
		},
		Tools: []types.Tool{
			{
				Type: "function",
				Function: types.ToolFuncDef{
					Name:        "search",
					Description: "Search the web",
					Parameters:  map[string]interface{}{"type": "object"},
				},
			},
		},
		MaxTokens:   1000,
		Temperature: 0.7,
		Stream:      true,
	}

	data, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	var decoded types.ChatRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if decoded.Model != req.Model {
		t.Errorf("model mismatch")
	}
	if len(decoded.Messages) != len(req.Messages) {
		t.Errorf("messages length mismatch")
	}
	if len(decoded.Tools) != len(req.Tools) {
		t.Errorf("tools length mismatch")
	}
	if decoded.Stream != req.Stream {
		t.Errorf("stream mismatch")
	}
}

