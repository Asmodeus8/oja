package audit

import (
	"context"

	"github.com/Asmodeus8/oja/server/internal/db"
)

type Actor struct {
	OrgID  string
	UserID string
}

func Record(ctx context.Context, q db.Q, a Actor, action, entity string, entityID any, summary string) error {
	var user any
	if a.UserID != "" {
		user = a.UserID
	}
	_, err := q.Exec(ctx, `insert into audit_events(org_id, user_id, action, entity, entity_id, summary) values($1,$2,$3,$4,$5,$6)`,
		a.OrgID, user, action, entity, entityID, summary)
	return err
}
