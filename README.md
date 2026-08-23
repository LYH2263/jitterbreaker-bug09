# go-jitterbreaker

客户端熔断 + 抖动退避聚合库：按上游目标维护熔断状态机、滑动窗口失败率聚合、半开探测与 HTTP 出站封装。

```bash
go build ./...
go run ./cmd/jitterd -addr :8222 -web web
```
