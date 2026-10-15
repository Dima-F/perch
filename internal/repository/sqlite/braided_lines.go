package sqlite

import (
	"context"
	"database/sql"
	"perch/internal/models"
)

type BraidedLinesRepo struct{ db *sql.DB }

func NewBraidedLines(db *sql.DB) *BraidedLinesRepo { return &BraidedLinesRepo{db: db} }

const braidedLineSelect = `
	SELECT bl.id, bl.name, bl.brand_id, bl.line_width, bl.max_load, bl.color, bl.length, bl.notes,
	       b.name
	FROM braided_lines bl
	JOIN brands b ON b.id = bl.brand_id`

func scanBraidedLine(row interface{ Scan(...any) error }) (*models.BraidedLine, error) {
	var bl models.BraidedLine
	var brand models.Brand
	if err := row.Scan(&bl.ID, &bl.Name, &bl.BrandID, &bl.LineWidth, &bl.MaxLoad, &bl.Color, &bl.Length, &bl.Notes, &brand.Name); err != nil {
		return nil, err
	}
	bl.Brand = &brand
	return &bl, nil
}

func (r *BraidedLinesRepo) List(ctx context.Context) ([]models.BraidedLine, error) {
	rows, err := r.db.QueryContext(ctx, braidedLineSelect+` ORDER BY b.name, bl.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.BraidedLine
	for rows.Next() {
		bl, err := scanBraidedLine(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *bl)
	}
	return out, rows.Err()
}

func (r *BraidedLinesRepo) Get(ctx context.Context, id int) (*models.BraidedLine, error) {
	row := r.db.QueryRowContext(ctx, braidedLineSelect+` WHERE bl.id = ?`, id)
	return scanBraidedLine(row)
}

func (r *BraidedLinesRepo) Create(ctx context.Context, bl models.BraidedLine) (*models.BraidedLine, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO braided_lines (name, brand_id, line_width, max_load, color, length, notes) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		bl.Name, bl.BrandID, bl.LineWidth, bl.MaxLoad, bl.Color, bl.Length, bl.Notes)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	bl.ID = int(id)
	return &bl, nil
}

func (r *BraidedLinesRepo) Update(ctx context.Context, bl models.BraidedLine) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE braided_lines SET name=?, brand_id=?, line_width=?, max_load=?, color=?, length=?, notes=? WHERE id=?`,
		bl.Name, bl.BrandID, bl.LineWidth, bl.MaxLoad, bl.Color, bl.Length, bl.Notes, bl.ID)
	return err
}

func (r *BraidedLinesRepo) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM braided_lines WHERE id = ?`, id)
	return err
}
