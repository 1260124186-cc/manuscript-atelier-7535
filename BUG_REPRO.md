# 修复前故障复现（Docker）

## 项目与标准命令
在 Docker 容器中的 `env` 工作目录执行：
```bash
go test ./internal/api -run TestReturnedRevisionCannotBePublished -count=1
go test ./internal/api -run TestApprovedRevisionRemainsPublishable -count=1
```

## 环境构建与编译
Docker 镜像构建成功；容器内已成功执行：
```bash
go build ./...
```

## 故障触发步骤
提交一段转录稿并作出退回校阅决定，再发布该研究会话。执行第一条标准命令即可稳定复现故障。

## 实际错误输出
```text
--- FAIL: TestReturnedRevisionCannotBePublished (0.00s)
    returned_revision_publication_test.go:40: returned text was publishable: status=201 body={"edition":{"id":"edition-20260821-5","session_id":"session-20260821-1","title":"退回卷 — 校勘稿","body":"# 退回卷\n\nSource: 馆藏\n\n## F.1R\n需要退回的文字\n","revision_ids":["revision-20260821-3"],"digest":"6e9aa5da0f605c3b2fbc55e299bd6da668c639dab1352659c1a88fb3e1b37dc9","published_at":"2026-08-21T02:34:34.039132844Z"},"manifest":{"session_id":"session-20260821-1","entry_count":1,"digest":"6e9aa5da0f605c3b2fbc55e299bd6da668c639dab1352659c1a88fb3e1b37dc9","generated_at":"2026-08-21T02:34:34.039131761Z"}}
FAIL
FAIL    example.com/manuscript-atelier/internal/api    0.002s
FAIL
```

## 期望行为
被退回的转录稿不能进入出版版本；已通过的转录稿仍应能被正常收录。
