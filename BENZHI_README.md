# 客户端熔断抖动聚合

进程内客户端熔断器注册表：按上游目标维护 Closed/Open/HalfOpen 状态机，滑动窗口聚合失败率，抖动退避调度半开探测。

## 环境

- 镜像：`benzhi.Dockerfile` 基于 `golang:1.22`（官方多架构）
- `go.mod` 语言版本：go 1.22

## 标准命令

```bash
go build ./...
go test ./... -count=1
go vet ./...
```
