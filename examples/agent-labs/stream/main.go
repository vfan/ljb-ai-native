// 第 7 章：用固定数据观察 POST 响应中的 SSE 事件和请求取消。
package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

//go:embed index.html
var page []byte

func main() {
	const addr = "127.0.0.1:8787"
	log.Printf("打开 http://%s/", addr)
	log.Fatal(http.ListenAndServe(addr, routes(450*time.Millisecond)))
}

func routes(delay time.Duration) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	mux.HandleFunc("/chat", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "请使用 POST", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		if err := stream(w, r, delay); err != nil {
			log.Printf("流已中止：%v", err)
		}
	})
	return mux
}

type data map[string]any

func stream(w http.ResponseWriter, r *http.Request, delay time.Duration) error {
	ctx := r.Context()
	controller := http.NewResponseController(w)
	send := func(event string, payload data) error {
		// 首帧立即发出；后续用可取消的等待模拟工具和模型耗时。
		if event != "message.start" {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
			}
		}
		body, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		if _, err = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, body); err != nil {
			return err
		}
		return controller.Flush()
	}

	if err := send("message.start", data{"role": "assistant"}); err != nil {
		return err
	}
	if err := send("tool.start", data{"name": "get_scores", "student_id": 1001}); err != nil {
		return err
	}
	if r.URL.Query().Get("fail") == "1" {
		return send("error", data{"message": "成绩查询失败（模拟）"})
	}
	scores := map[string]int{"数学": 88, "数据结构": 72}
	if err := send("tool.end", data{"name": "get_scores", "scores": scores}); err != nil {
		return err
	}
	for _, text := range []string{"张三", "（学号 1001）", "的成绩：", "数学 ", "88 分，", "数据结构 ", "72 分。"} {
		if err := send("message.delta", data{"text": text}); err != nil {
			return err
		}
	}
	return send("message.end", data{"finish_reason": "stop"})
}
