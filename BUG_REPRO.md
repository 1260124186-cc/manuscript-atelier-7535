# Bug reproduction

## 项目与标准命令
在 `env` 目录执行：
```bash
go test ./internal/catalog -run TestConcurrentSessionCreationDoesNotRace -count=1 -race
go test ./internal/catalog -run TestConcurrentFoliosRemainAttachedToSession -count=1 -race
```

## 环境构建与编译
```bash
go build ./...
```

## 故障触发步骤
并发调用仓储层创建会话或为同一会话登记页叶。共享仓储的写入路径错误地使用读锁，多个 goroutine 同时修改 map、序列号和关联索引。

## 实际错误输出
实测 `-race` 报告 `Repository.nextID`、`CreateSession`/`CreateFolio` 中存在 data race，并可能出现 `fatal error: concurrent map writes`。

## 期望行为
并发请求应安全串行化写入，不出现 race、map panic，所有页叶仍应归属于目标会话。
