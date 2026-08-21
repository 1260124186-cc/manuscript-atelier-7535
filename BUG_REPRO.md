# 修复前故障复现（Docker）

## 项目与标准命令
在 Docker 容器中的 `env` 工作目录执行：
```bash
go test ./internal/api -run TestEditionExcludesPendingRevision -count=1
go test ./internal/api -run TestEditionKeepsAllApprovedRevisions -count=1
```

## 环境构建与编译
Docker 镜像构建成功；容器内已成功执行：
```bash
go build ./...
```

## 故障触发步骤
创建含有已通过与待校阅转录稿的研究会话，然后发布校勘稿版本。执行第一条标准命令即可稳定复现故障。

## 实际错误输出
```text
--- FAIL: TestEditionExcludesPendingRevision (0.00s)
    publication_pending_test.go:45: pending transcription leaked into edition: {"edition":{"id":"edition-20260821-7","session_id":"session-20260821-1","title":"边稿 — 校勘稿","body":"# 边稿\n\nSource: 馆藏\n\n## F.1R\n已校定的正文\n\n## F.2R\n未经审校的段落\n","revision_ids":["revision-20260821-3","revision-20260821-6"],"digest":"2677d575b96ab06c1758327e2478938a0829a47b41442f035b9e3b4225e2e7ac","published_at":"2026-08-21T02:34:26.730613424Z"},"manifest":{"session_id":"session-20260821-1","entry_count":2,"digest":"2677d575b96ab06c1758327e2478938a0829a47b41442f035b9e3b4225e2e7ac","generated_at":"2026-08-21T02:34:26.730612674Z"}}
FAIL
FAIL    example.com/manuscript-atelier/internal/api    0.002s
FAIL
```

## 期望行为
发布版本只能收录已通过的转录稿；待校阅内容不能出现在版本正文、转录稿列表或清单中。已通过的多页内容仍应完整保留。
