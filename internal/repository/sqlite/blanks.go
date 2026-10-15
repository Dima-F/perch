package sqlite

import (
	"context"
	"database/sql"
	"perch/internal/models"
)

type BlanksRepo struct{ db *sql.DB }

func NewBlanks(db *sql.DB) *BlanksRepo { return &BlanksRepo{db: db} }

const blankSelect = `
	SELECT b.id, b.name, b.brand_id, b.blank_type_id, b.casting, b.length, b.line, b.bought_at, b.notes,
	       br.name, bt.name
	FROM blanks b
	JOIN brands br ON br.id = b.brand_id
	JOIN blank_types bt ON bt.id = b.blank_type_id`

func scanBlank(row interface{ Scan(...any) error }) (*models.Blank, error) {
	var b models.Blank
	var brand models.Brand
	var bt models.BlankType
	if err := row.Scan(&b.ID, &b.Name, &b.BrandID, &b.BlankTypeID, &b.Casting, &b.Length, &b.Line, &b.BoughtAt, &b.Notes, &brand.Name, &bt.Name); err != nil {
		return nil, err
	}
	b.Brand = &brand
	b.BlankType = &bt
	return &b, nil
}

func (r *BlanksRepo) List(ctx context.Context) ([]models.Blank, error) {
	rows, err := r.db.QueryContext(ctx, blankSelect+` ORDER BY br.name, b.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Blank
	for rows.Next() {
		b, err := scanBlank(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *b)
	}
	return out, rows.Err()
}

func (r *BlanksRepo) Get(ctx context.Context, id int) (*models.Blank, error) {
	row := r.db.QueryRowContext(ctx, blankSelect+` WHERE b.id = ?`, id)
	return scanBlank(row)
}

func (r *BlanksRepo) Create(ctx context.Context, b models.Blank) (*models.Blank, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO blanks (name, brand_id, blank_type_id, casting, length, line, bought_at, notes) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		b.Name, b.BrandID, b.BlankTypeID, b.Casting, b.Length, b.Line, b.BoughtAt, b.Notes)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	b.ID = int(id)
	return &b, nil
}

func (r *BlanksRepo) Update(ctx context.Context, b models.Blank) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE blanks SET name=?, brand_id=?, blank_type_id=?, casting=?, length=?, line=?, bought_at=?, notes=? WHERE id=?`,
		b.Name, b.BrandID, b.BlankTypeID, b.Casting, b.Length, b.Line, b.BoughtAt, b.Notes, b.ID)
	return err
}

func (r *BlanksRepo) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM blanks WHERE id = ?`, id)
	return err
}
