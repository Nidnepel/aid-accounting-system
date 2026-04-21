package media

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type memoryRepository struct {
	saved  []SaveShipmentPhotoInput
	photos map[int64]ShipmentPhoto
	nextID int64
}

func (r *memoryRepository) SaveShipmentPhoto(_ context.Context, input SaveShipmentPhotoInput) (ShipmentPhoto, error) {
	if r.nextID == 0 {
		r.nextID = 901
	}
	r.saved = append(r.saved, input)
	photo := ShipmentPhoto{
		ID:               r.nextID,
		ShipmentID:       input.ShipmentID,
		StoragePath:      input.StoragePath,
		OriginalFilename: input.OriginalFilename,
		ContentType:      input.ContentType,
		CreatedAt:        input.CreatedAt,
	}
	if r.photos == nil {
		r.photos = make(map[int64]ShipmentPhoto)
	}
	r.photos[photo.ID] = photo
	r.nextID++

	return photo, nil
}

func (r *memoryRepository) ListShipmentPhotos(_ context.Context, shipmentID int64) ([]ShipmentPhoto, error) {
	photos := make([]ShipmentPhoto, 0)
	for _, photo := range r.photos {
		if photo.ShipmentID == shipmentID {
			photos = append(photos, photo)
		}
	}

	return photos, nil
}

func (r *memoryRepository) FindShipmentPhotoByID(_ context.Context, photoID int64) (ShipmentPhoto, error) {
	return r.photos[photoID], nil
}

func TestServiceSaveShipmentPhotoPersistsMetadataAndFile(t *testing.T) {
	repo := &memoryRepository{}
	rootDir := t.TempDir()
	now := time.Date(2026, time.April, 19, 12, 0, 0, 0, time.UTC)
	service := NewService(repo, rootDir, func() time.Time { return now })

	photo, err := service.SaveShipmentPhoto(context.Background(), 501, "proof image.jpg", "image/jpeg", strings.NewReader("binary-photo"))
	if err != nil {
		t.Fatalf("SaveShipmentPhoto() error = %v, want nil", err)
	}

	if len(repo.saved) != 1 {
		t.Fatalf("saved repo rows = %d, want 1", len(repo.saved))
	}
	if repo.saved[0].ShipmentID != 501 {
		t.Fatalf("saved shipment_id = %d, want 501", repo.saved[0].ShipmentID)
	}
	if photo.OriginalFilename != "proof_image.jpg" {
		t.Fatalf("saved filename = %q, want %q", photo.OriginalFilename, "proof_image.jpg")
	}

	content, err := os.ReadFile(filepath.Join(rootDir, photo.StoragePath))
	if err != nil {
		t.Fatalf("ReadFile() error = %v, want nil", err)
	}
	if string(content) != "binary-photo" {
		t.Fatalf("file contents = %q, want %q", string(content), "binary-photo")
	}
}

func TestServiceOpenShipmentPhotoReadsStoredFile(t *testing.T) {
	rootDir := t.TempDir()
	repo := &memoryRepository{
		photos: map[int64]ShipmentPhoto{
			901: {
				ID:               901,
				ShipmentID:       501,
				StoragePath:      filepath.Join("501", "proof.jpg"),
				OriginalFilename: "proof.jpg",
				ContentType:      "image/jpeg",
				CreatedAt:        time.Now(),
			},
		},
	}
	if err := os.MkdirAll(filepath.Join(rootDir, "501"), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(rootDir, "501", "proof.jpg"), []byte("stored-photo"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	service := NewService(repo, rootDir, time.Now)

	photo, file, err := service.OpenShipmentPhoto(context.Background(), 901)
	if err != nil {
		t.Fatalf("OpenShipmentPhoto() error = %v, want nil", err)
	}
	defer func() {
		_ = file.Close()
	}()

	body, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("ReadAll() error = %v, want nil", err)
	}
	if photo.ID != 901 {
		t.Fatalf("photo id = %d, want 901", photo.ID)
	}
	if string(body) != "stored-photo" {
		t.Fatalf("photo body = %q, want %q", string(body), "stored-photo")
	}
}
