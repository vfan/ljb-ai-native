package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

// A scripted model response goes through the real Eino executor and Go tool.
func TestToolRoundTrip(t *testing.T) {
	var calls, requests, events atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct {
				Role, Content string
				ID            string `json:"tool_call_id"`
			}
			Tools []json.RawMessage
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) == 0 || len(req.Tools) != 1 {
			t.Error("missing messages or tool schema")
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch requests.Add(1) {
		case 1:
			fmt.Fprint(w, `{"choices":[{"index":0,"message":{"role":"assistant","tool_calls":[{"id":"c1","type":"function","function":{"name":"query_grades","arguments":"{\"student_id\":1001}"}}]},"finish_reason":"tool_calls"}]}`)
		case 2:
			last := req.Messages[len(req.Messages)-1]
			if last.Role != "tool" || last.ID != "c1" || last.Content != "72" {
				t.Errorf("bad feedback: %+v", last)
			}
			fmt.Fprint(w, `{"choices":[{"index":0,"message":{"role":"assistant","content":"数据结构 72 分"},"finish_reason":"stop"}]}`)
		default:
			t.Error("unexpected extra model call")
			w.WriteHeader(400)
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	model, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{BaseURL: server.URL, APIKey: "fixture", Model: "fixture"})
	if err != nil {
		t.Fatal(err)
	}
	type input struct {
		StudentID int `json:"student_id"`
	}
	grades := utils.NewTool(&schema.ToolInfo{Name: "query_grades", Desc: "查询数据结构成绩", ParamsOneOf: schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{"student_id": {Type: "integer", Required: true}})}, func(_ context.Context, in *input) (string, error) {
		calls.Add(1)
		if in.StudentID != 1001 {
			return "", fmt.Errorf("unexpected ID %d", in.StudentID)
		}
		return "72", nil
	})
	a, err := react.NewAgent(ctx, &react.AgentConfig{ToolCallingModel: model, ToolsConfig: compose.ToolsNodeConfig{Tools: []tool.BaseTool{grades}}, MaxStep: 10})
	if err != nil {
		t.Fatal(err)
	}
	observer := callbacks.NewHandlerBuilder().OnStartFn(func(ctx context.Context, info *callbacks.RunInfo, _ callbacks.CallbackInput) context.Context {
		events.Add(1)
		t.Logf("start: %s %s", info.Component, info.Name)
		return ctx
	}).Build()
	reply, err := a.Generate(ctx, []*schema.Message{schema.UserMessage("查学生 1001 的数据结构成绩")}, agent.WithComposeOptions(compose.WithCallbacks(observer)))
	if err != nil {
		t.Fatal(err)
	}
	if reply.Content != "数据结构 72 分" || requests.Load() != 2 || calls.Load() != 1 || events.Load() == 0 {
		t.Fatalf("reply=%s requests=%d tools=%d events=%d", reply.Content, requests.Load(), calls.Load(), events.Load())
	}
}
