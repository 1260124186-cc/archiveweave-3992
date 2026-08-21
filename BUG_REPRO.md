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
2. 通过两个审核员并发处理同一待审核档案的审核流程触发场景：go test 触发两个并发 Review 调用。
3. 执行定向测试命令：
```bash
go test ./internal/catalog -run TestConcurrentReviewsKeepBothHistory -count=1
```

## 实际错误输出
```text
--- FAIL: TestConcurrentReviewsKeepBothHistory (0.00s)
    concurrent_review_regression_test.go:63: review history length = 1, want 2: []domain.Review{domain.Review{ID:"12ab1356-1325-4c42-b178-1f1ed96a89c8", ArtifactID:"ddd8bced-68e4-4379-99ac-7f643b9cfb43", Decision:"approve", Reviewer:"reviewer-b", Note:"", CreatedAt:"2026-08-21T02:48:00.1666Z"}}
FAIL
FAIL	example.com/archiveweave/internal/catalog	0.454s
FAIL
```

## 期望行为
并发审核完成后，审核历史应同时保留两位审核员的记录。
