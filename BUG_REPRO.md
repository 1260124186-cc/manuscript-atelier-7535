# 修复前故障复现（Docker）

## 项目与标准命令
在 Docker 容器中的 `env` 工作目录执行：
```bash
go test ./internal/api -run TestPublishedSessionRevisionReturnsConflict -count=1
go test ./internal/api -run TestUnknownSessionRevisionStillReturnsNotFound -count=1
```

## 环境构建与编译
Docker 镜像构建成功；容器内已成功执行：
```bash
go build ./...
```

## 故障触发步骤
发布研究会话后，继续向其中一个页叶提交转录稿。执行第一条标准命令即可稳定复现故障。

## 实际错误输出
```text
--- FAIL: TestPublishedSessionRevisionReturnsConflict (0.00s)
    published_revision_status_test.go:47: status=400 body={"error":"submit revision: session is frozen after publication"}
FAIL
FAIL    example.com/manuscript-atelier/internal/api    0.003s
FAIL
```

## 期望行为
已发布、不可继续写入的会话应明确返回冲突语义；向不存在的会话提交转录稿仍应保持未找到语义。
