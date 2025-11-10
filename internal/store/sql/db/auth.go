package db

import (
	"context"

	"github.com/google/uuid"
)

const _findAccountID = `-- name: FindAccountID :one
select id from auth.accounts 
where name = $1 and entity = $2 and realm = $3 
`

type FindAuthAccountIDParams struct {
	Realm  string `json:"realm"`
	Entity string `json:"entity"`
	Name   string `json:"name"`
}

func (q *Queries) FindAuthAccountID(ctx context.Context, arg FindAuthAccountIDParams) ([]uuid.UUID, error) {
	rows, err := q.db.Query(ctx, _findAccountID, arg.Name, arg.Entity, arg.Realm)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return ids, nil
}
