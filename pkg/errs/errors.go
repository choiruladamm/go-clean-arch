package errs

import "errors"

var (
	ErrNotFound       = errors.New("not found")
	ErrInternalServer = errors.New("internal server error")
	ErrUnauthorized   = errors.New("unauthorized")
	ErrBadRequest     = errors.New("bad request")
	ErrConflict       = errors.New("conflict")
	ErrForbidden      = errors.New("forbidden")
)

type ErrCode string

const (
	CodeNotFound     ErrCode = "NOT_FOUND"
	CodeInternal     ErrCode = "INTERNAL_SERVER_ERROR"
	CodeUnauthorized ErrCode = "UNAUTHORIZED"
	CodeBadRequest   ErrCode = "BAD_REQUEST"
	CodeConflict     ErrCode = "CONFLICT"
	CodeForbidden    ErrCode = "FORBIDDEN"
)

type AppError struct {
	Code    ErrCode
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewAppError(code ErrCode, message string, err error) *AppError {
	return &AppError{Code: code, Message: message, Err: err}
}

func NotFound(entity string) *AppError {
	return NewAppError(CodeNotFound, entity+" not found", ErrNotFound)
}

func Internal(err error) *AppError {
	return NewAppError(CodeInternal, "Internal server error", err)
}

func Unauthorized() *AppError {
	return NewAppError(CodeUnauthorized, "Unauthorized", ErrUnauthorized)
}