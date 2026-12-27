package api

import (
	"net/http"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

func writeError(w http.ResponseWriter, code domain.ErrorCode, message string) {}
