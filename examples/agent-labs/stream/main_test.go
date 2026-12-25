package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFrames(t *testing.T) {
	for _, tc := range []struct{ path, events, answer string }{
		{"/chat", "message.start tool.start tool.end " + strings.Repeat("message.delta ", 7) + "message.end", "张三（学号 1001）的成绩：数学 88 分，数据结构 72 分。"},
		{"/chat?fail=1", "message.start tool.start error", ""},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			routes(0).ServeHTTP(w, httptest.NewRequest("POST", tc.path, nil))
			if !w.Flushed || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/event-stream") || !strings.HasSuffix(w.Body.String(), "\n\n") {
				t.Fatal("不是已刷新的完整 SSE 响应")
			}
			var events []string
			var answer string
			for _, frame := range strings.Split(strings.TrimSuffix(w.Body.String(), "\n\n"), "\n\n") {
				name, body, ok := strings.Cut(frame, "\ndata: ")
				var payload struct{ Text, Message string }
				if !ok || !strings.HasPrefix(name, "event: ") || json.Unmarshal([]byte(body), &payload) != nil {
					t.Fatal(frame)
				}
				event := strings.TrimPrefix(name, "event: ")
				events = append(events, event)
				if event == "message.delta" {
					answer += payload.Text
				}
				if event == "error" && payload.Message == "" {
					t.Fatal("缺少错误信息")
				}
			}
			if strings.Join(events, " ") != tc.events || answer != tc.answer {
				t.Fatal(events, answer)
			}
		})
	}
}

func TestDisconnectStopsStream(t *testing.T) {
	result := make(chan error, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result <- stream(w, r, 5*time.Second)
	}))
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 2 * time.Second
	resp, err := client.Post(srv.URL+"/chat", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	line, err := bufio.NewReader(resp.Body).ReadString('\n')
	if err != nil || line != "event: message.start\n" {
		t.Fatal(line, err)
	}
	resp.Body.Close() // 首帧后断开真实 HTTP 连接，不等 5 秒后的第二帧。
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("服务端没有及时退出")
	}
}
