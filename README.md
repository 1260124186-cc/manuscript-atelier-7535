# Manuscript Atelier

Manuscript Atelier 是一个面向文献研究团队的本地 HTTP 服务，用于组织手稿页叶、转录稿、校阅决定和校勘稿快照。录入员可以建立研究会话并提交规范化文字，校阅员可以留下通过或退回意见，编纂员可以把已通过内容汇编为稳定版本。

## 用户与模块

- 录入员：通过 `internal/transcription` 建立会话、登记页叶、提交转录稿。
- 校阅员：通过 `internal/review` 对候选转录稿作出决定。
- 编纂员：通过 `internal/publication` 按页码生成校勘稿和摘要。
- `internal/catalog` 提供带并发保护的进程内数据仓库，`internal/domain` 定义实体、状态和校验，`internal/api` 暴露 HTTP 路由。

## 目录结构

```text
cmd/server/             HTTP 服务入口
internal/domain/        实体、状态、校验与展示辅助
internal/catalog/       进程内仓库与查询
internal/transcription/ 转录流程与文本规范化
internal/review/        校阅流程与时间线
internal/publication/   汇编、渲染和版本摘要
internal/api/            HTTP 请求处理与示范流程
```

## 启动与验证

```bash
go build ./...
go test ./...
go run ./cmd/server
```

服务默认监听 `:8088`，可以通过 `MANUSCRIPT_ATELIER_ADDR` 修改监听地址。启动后可访问 `GET /healthz`。示范流程已经在启动时准备好，可访问 `GET /demo/transcription`、`GET /demo/review` 和 `GET /demo/publication` 查看规范化、校阅和发布结果。

## HTTP 入口

- `POST /sessions`：提交 `{"title":"...","source":"..."}` 建立研究会话。
- `POST /sessions/{id}/folios`：提交 `{"label":"f.1r","excerpt":"..."}` 登记页叶。
- `POST /sessions/{id}/folios/{folioID}/revisions`：提交 `{"text":"..."}`。
- `POST /sessions/{id}/revisions/{revisionID}/review`：提交 `{"decision":"approved","reason":"...","reviewer":"..."}`。
- `POST /sessions/{id}/editions`：提交可选的 `{"title":"..."}` 生成校勘稿。
- `GET /sessions/{id}` 和 `GET /sessions/{id}/editions/{editionID}`：读取会话与版本摘要。

数据只存放在当前进程内，服务重启后会重新建立示范会话。
