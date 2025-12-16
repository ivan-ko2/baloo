package runner

import (
	"database/sql"
	"fmt"

	"baloo/internal/queryloader"
)

func Run(db *sql.DB, q queryloader.QueryDefinition) (*sql.Rows, error) {
	if len(q.Queries) == 0 {
		return nil, fmt.Errorf("query %s has no SQL", q.Name)
	}
	return db.Query(q.Queries[0])
}