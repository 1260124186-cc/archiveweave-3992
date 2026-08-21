# archiveweave__004 Docker 交付说明

## 项目概览
- ArchiveWeave 是一个本地运行的档案元数据整理服务，帮助采编人员录入档案、提交审核，帮助审核人员作出批准或退回决定，并为研究人员提供可筛选的 JSON 检索与导出接口。
- Go module: `example.com/archiveweave`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/archiveweave
```

## Docker 构建

```bash
./build_benzhi_docker.sh archiveweave__004-benzhi linux/amd64
docker run --rm -it archiveweave__004-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `1931`, `8080`
