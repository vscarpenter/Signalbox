package api

import "net/http"

func limitBody(limit int64, next http.Handler) http.Handler { return next }

func answerBodyOverLimit(w http.ResponseWriter, err error) bool { return false }
