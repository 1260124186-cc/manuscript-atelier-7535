# 修复前故障复现（Docker）

## 项目与标准命令
在 Docker 容器中的 `env` 工作目录执行：
```bash
go test ./internal/api -run TestDuplicateFolioErrorDoesNotPersistSecondFolio -count=1
go test ./internal/api -run TestDifferentFolioLabelsRemainCreatable -count=1
```

## 环境构建与编译
Docker 镜像构建成功；容器内已成功执行：
```bash
go build ./...
```

## 故障触发步骤
在同一个研究会话内先登记一个页叶，再以相同标签重复登记。执行第一条标准命令即可稳定复现故障。

## 实际错误输出
```text
--- FAIL: TestDuplicateFolioErrorDoesNotPersistSecondFolio (0.00s)
    duplicate_folio_test.go:48: duplicate error left 2 folios
FAIL
FAIL    example.com/manuscript-atelier/internal/api    0.004s
FAIL
```

## 期望行为
重复登记应返回冲突且不留下任何第二个页叶；不同的页叶标签仍可正常登记并被会话保留。
