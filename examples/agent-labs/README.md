# 全栈 Agent 开发实践 · 独立实验

从仓库根目录运行，使用 Go 1.23+ 标准库，无需 API Key 或业务数据库。示例人物、成绩和制度均为虚构数据。

```sh
cd examples/agent-labs
go test -count=1 -v ./...
go run ./loop normal
go run ./loop timeout
go run ./policy 2026
go run ./policy 2027
go run ./stream
```

最后一条会启动本地服务，打开 http://127.0.0.1:8787/ 测试正常、失败与取消，Ctrl+C 退出。

| 对应章节 | 实验 | 验证范围 |
|---|---|---|
| 1、4 | [工具循环](loop/README.md) | 决策由规则模拟；查看工具请求、结果与停止原因 |
| 5 | [并行取数与结果汇总](policy/README.md) | 同时读取成绩和申请规则，等待两路输入再判断 |
| 7 | [流式响应](stream/README.md) | 真实 HTTP 传输、取消与错误帧，文本为固定数据 |
| 8 | 三组测试 | 检查确定性行为，不能证明真实模型、数据权限或写入审批已通过验收 |

第 2–5 章还使用 [学业助手](../eino-oa/README.md) 的 Go 1.25.5 模块。在 `examples/eino-oa/backend` 执行 `go test ./cmd/lesson-model ./internal/report` 可验证消息契约、工具调用、Workflow 编排和报告解析。配置好模型后，`go run ./cmd/lesson-model '数学 88，数据结构 72，哪门较低？'` 会向配置的服务发送问题，可能产生费用。不要使用真实学生数据。
