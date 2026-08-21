package api

import (
	"context"
	"net/http"
)

func workflowContext(request *http.Request) context.Context {
	return context.WithoutCancel(request.Context())
}
