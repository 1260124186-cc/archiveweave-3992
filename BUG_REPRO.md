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
2. 通过已取消档案查询的 HTTP 入口触发场景：GET /artifacts/<已存在档案 ID>（请求上下文已取消）。
3. 执行定向测试命令：
```bash
go test ./internal/httpapi -run TestCanceledArtifactRequestStopsBeforeResponse -count=1
```

## 实际错误输出
```text
{"at":"2026-08-21T02:47:58.149947Z","duration_ms":0,"event":"http_request","method":"GET","path":"/artifacts/e6e569cd-acaa-498d-b138-e364505f08e6","status":200}
--- FAIL: TestCanceledArtifactRequestStopsBeforeResponse (0.00s)
    context_regression_test.go:27: canceled request returned success: {"id":"e6e569cd-acaa-498d-b138-e364505f08e6","title":"Letter","summary":"A sufficiently detailed archival letter","source":"Box","year":1931,"tags":[{"name":"history"}],"status":"draft","created_at":"2026-08-21T02:47:58.149614Z","updated_at":"2026-08-21T02:47:58.149614Z"}
FAIL
FAIL	example.com/archiveweave/internal/httpapi	0.630s
FAIL
```

## 期望行为
请求取消后不应返回成功档案数据。
