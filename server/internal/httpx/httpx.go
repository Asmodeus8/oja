package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type Error struct {
	Status  int               `json:"-"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func (e *Error) Error() string { return e.Message }

func Bad(msg string) *Error { return &Error{Status: 400, Code: "bad_request", Message: msg} }

func Invalid(fields map[string]string) *Error {
	return &Error{Status: 422, Code: "invalid", Message: "Some fields need attention", Fields: fields}
}

func NotFound() *Error { return &Error{Status: 404, Code: "not_found", Message: "Not found"} }

func Unauthorized() *Error {
	return &Error{Status: 401, Code: "unauthorized", Message: "Sign in to continue"}
}

func Forbidden() *Error {
	return &Error{Status: 403, Code: "forbidden", Message: "You don't have access to this"}
}

func Conflict(msg string) *Error { return &Error{Status: 409, Code: "conflict", Message: msg} }

type Handler func(w http.ResponseWriter, r *http.Request) error

func H(fn Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			Fail(w, r, err)
		}
	}
}

func Fail(w http.ResponseWriter, r *http.Request, err error) {
	var e *Error
	switch {
	case errors.As(err, &e):
	case errors.Is(err, pgx.ErrNoRows):
		e = NotFound()
	default:
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
		e = &Error{Status: 500, Code: "internal", Message: "Something went wrong"}
	}
	JSON(w, e.Status, map[string]any{"error": e})
}

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if v != nil {
		_ = json.NewEncoder(w).Encode(v)
	}
}

func OK(w http.ResponseWriter, v any) error {
	JSON(w, http.StatusOK, v)
	return nil
}

func Created(w http.ResponseWriter, v any) error {
	JSON(w, http.StatusCreated, v)
	return nil
}

func NoContent(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func Decode(r *http.Request, v any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return Bad("Invalid request body: " + err.Error())
	}
	return nil
}

type Page struct {
	Limit  int
	Offset int
	Q      string
}

func ParsePage(r *http.Request) Page {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	offset, _ := strconv.Atoi(q.Get("offset"))
	if offset < 0 {
		offset = 0
	}
	return Page{Limit: limit, Offset: offset, Q: strings.TrimSpace(q.Get("q"))}
}

type List[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
}

type V map[string]string

func (v V) Require(field, value, msg string) {
	if strings.TrimSpace(value) == "" {
		v[field] = msg
	}
}

func (v V) Check(ok bool, field, msg string) {
	if !ok {
		if _, exists := v[field]; !exists {
			v[field] = msg
		}
	}
}

func (v V) Err() error {
	if len(v) == 0 {
		return nil
	}
	return Invalid(v)
}

type Date struct{ time.Time }

func (d Date) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(d.Format(time.DateOnly))
}

func (d *Date) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		d.Time = time.Time{}
		return nil
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return errors.New("dates must look like 2026-01-31")
	}
	d.Time = t
	return nil
}

func QueryDate(r *http.Request, key string, fallback time.Time) (time.Time, error) {
	s := r.URL.Query().Get(key)
	if s == "" {
		return fallback, nil
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return time.Time{}, Bad(key + " must look like 2026-01-31")
	}
	return t, nil
}
