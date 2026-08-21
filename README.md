# ArchiveWeave

ArchiveWeave 是一个本地运行的档案元数据整理服务，帮助采编人员录入档案、提交审核，帮助审核人员作出批准或退回决定，并为研究人员提供可筛选的 JSON 检索与导出接口。

## 目录结构
- `cmd/archiveweave`：HTTP 服务启动入口。
- `internal/domain`：档案、标签、审核和状态规则。
- `internal/storage`：线程安全的 JSON 文件仓储。
- `internal/catalog`：录入、状态流转、检索和导出业务服务。
- `internal/httpapi`：健康检查和 REST API 适配层。
- `internal/config`：命令行参数与默认配置。
- `internal/observability`：结构化日志和运行指标。

## 启动与验证
```bash
go build ./...
go test ./...
go run ./cmd/archiveweave --addr 127.0.0.1:8080 --data ./archiveweave.json
```

启动后可访问 `GET /healthz`。主要 API 为 `POST /artifacts`、`GET /artifacts`、`POST /artifacts/{id}/submit`、`POST /artifacts/{id}/review`、`GET /artifacts/{id}/export` 和 `GET /collections/export`。默认数据文件为 `./archiveweave.json`，端口为 `:8080`，也可以通过 `ARCHIVEWEAVE_ADDR` 和 `ARCHIVEWEAVE_DATA` 环境变量覆盖。
