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
2. 通过档案退回后重新提交并再次审核的服务流程触发场景：go test 触发退回、重新提交、再次批准。
3. 执行定向测试命令：
```bash
go test ./internal/catalog -run TestResubmissionKeepsReviewHistory -count=1
```

## 实际错误输出
```text
--- FAIL: TestResubmissionKeepsReviewHistory (0.00s)
    review_history_regression_test.go:34: status/history = approved/1: []domain.Review{domain.Review{ID:"bc0e2e10-82d9-4ff3-8d42-ff73a6b4417a", ArtifactID:"618f8534-161b-444d-a299-07058b9aa905", Decision:"approve", Reviewer:"reviewer-b", Note:"", CreatedAt:"2026-08-21T02:47:58.859103Z"}}
FAIL
FAIL	example.com/archiveweave/internal/catalog	0.548s
FAIL
```

## 期望行为
最终批准的档案应保留两次审核记录，并保持 approved 状态。
