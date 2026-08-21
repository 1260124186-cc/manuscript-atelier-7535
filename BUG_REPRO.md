# Bug reproduction

## 项目与标准命令
```bash
go test ./internal/transcription -run 'TestCanceledSubmitStopsBeforeRepositoryMutation|TestLiveSubmitStillNormalizesText' -count=1
```

## 环境构建与编译
```bash
go build ./...
```

## 故障触发步骤
向提交转录稿的 HTTP workflow 传入已取消的 context。跨层 context 检查错误地把取消信号当作可继续处理，导致仓储 mutation 仍可能发生。

## 实际错误输出
取消请求测试失败，表现为取消后仍创建了 revision；正常请求的文本规范化回归测试通过。

## 期望行为
取消信号应在进入仓储写入前传播并终止操作，正常请求仍完成文本规范化和提交。
