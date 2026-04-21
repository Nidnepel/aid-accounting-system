package media

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Repository interface {
	SaveShipmentPhoto(ctx context.Context, input SaveShipmentPhotoInput) (ShipmentPhoto, error)
	ListShipmentPhotos(ctx context.Context, shipmentID int64) ([]ShipmentPhoto, error)
	FindShipmentPhotoByID(ctx context.Context, photoID int64) (ShipmentPhoto, error)
}

type Service struct {
	repo    Repository
	rootDir string
	now     func() time.Time
}

func NewService(repo Repository, rootDir string, now func() time.Time) *Service {
	return &Service{
		repo:    repo,
		rootDir: rootDir,
		now:     now,
	}
}

func (s *Service) SaveShipmentPhoto(ctx context.Context, shipmentID int64, originalFilename, contentType string, source io.Reader) (ShipmentPhoto, error) {
	now := s.now()
	relativePath := filepath.Join(fmt.Sprintf("%d", shipmentID), storageFileName(now, originalFilename))
	absolutePath := filepath.Join(s.rootDir, relativePath)

	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o755); err != nil {
		return ShipmentPhoto{}, fmt.Errorf("create shipment photo directory: %w", err)
	}

	file, err := os.Create(absolutePath)
	if err != nil {
		return ShipmentPhoto{}, fmt.Errorf("create shipment photo file: %w", err)
	}
	defer func() {
		_ = file.Close()
	}()

	if _, err := io.Copy(file, source); err != nil {
		_ = os.Remove(absolutePath)
		return ShipmentPhoto{}, fmt.Errorf("write shipment photo file: %w", err)
	}

	photo, err := s.repo.SaveShipmentPhoto(ctx, SaveShipmentPhotoInput{
		ShipmentID:       shipmentID,
		StoragePath:      relativePath,
		OriginalFilename: safeFilename(originalFilename),
		ContentType:      contentType,
		CreatedAt:        now,
	})
	if err != nil {
		_ = os.Remove(absolutePath)
		return ShipmentPhoto{}, err
	}

	return photo, nil
}

func (s *Service) ListShipmentPhotos(ctx context.Context, shipmentID int64) ([]ShipmentPhoto, error) {
	return s.repo.ListShipmentPhotos(ctx, shipmentID)
}

func (s *Service) OpenShipmentPhoto(ctx context.Context, photoID int64) (ShipmentPhoto, io.ReadCloser, error) {
	photo, err := s.repo.FindShipmentPhotoByID(ctx, photoID)
	if err != nil {
		return ShipmentPhoto{}, nil, err
	}

	file, err := os.Open(filepath.Join(s.rootDir, photo.StoragePath))
	if err != nil {
		return ShipmentPhoto{}, nil, fmt.Errorf("open shipment photo file: %w", err)
	}

	return photo, file, nil
}

func storageFileName(now time.Time, originalFilename string) string {
	return fmt.Sprintf("%d-%s", now.UnixNano(), safeFilename(originalFilename))
}

func safeFilename(originalFilename string) string {
	base := filepath.Base(strings.TrimSpace(originalFilename))
	if base == "." || base == "" || base == string(filepath.Separator) {
		return "photo"
	}

	return strings.ReplaceAll(base, " ", "_")
}
