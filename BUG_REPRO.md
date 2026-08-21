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
2. 通过两个独立实例先加载同一 JSON 数据文件，再分别写入不同档案的持久化流程触发场景：go test 触发两个 JSONStore 实例写入。
3. 执行定向测试命令：
```bash
go test ./internal/storage -run TestIndependentStoresDoNotLoseEachOthersWrites -count=1
```

## 实际错误输出
```text
--- FAIL: TestIndependentStoresDoNotLoseEachOthersWrites (0.00s)
    multi_store_regression_test.go:31: persisted artifact count = 1, want 2: []domain.Artifact{domain.Artifact{ID:"b", Title:"Letter B", Summary:"A sufficiently detailed archival letter", Source:"Box B", Year:1932, Tags:[]domain.Tag{domain.Tag{Name:"history", Alias:""}}, Status:"draft", CreatedAt:time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC), UpdatedAt:time.Date(1, time.January, 1, 0, 0, 0, 0, time.UTC), Reviews:[]domain.Review(nil)}}
FAIL
FAIL	example.com/archiveweave/internal/storage	0.522s
FAIL
```

## 期望行为
两个实例写入的档案都应在重启后保留下来。
