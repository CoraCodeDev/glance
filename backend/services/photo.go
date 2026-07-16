package services

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type Photo struct {
	ID         string `json:"id" db:"id"`
	Filename   string `json:"filename" db:"filename"`
	Enabled    bool   `json:"enabled" db:"enabled"`
	UploadedAt string `json:"uploaded_at" db:"uploaded_at"`
}

type PhotoService struct {
	db         *sqlx.DB
	storageDir string
}

func NewPhotoService(db *sqlx.DB, storageDir string) *PhotoService {
	if storageDir == "" {
		storageDir = "data/photos"
	}
	return &PhotoService{db: db, storageDir: storageDir}
}

func (p *PhotoService) ProcessAndSave(rawImage []byte, originalFilename string) (*Photo, error) {
	img, _, err := image.Decode(bytes.NewReader(rawImage))
	if err != nil {
		return nil, fmt.Errorf("unsupported image format: %w", err)
	}

	converted := convertToRGB(img)
	resized := centreCrop(converted, 240, 320)

	if err := os.MkdirAll(p.storageDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	id := uuid.New().String()
	safeFilename := strings.ReplaceAll(originalFilename, " ", "_")
	safeFilename = filepath.Base(safeFilename)
	filename := fmt.Sprintf("%s_%s", id, safeFilename)
	filepath := filepath.Join(p.storageDir, filename)

	outFile, err := os.Create(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	opts := &jpeg.Options{Quality: 50}
	if err := jpeg.Encode(outFile, resized, opts); err != nil {
		os.Remove(filepath)
		return nil, fmt.Errorf("failed to encode JPEG: %w", err)
	}

	outFile.Sync()

	photo := &Photo{}
	err = p.db.Get(photo,
		"INSERT INTO photos (filename) VALUES ($1) RETURNING id, filename, enabled, uploaded_at",
		filename,
	)
	if err != nil {
		os.Remove(filepath)
		return nil, fmt.Errorf("failed to insert photo record: %w", err)
	}

	return photo, nil
}

func (p *PhotoService) GetRandom(enabled bool) (*Photo, []byte, error) {
	var photo Photo
	err := p.db.Get(&photo,
		"SELECT id, filename, enabled, uploaded_at FROM photos WHERE enabled = $1 ORDER BY RANDOM() LIMIT 1",
		enabled,
	)
	if err != nil {
		return nil, nil, err
	}

	return p.readPhotoFile(&photo)
}

func (p *PhotoService) GetByID(id string) (*Photo, []byte, error) {
	var photo Photo
	err := p.db.Get(&photo, "SELECT id, filename, enabled, uploaded_at FROM photos WHERE id = $1", id)
	if err != nil {
		return nil, nil, err
	}

	return p.readPhotoFile(&photo)
}

func (p *PhotoService) readPhotoFile(photo *Photo) (*Photo, []byte, error) {
	filePath := filepath.Join(p.storageDir, photo.Filename)
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, nil, err
	}

	return photo, data, nil
}

func (p *PhotoService) List() ([]Photo, error) {
	var photos []Photo
	err := p.db.Select(&photos, "SELECT id, filename, enabled, uploaded_at FROM photos ORDER BY uploaded_at DESC")
	if err != nil {
		return nil, err
	}
	if photos == nil {
		photos = []Photo{}
	}
	return photos, nil
}

func (p *PhotoService) Delete(id string) error {
	var photo Photo
	err := p.db.Get(&photo, "SELECT id, filename FROM photos WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("photo not found: %w", err)
	}

	filepath := filepath.Join(p.storageDir, photo.Filename)
	os.Remove(filepath)

	_, err = p.db.Exec("DELETE FROM photos WHERE id = $1", id)
	return err
}

func (p *PhotoService) Toggle(id string) (*Photo, error) {
	_, err := p.db.Exec("UPDATE photos SET enabled = NOT enabled WHERE id = $1", id)
	if err != nil {
		return nil, err
	}

	var photo Photo
	err = p.db.Get(&photo,
		"SELECT id, filename, enabled, uploaded_at FROM photos WHERE id = $1", id,
	)
	if err != nil {
		return nil, err
	}

	return &photo, nil
}

func convertToRGB(src image.Image) *image.RGBA {
	bounds := src.Bounds()
	dst := image.NewRGBA(bounds)
	draw.Draw(dst, bounds, src, bounds.Min, draw.Src)
	return dst
}

func centreCrop(src *image.RGBA, targetWidth, targetHeight int) *image.RGBA {
	srcBounds := src.Bounds()
	srcWidth := srcBounds.Dx()
	srcHeight := srcBounds.Dy()

	scale := float64(targetWidth) / float64(srcWidth)
	if float64(srcHeight)*scale < float64(targetHeight) {
		scale = float64(targetHeight) / float64(srcHeight)
	}

	scaledWidth := int(float64(srcWidth) * scale)
	scaledHeight := int(float64(srcHeight) * scale)

	startX := (scaledWidth - targetWidth) / 2
	startY := (scaledHeight - targetHeight) / 2

	dst := image.NewRGBA(image.Rect(0, 0, targetWidth, targetHeight))

	for y := 0; y < targetHeight; y++ {
		for x := 0; x < targetWidth; x++ {
			srcX := int(float64(x+startX) / scale)
			srcY := int(float64(y+startY) / scale)

			if srcX >= 0 && srcX < srcWidth && srcY >= 0 && srcY < srcHeight {
				dst.Set(x, y, src.At(srcX, srcY))
			} else {
				dst.Set(x, y, color.RGBA{255, 255, 255, 255})
			}
		}
	}

	return dst
}
