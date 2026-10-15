package sqlite

import (
	"context"
	"database/sql"
	"perch/internal/models"
)

type BlankTypesRepo struct{ db *sql.DB }

func NewBlankTypes(db *sql.DB) *BlankTypesRepo { return &BlankTypesRepo{db: db} }

func (r *BlankTypesRepo) List(ctx context.Context) ([]models.BlankType, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name FROM blank_types ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.BlankType
	for rows.Next() {
		var bt models.BlankType
		if err := rows.Scan(&bt.ID, &bt.Name); err != nil {
			return nil, err
		}
		out = append(out, bt)
	}
	return out, rows.Err()
}
