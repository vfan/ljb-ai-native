# 第 7 章 · 看见一次流式回答

从仓库根目录执行（Go 1.23+，仅标准库）：

```sh
cd examples/agent-labs
go test -v ./stream
go run ./stream
```

打开 <http://127.0.0.1:8787/>，点击「开始查询」。工具和模型都用固定数据模拟，无需密钥。先观察工具事件，再看回答区如何只拼接 `message.delta` 的 `text`。重新查询时可点「停止」，或勾选「模拟工具失败」后再查询。

## 用另一个终端验证

```sh
# 正常：-N 关闭 curl 输出缓冲，约每 450 ms 出现一帧。
curl -N -X POST http://127.0.0.1:8787/chat
# 失败：第三帧是 error，没有 message.end。
curl -N -X POST 'http://127.0.0.1:8787/chat?fail=1'
# 取消：主动断开，curl 退出码 28 是本次实验的预期结果。
curl -N --max-time 2 -X POST http://127.0.0.1:8787/chat
```

最后一次请求中，服务端应打印 `流已中止：context canceled`。浏览器用 `AbortController.abort()` 断开请求，Go 在等待期间监听 `r.Context().Done()`，立即退出，不向已断开的连接补发终止帧。换成真实工具时，也要把这个 context 传给下游调用。

## 读懂响应

`POST /chat` 无需请求体。响应类型是 `text/event-stream`，每帧由事件名、单行 JSON 和一个空行组成，写完随即 `Flush()`。例如：

```text
event: message.delta
data: {"text":"张三"}

```

| 事件 | data 示例 | 作用 |
| --- | --- | --- |
| `message.start` | `{"role":"assistant"}` | 开始回答 |
| `tool.start` | `{"name":"get_scores","student_id":1001}` | 查询成绩 |
| `tool.end` | `{"name":"get_scores","scores":{"数学":88,"数据结构":72}}` | 返回工具结果 |
| `message.delta` | `{"text":"张三"}` | 追加一段文本，不替换已有文本 |
| `message.end` | `{"finish_reason":"stop"}` | 正常结束 |
| `error` | `{"message":"成绩查询失败（模拟）"}` | 本例在 `tool.start` 后失败，直接终止 |

首帧发出后 HTTP 状态码已是 200，所以工具失败要看流内 `error`。正常回答应为「张三（学号 1001）的成绩：数学 88 分，数据结构 72 分。」

这里用 `fetch` 而非只发 GET 的原生 `EventSource`。网络分块不等于事件边界：`TextDecoderStream` 处理跨块 UTF-8，随后把文本缓存到双换行才拆帧。示例只解析本服务固定的两行 LF 格式，不是通用 SSE 解析器。
