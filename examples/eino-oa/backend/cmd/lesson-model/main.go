// lesson-model sends one question without connecting to the school database.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/schema"
	"github.com/wuhaitao/eino-oa/backend/config"
)

func ask(ctx context.Context, key, model, baseURL, question string) (string, error) {
	cm, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{Model: model, APIKey: key, BaseURL: baseURL})
	if err != nil {
		return "", err
	}
	response, err := cm.Generate(ctx, []*schema.Message{
		schema.SystemMessage("只依据提供的成绩回答；没有数据时明确说明缺少成绩。"),
		schema.UserMessage(question),
	})
	if err != nil {
		return "", err
	}
	return response.Content, nil
}

func main() {
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "用法：go run ./cmd/lesson-model '问题'（将请求配置的模型）")
		os.Exit(2)
	}
	cfg := config.Load()
	if cfg.DeepSeekKey == "" {
		fmt.Fprintln(os.Stderr, "请在 backend/.env 配置 DEEPSEEK_API_KEY")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	reply, err := ask(ctx, cfg.DeepSeekKey, cfg.DeepSeekModel, cfg.DeepSeekBase, flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "调用失败，请检查请求超时、网络、模型名和凭证。未收到可用回答。")
		os.Exit(1)
	}
	fmt.Println(reply)
}
