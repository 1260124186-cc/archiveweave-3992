# 修复前故障复现（Docker）

## 项目与标准命令
ArchiveWeave 本地 HTTP 档案元数据服务，标准构建命令为 `go build ./...`，验证命令为 `go test ./internal/storage -run TestListHonorsCanceledContext -count=1`。

## 环境构建与编译
当前平台 Docker 镜像使用 Go 1.26.2 构建；镜像内 `go build ./...` 可完成。

## 故障触发步骤
在埋入故障的环境中，从项目根目录执行：

```bash
go test ./internal/storage -run TestListHonorsCanceledContext -count=1
```

## 实际错误输出
```text
--- FAIL: TestListHonorsCanceledContext
    context_scenarios_test.go:18: expected context cancellation
FAIL

```

## 期望行为
档案审核、检索、取消、持久化和标签标准化行为应与接口约定一致，定向回归测试应通过。
