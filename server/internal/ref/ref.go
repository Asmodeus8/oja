package ref

import (
	"context"
	"strings"

	"github.com/Asmodeus8/oja/server/internal/db"
	"github.com/Asmodeus8/oja/server/internal/httpx"
)

var tables = map[string][2]string{
	"company":  {"companies", "id"},
	"contact":  {"contacts", "id"},
	"deal":     {"deals", "id"},
	"stage":    {"pipeline_stages", "id"},
	"user":     {"memberships", "user_id"},
	"project":  {"projects", "id"},
	"task":     {"tasks", "id"},
	"employee": {"employees", "id"},
}

func Check(ctx context.Context, q db.Q, orgID string, v httpx.V, field, kind string, id *string) error {
	if id == nil || *id == "" {
		return nil
	}
	t, ok := tables[kind]
	if !ok {
		panic("ref: unknown kind " + kind)
	}
	var exists bool
	err := q.QueryRow(ctx, `select exists(select 1 from `+t[0]+` where org_id = $1 and `+t[1]+`::text = $2)`, orgID, *id).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		v[field] = "Pick a valid " + kind
	}
	return nil
}

func Null(s *string) any {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}

func Trim(p **string) string {
	if *p == nil {
		return ""
	}
	s := strings.TrimSpace(**p)
	*p = &s
	return s
}
