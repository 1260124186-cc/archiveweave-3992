package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"example.com/archiveweave/internal/domain"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, err error) {
	// 客户端已取消请求时返回 499（客户端关闭连接的业界惯例），让调用方明确区分被放弃的请求，不误当有效数据或服务端故障。
	if errors.Is(err, context.Canceled) {
		writeJSON(w, 499, map[string]any{"error": "request canceled"})
		return
	}
	status := http.StatusInternalServerError
	var app domain.AppError
	if errors.As(err, &app) {
		switch app.Code {
		case domain.ErrInvalidInput:
			status = http.StatusBadRequest
		case domain.ErrNotFound:
			status = http.StatusNotFound
		case domain.ErrConflict, domain.ErrState:
			status = http.StatusConflict
		}
	}
	writeJSON(w, status, map[string]any{"error": err.Error()})
}
func decodeJSON(r *http.Request, target any) error {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(target)
}
