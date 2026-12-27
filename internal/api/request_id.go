package api

import (
	"context"
	"net/http"
)

const requestIDHeader = "X-Request-Id"

func giveRequestID(next http.Handler) http.Handler { return next }

func requestID(ctx context.Context) string { return "" }
