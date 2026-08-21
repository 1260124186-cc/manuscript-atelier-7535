# Bug reproduction

## 项目与标准命令
```bash
go test ./internal/review -run 'TestApprovalFailureDoesNotLeaveOrphanReview|TestApprovalWithChecksumStillWorks' -count=1
```

## 环境构建与编译
```bash
go build ./...
```

## 故障触发步骤
创建 checksum 缺失的转录稿并提交 approved review。revision 更新会失败，但 review 已经先写入仓储。

## 实际错误输出
`TestApprovalFailureDoesNotLeaveOrphanReview` 失败：审批错误返回后会话仍包含孤立 review；状态保持 pending。

## 期望行为
revision 更新失败时应保持操作原子性，不留下孤立 review；带有效 checksum 的审批仍应成功。
