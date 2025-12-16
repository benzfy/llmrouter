package types

import "testing"

func TestSimpleMessage(t *testing.T) {
	msg := SimpleMessage("user", "hello")
	if msg.Role != "user" {
		t.Errorf("expected role 'user', got %q", msg.Role)
	}
	if msg.Content != "hello" {
		t.Errorf("expected content 'hello', got %q", msg.Content)
	}
}

func TestUserMessage(t *testing.T) {
	msg := UserMessage("hello")
	if msg.Role != "user" {
		t.Errorf("expected role 'user', got %q", msg.Role)
	}
	if msg.Content != "hello" {
		t.Errorf("expected content 'hello', got %q", msg.Content)
	}
}

func TestSystemMessage(t *testing.T) {
	msg := SystemMessage("You are helpful")
	if msg.Role != "system" {
		t.Errorf("expected role 'system', got %q", msg.Role)
	}
	if msg.Content != "You are helpful" {
		t.Errorf("expected content 'You are helpful', got %q", msg.Content)
	}
}

func TestAssistantMessage(t *testing.T) {
	msg := AssistantMessage("I can help")
	if msg.Role != "assistant" {
		t.Errorf("expected role 'assistant', got %q", msg.Role)
	}
	if msg.Content != "I can help" {
		t.Errorf("expected content 'I can help', got %q", msg.Content)
	}
}

func TestToolMessage(t *testing.T) {
	msg := ToolMessage("call-123", `{"result": "success"}`)
	if msg.Role != "tool" {
		t.Errorf("expected role 'tool', got %q", msg.Role)
	}
	if msg.Content != `{"result": "success"}` {
		t.Errorf("expected content with result, got %q", msg.Content)
	}
	if msg.ToolCallID != "call-123" {
		t.Errorf("expected tool_call_id 'call-123', got %q", msg.ToolCallID)
	}
}

func TestNewTool(t *testing.T) {
	params := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"query": map[string]interface{}{
				"type":        "string",
				"description": "Search query",
			},
		},
		"required": []string{"query"},
	}

	tool := NewTool("search", "Search the web", params)

	if tool.Type != "function" {
		t.Errorf("expected type 'function', got %q", tool.Type)
	}
	if tool.Function.Name != "search" {
		t.Errorf("expected name 'search', got %q", tool.Function.Name)
	}
	if tool.Function.Description != "Search the web" {
		t.Errorf("expected description 'Search the web', got %q", tool.Function.Description)
	}
	if tool.Function.Parameters == nil {
		t.Error("expected parameters to be set")
	}
}

