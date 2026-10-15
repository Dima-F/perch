package sqlite

import (
	"context"
	"database/sql"
	"perch/internal/models"
)

type ReelsRepo struct{ db *sql.DB }

func NewReels(db *sql.DB) *ReelsRepo { return &ReelsRepo{db: db} }

const reelSelect = `
	SELECT r.id, r.name, r.brand_id, r.reel_size, r.bearing_count, r.gear_rate, r.bought_at, r.notes,
	       b.name
	FROM reels r
	LEFT JOIN brands b ON b.id = r.brand_id`

func scanReel(row interface{ Scan(...any) error }) (*models.Reel, error) {
	var r models.Reel
	var brandName sql.NullString
	if err := row.Scan(&r.ID, &r.Name, &r.BrandID, &r.ReelSize, &r.BearingCount, &r.GearRate, &r.BoughtAt, &r.Notes, &brandName); err != nil {
		return nil, err
	}
	if brandName.Valid {
		r.Brand = &models.Brand{Name: brandName.String}
	}
	return &r, nil
}

func (r *ReelsRepo) List(ctx context.Context) ([]models.Reel, error) {
	rows, err := r.db.QueryContext(ctx, reelSelect+` ORDER BY b.name, r.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.Reel
	for rows.Next() {
		rl, err := scanReel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *rl)
	}
	return out, rows.Err()
}

func (r *ReelsRepo) Get(ctx context.Context, id int) (*models.Reel, error) {
	row := r.db.QueryRowContext(ctx, reelSelect+` WHERE r.id = ?`, id)
	return scanReel(row)
}

func (r *ReelsRepo) Create(ctx context.Context, rl models.Reel) (*models.Reel, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO reels (name, brand_id, reel_size, bearing_count, gear_rate, bought_at, notes) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		rl.Name, rl.BrandID, rl.ReelSize, rl.BearingCount, rl.GearRate, rl.BoughtAt, rl.Notes)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	rl.ID = int(id)
	return &rl, nil
}

func (r *ReelsRepo) Update(ctx context.Context, rl models.Reel) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE reels SET name=?, brand_id=?, reel_size=?, bearing_count=?, gear_rate=?, bought_at=?, notes=? WHERE id=?`,
		rl.Name, rl.BrandID, rl.ReelSize, rl.BearingCount, rl.GearRate, rl.BoughtAt, rl.Notes, rl.ID)
	return err
}

func (r *ReelsRepo) Delete(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM reels WHERE id = ?`, id)
	return err
}
