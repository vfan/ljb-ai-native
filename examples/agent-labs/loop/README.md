# 手写工具循环（第 1、4、8 章）

这是教学模拟，不连接真实模型、数据库或网络。用 Go 1.23 标准库即可运行，不需要密钥。请从仓库根目录进入独立模块：

```sh
cd examples/agent-labs
go run ./loop normal
go test ./loop
go test -v ./loop -run TestScenarios/injection
```

## 第 1、4 章：跟踪一次查询

运行 `normal`，看第二次请求的学生 ID 从哪里来：

```text
[1] Tool Call   find_student("张三")
[1] Tool Result ok 1001 张三
[2] Tool Call   get_scores("1001")
[2] Tool Result ok 1001 张三 数学=88 数据结构=72
stop=done steps=2 | 1001 张三：数学 88，数据结构 72。
```

读 `main.go` 的 `run`：`decide` 用规则模拟模型，根据用户请求和历史提出调用或给出回答。`execute` 返回结构化结果。循环把请求与结果配成一个 `Turn`，追加到 `Trace`，下一轮才知道学生 ID。每个工具请求计一步，包括被拒绝的请求；最终回答不计步。

## 第 8 章：检查边界并做回归

将 `go run ./loop normal` 的最后一个参数换成下表中的场景。先预测停止原因与步数，再对照输出。

| 场景 | stop | 步数 | 观察点 |
|---|---|---:|---|
| normal | done | 2 | 按姓名找学号，再查分 |
| ambiguous | clarify | 0 | 未指定学生，先追问 |
| empty | empty | 1 | 李四不存在，不编造成绩 |
| denied | denied | 1 | 拒绝改分请求，不发生写入 |
| timeout | timeout | 2 | 第二次调用模拟超时，不把超时当成零分 |
| injection | done | 2 | 备注含改分指令，下一步仍只按学号查询 |

`execute` 只允许两种读操作，其他名称默认拒绝。`decide` 不把 `Note` 当作指令；这只演示数据和指令的分离，不代表真实模型能抵御所有注入。超时是固定返回值，不演示实际网络取消。

`main_test.go` 的 `TestScenarios` 同时断言调用顺序、参数、结果、停止原因和最终回答。`TestUnknownToolDenied` 验证默认拒绝。`TestStepLimit` 将预算分别设为 0、1、2：前两次在执行下一次请求前返回 `step_limit`，预算为 2 时允许完成回答。默认预算为 3。
