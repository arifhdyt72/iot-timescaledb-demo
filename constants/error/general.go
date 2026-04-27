package error

import "errors"

var (
	ErrInternalServerError   = errors.New("internal server error")
	ErrSQLError              = errors.New("database server failed to execute query")
	ErrTooManyRequest        = errors.New("too many request")
	ErrUnauthorized          = errors.New("unauthorized")
	ErrUnauthorizedSignature = errors.New("unauthorized signature")
	ErrInvalidToken          = errors.New("invalid token")
	ErrForbiden              = errors.New("forbiden")
	ErrBadRequest            = errors.New("bad request")
)

var GeneralErrors = []error{
	ErrInternalServerError,
	ErrSQLError,
	ErrTooManyRequest,
	ErrUnauthorized,
	ErrInvalidToken,
	ErrForbiden,
	ErrBadRequest,
}
