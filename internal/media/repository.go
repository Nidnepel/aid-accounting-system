package media

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type ShipmentPhoto struct {
	ID               int64
	ShipmentID       int64
	StoragePath      string
	OriginalFilename string
	ContentType      string
	CreatedAt        time.Time
}

type SaveShipmentPhotoInput struct {
	ShipmentID       int64
	StoragePath      string
	OriginalFilename string
	ContentType      string
	CreatedAt        time.Time
}

type SQLRepository struct {
	db *sql.DB
}

func NewSQLRepository(db *sql.DB) *SQLRepository {
	return &SQLRepository{db: db}
}

func (r *SQLRepository) SaveShipmentPhoto(ctx context.Context, input SaveShipmentPhotoInput) (ShipmentPhoto, error) {
	const query = `
INSERT INTO shipment_photo (shipment_id, storage_path, original_filename, content_type, created_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING id
`

	var id int64
	if err := r.db.QueryRowContext(
		ctx,
		query,
		input.ShipmentID,
		input.StoragePath,
		input.OriginalFilename,
		input.ContentType,
		input.CreatedAt,
	).Scan(&id); err != nil {
		return ShipmentPhoto{}, fmt.Errorf("insert shipment_photo: %w", err)
	}

	return ShipmentPhoto{
		ID:               id,
		ShipmentID:       input.ShipmentID,
		StoragePath:      input.StoragePath,
		OriginalFilename: input.OriginalFilename,
		ContentType:      input.ContentType,
		CreatedAt:        input.CreatedAt,
	}, nil
}

func (r *SQLRepository) ListShipmentPhotos(ctx context.Context, shipmentID int64) ([]ShipmentPhoto, error) {
	const query = `
SELECT id, shipment_id, storage_path, original_filename, content_type, created_at
FROM shipment_photo
WHERE shipment_id = $1
ORDER BY created_at ASC, id ASC
`

	rows, err := r.db.QueryContext(ctx, query, shipmentID)
	if err != nil {
		return nil, fmt.Errorf("list shipment_photo: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	photos := make([]ShipmentPhoto, 0)
	for rows.Next() {
		var photo ShipmentPhoto
		if err := rows.Scan(
			&photo.ID,
			&photo.ShipmentID,
			&photo.StoragePath,
			&photo.OriginalFilename,
			&photo.ContentType,
			&photo.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan shipment_photo: %w", err)
		}

		photos = append(photos, photo)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate shipment_photo: %w", err)
	}

	return photos, nil
}

func (r *SQLRepository) FindShipmentPhotoByID(ctx context.Context, photoID int64) (ShipmentPhoto, error) {
	const query = `
SELECT id, shipment_id, storage_path, original_filename, content_type, created_at
FROM shipment_photo
WHERE id = $1
`

	var photo ShipmentPhoto
	if err := r.db.QueryRowContext(ctx, query, photoID).Scan(
		&photo.ID,
		&photo.ShipmentID,
		&photo.StoragePath,
		&photo.OriginalFilename,
		&photo.ContentType,
		&photo.CreatedAt,
	); err != nil {
		return ShipmentPhoto{}, fmt.Errorf("find shipment_photo: %w", err)
	}

	return photo, nil
}
