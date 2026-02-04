package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthCheck(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		expectedStatus int
		expectedBody   string
	}{
		{
			name:           "GET health check",
			method:         http.MethodGet,
			expectedStatus: http.StatusOK,
			expectedBody:   `{"status":"ok","service":"project-webhook"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/health", nil)
			rec := httptest.NewRecorder()

			HealthCheck(rec, req)

			if rec.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			if rec.Body.String() != tt.expectedBody {
				t.Errorf("expected body %s, got %s", tt.expectedBody, rec.Body.String())
			}
		})
	}
}

func TestGetFoodResponse(t *testing.T) {
	h := &WebhookHandler{}

	tests := []struct {
		name     string
		input    string
		contains string
	}{
		{
			name:     "menu keyword",
			input:    "เมนู",
			contains: "เมนูอาหารวันนี้",
		},
		{
			name:     "fried rice keyword",
			input:    "ข้าวผัด",
			contains: "ข้าวผัด",
		},
		{
			name:     "pad thai keyword",
			input:    "ผัดไทย",
			contains: "ผัดไทย",
		},
		{
			name:     "hello keyword",
			input:    "สวัสดี",
			contains: "ยินดีต้อนรับ",
		},
		{
			name:     "help keyword",
			input:    "help",
			contains: "วิธีใช้งาน",
		},
		{
			name:     "unknown text",
			input:    "random text",
			contains: "พิมพ์ 'เมนู'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := h.getFoodResponse(tt.input)
			if !findSubstring(result, tt.contains) {
				t.Errorf("expected response to contain %q, got %q", tt.contains, result)
			}
		})
	}
}

func TestContains(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		keyword  string
		expected bool
	}{
		{
			name:     "exact match",
			text:     "hello",
			keyword:  "hello",
			expected: true,
		},
		{
			name:     "keyword at start",
			text:     "hello world",
			keyword:  "hello",
			expected: true,
		},
		{
			name:     "keyword at end",
			text:     "say hello",
			keyword:  "hello",
			expected: true,
		},
		{
			name:     "keyword in middle",
			text:     "say hello world",
			keyword:  "hello",
			expected: true,
		},
		{
			name:     "no match",
			text:     "goodbye",
			keyword:  "hello",
			expected: false,
		},
		{
			name:     "empty text",
			text:     "",
			keyword:  "hello",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := contains(tt.text, tt.keyword)
			if result != tt.expected {
				t.Errorf("contains(%q, %q) = %v, expected %v", tt.text, tt.keyword, result, tt.expected)
			}
		})
	}
}
