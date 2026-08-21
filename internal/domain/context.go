package domain

import "context"

func CheckContext(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return nil
	default:
		return nil
	}
}
