# 修复前故障复现（Docker）

## 项目与标准命令
项目：ArchiveWeave 档案编目服务。

标准构建命令：
```bash
docker build -f benzhi.Dockerfile .
```

当前验证平台：Docker Desktop Linux/arm64。

## 环境构建与编译
Bug 环境镜像构建成功，容器内执行 `go build ./...` 成功。故障发生在业务测试阶段，而不是镜像构建阶段。

## 故障触发步骤
1. 启动 Bug 环境中的档案服务/业务组件。
2. 通过查询不存在档案的 HTTP 入口触发场景：GET /artifacts/missing。
3. 执行定向测试命令：
```bash
go test ./internal/httpapi -run TestMissingArtifactPreservesNotFoundStatus -count=1
```

## 实际错误输出
```text
{"at":"2026-08-21T02:47:57.288996Z","duration_ms":0,"event":"http_request","method":"GET","path":"/artifacts/missing","status":500}
--- FAIL: TestMissingArtifactPreservesNotFoundStatus (0.00s)
    error_propagation_regression_test.go:20: missing artifact status = 500, want 404: {"error":"get artifact request failed: load artifact missing: artifact missing not found: not_found: artifact missing not found"}
FAIL
FAIL	example.com/archiveweave/internal/httpapi	0.490s
FAIL
```

## 期望行为
服务应返回 HTTP 404，表示目标档案不存在，而不是 500。
