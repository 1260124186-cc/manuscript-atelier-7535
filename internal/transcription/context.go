package transcription

import (
	"context"
	"example.com/manuscript-atelier/internal/domain"
)

func contextFailure(ctx context.Context) error {
	return domain.CheckContext(ctx)
}
