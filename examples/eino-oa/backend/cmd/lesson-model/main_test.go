package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMessageContract(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct{ Role, Content string }
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) != 2 || req.Messages[0].Role != "system" || req.Messages[1].Role != "user" || req.Messages[1].Content != "哪门较低？" {
			t.Errorf("unexpected request: %+v, %v", req, err)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"choices":[{"index":0,"message":{"role":"assistant","content":"缺少成绩"},"finish_reason":"stop"}]}`)
	}))
	defer server.Close()
	reply, err := ask(context.Background(), "test", "fixture", server.URL, "哪门较低？")
	if err != nil || reply != "缺少成绩" {
		t.Fatalf("reply=%q err=%v", reply, err)
	}
}
