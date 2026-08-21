# Bug reproduction

## 项目与标准命令
```bash
go test ./internal/api -run 'TestOversizedJSONReturnsRequestEntityTooLarge|TestSmallJSONStillCreatesSession' -count=1
```

## 环境构建与编译
```bash
go build ./...
```

## 故障触发步骤
向 `POST /sessions` 发送超过 1 MiB 的 JSON body。请求层已识别为 `request body is too large`，响应层错误映射为服务器错误。

## 实际错误输出
`TestOversizedJSONReturnsRequestEntityTooLarge` 失败，实际 HTTP 状态为 `500`，响应体为 `{"error":"request body is too large"}`。

## 期望行为
超大请求应返回 `413 Request Entity Too Large`；小请求仍应正常创建会话。
