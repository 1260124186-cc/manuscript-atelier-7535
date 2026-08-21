# manuscript-atelier__007 Docker 交付说明

## 项目概览
- Manuscript Atelier 是一个面向文献研究团队的本地 HTTP 服务，用于组织手稿页叶、转录稿、校阅决定和校勘稿快照。录入员可以建立研究会话并提交规范化文字，校阅员可以留下通过或退回意见，编纂员可以把已通过内容汇编为稳定版本。
- Go module: `example.com/manuscript-atelier`

## 标准命令

```bash
go build ./...
go test ./...
```

## 实际启动入口

```bash
go run ./cmd/server
```

## Docker 构建

```bash
./build_benzhi_docker.sh manuscript-atelier__007-benzhi linux/amd64
docker run --rm -it manuscript-atelier__007-benzhi bash
```

## 环境

- 基础镜像: `golang:1.26.2`
- 依赖在镜像构建阶段预下载，容器内可直接执行 Go 构建和测试命令。
- 代码目录: `/app`
- 源码中检测到的服务端口: `12`, `8088`
