# 修复前故障复现（Docker）

## 项目与标准命令
在 Docker 容器中的 `env` 工作目录执行：
```bash
go test ./internal/api -run TestCanceledCreateSessionDoesNotPersist -count=1
go test ./internal/api -run TestLiveCreateSessionStillPersists -count=1
```

## 环境构建与编译
Docker 镜像构建成功；容器内已成功执行：
```bash
go build ./...
```

## 故障触发步骤
向新建研究会话的 HTTP 入口发送已取消的请求。执行第一条标准命令即可稳定复现故障。

## 实际错误输出
```text
--- FAIL: TestCanceledCreateSessionDoesNotPersist (0.00s)
    canceled_session_test.go:20: canceled request created session: {"id":"session-20260821-1","title":"取消卷","source":"馆藏","status":"draft","created_at":"2026-08-21T02:34:36.357742554Z","updated_at":"2026-08-21T02:34:36.357742554Z"}
FAIL
FAIL    example.com/manuscript-atelier/internal/api    0.002s
FAIL
```

## 期望行为
已取消请求不应创建或持久化研究会话；未取消的正常新建请求仍应成功保存会话。
