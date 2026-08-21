# Bug reproduction

## 项目与标准命令
```bash
go test ./internal/transcription -run TestViewMutationCannotContaminateRepository -count=1
go test ./internal/transcription -run TestViewContainsStableWorkflowCounts -count=1
```

## 环境构建与编译
```bash
go build ./...
```

## 故障触发步骤
创建并审核一份转录稿，读取会话 view 后修改返回对象中的 `Revision.ReviewedAt` 指针，再次读取同一会话。

## 实际错误输出
实测读取结果中的内部审核时间被改为响应层写入的 `1999-01-01 00:00:00 +0000 UTC`，复现测试失败。

## 期望行为
响应对象及其嵌套字段应与仓储状态隔离，修改响应不应污染后续会话读取。
