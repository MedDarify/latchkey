package kit

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
)

// Fault is an error a person may read. Field names the input it belongs to.
type Fault struct {
	Code    int    `json:"-"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

func (f *Fault) Error() string { return f.Message }

func Wrong(field, message string) error {
	return &Fault{Code: http.StatusBadRequest, Message: message, Field: field}
}
func Missing(what string) error {
	return &Fault{Code: http.StatusNotFound, Message: what + " was not found."}
}
func Taken(message string) error { return &Fault{Code: http.StatusConflict, Message: message} }
func Denied(message string) error {
	return &Fault{Code: http.StatusForbidden, Message: message}
}

// Clash says whether a rule of the database stopped a change, for example two trips on the same night.
func Clash(err error) bool {
	var e *pgconn.PgError
	return errors.As(err, &e) && (e.Code == "23P01" || e.Code == "23505")
}
