package domain

import "context"

// CheckContext 在请求已被取消时返回对应错误，使已结束的请求不再推进转录、校阅和汇编流程。
func CheckContext(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}
