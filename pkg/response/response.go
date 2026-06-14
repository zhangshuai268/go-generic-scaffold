package response

import (
	"encoding/json"
	"net/http"
)

// Result 统一响应结构
type Result struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// 预定义错误码
const (
	CodeSuccess       = 0
	CodeParamError    = 10001
	CodeUnauthorized  = 10002
	CodeForbidden     = 10003
	CodeNotFound      = 10004
	CodeInternalError = 10005
	CodeDatabaseError = 10006
	CodeExternalError = 10007
)

// 预定义错误消息
var codeMessages = map[int]string{
	CodeSuccess:       "success",
	CodeParamError:    "invalid parameters",
	CodeUnauthorized:  "unauthorized",
	CodeForbidden:     "forbidden",
	CodeNotFound:      "not found",
	CodeInternalError: "internal server error",
	CodeDatabaseError: "database error",
	CodeExternalError: "external service error",
}

// OK 成功响应
func OK(w http.ResponseWriter, data interface{}) {
	writeJSON(w, http.StatusOK, &Result{
		Code:    CodeSuccess,
		Message: codeMessages[CodeSuccess],
		Data:    data,
	})
}

// Error 错误响应
func Error(w http.ResponseWriter, httpStatus int, code int, message string) {
	if message == "" {
		message = codeMessages[code]
	}
	writeJSON(w, httpStatus, &Result{
		Code:    code,
		Message: message,
	})
}

// ParamError 参数错误
func ParamError(w http.ResponseWriter, detail string) {
	msg := codeMessages[CodeParamError]
	if detail != "" {
		msg = detail
	}
	Error(w, http.StatusBadRequest, CodeParamError, msg)
}

// InternalError 内部错误
func InternalError(w http.ResponseWriter) {
	Error(w, http.StatusInternalServerError, CodeInternalError, "")
}

// DatabaseError 数据库错误
func DatabaseError(w http.ResponseWriter) {
	Error(w, http.StatusInternalServerError, CodeDatabaseError, "")
}

// NotFoundError 资源不存在
func NotFoundError(w http.ResponseWriter, detail string) {
	msg := codeMessages[CodeNotFound]
	if detail != "" {
		msg = detail
	}
	Error(w, http.StatusNotFound, CodeNotFound, msg)
}

// Unauthorized 未授权
func Unauthorized(w http.ResponseWriter) {
	Error(w, http.StatusUnauthorized, CodeUnauthorized, "")
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}
