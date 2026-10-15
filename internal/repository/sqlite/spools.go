package sqlite

import (
	"context"
	"database/sql"
	"perch/internal/models"
)

type SpoolsRepo struct{ db *sql.DB }

func NewSpools(db *sql.DB) *SpoolsRepo { return &SpoolsRepo{db: db} }

const spoolSelect = `
	SELECT s.id, s.reel_id, s.spool_number, s.size, s.notes,
	       r.name, b_reel.name,
	       bl.id, bl.name, bl.line_width
	FROM spools s
	JOIN reels r ON r.id = s.reel_id
	LEFT JOIN brands b_reel ON b_reel.id = r.brand_id
	LEFT JOIN spool_braid sb ON sb.spool_id = s.id
	LEFT JOIN braided_lines bl ON bl.id = sb.braid_id`

func scanSpool(row interface{ Scan(...any) error }) (*models.Spool, error) {
	var s models.Spool
	var reel models.Reel
	var reelBrandName sql.NullString
	var braidID sql.NullInt64
	var braidName, braidWidth sql.NullString
	if err := row.Scan(&s.ID, &s.ReelID, &s.SpoolNumber, &s.Size, &s.Notes,
		&reel.Name, &reelBrandName,
		&braidID, &braidName, &braidWidth); err != nil {
		return nil, err
	}
	if reelBrandName.Valid {
		reel.Brand = &models.Brand{Name: reelBrandName.String}
	}
	s.Reel = &reel
	if braidID.Valid {
		s.Braid = &models.BraidedLine{
			ID:        int(braidID.Int64),
			Name:      braidName.String,
			LineWidth: braidWidth.String,
		}
	}
	return &s, nil
}

func (r *SpoolsRepo) List(ctx context.Context) ([]models.Spool, error) {
	rows, err := r.db.QueryContext(ctx, spoolSelect+` ORDER BY b_reel.name, r.name, s.spool_number`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Spool
	for rows.Next() {
		s, err := scanSpool(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *s)
	}
	return out, rows.Err()
}

func (r *SpoolsRepo) Get(ctx context.Context, id int) (*models.Spool, error) {
	row := r.db.QueryRowContext(ctx, spoolSelect+` WHERE s.id = ?`, id)
	return scanSpool(row)
}

func (r *SpoolsRepo) Create(ctx context.Context, s models.Spool, braidID int) (*models.Spool, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO spools (reel_id, spool_number, size, notes) VALUES (?, ?, ?, ?)`,
		s.ReelID, s.SpoolNumber, s.Size, s.Notes)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	s.ID = int(id)
	if err := r.setBraid(ctx, s.ID, braidID); err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SpoolsRepo) Update(ctx context.Context, s models.Spool, braidID int) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE spools SET reel_id=?, spool_number=?, size=?, notes=? WHERE id=?`,
		s.ReelID, s.SpoolNumber, s.Size, s.Notes, s.ID)
	if err != nil {
		return err
	}
	return r.setBraid(ctx, s.ID, braidID)
}

func (r *SpoolsRepo) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM spools WHERE id = ?`, id)
	return err
}

func (r *SpoolsRepo) setBraid(ctx context.Context, spoolID, braidID int) error {
	if _, err := r.db.ExecContext(ctx, `DELETE FROM spool_braid WHERE spool_id = ?`, spoolID); err != nil {
		return err
	}
	if braidID > 0 {
		_, err := r.db.ExecContext(ctx, `INSERT INTO spool_braid (spool_id, braid_id) VALUES (?, ?)`, spoolID, braidID)
		return err
	}
	return nil
}
