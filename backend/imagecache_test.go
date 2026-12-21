package backend

import (
	"image"
	"testing"
	"time"
)

func makeTestRGBA(w, h int) *image.RGBA {
	return image.NewRGBA(image.Rect(0, 0, w, h))
}

func TestImageCacheMaxBytesEviction(t *testing.T) {
	// Each 100x100 RGBA image is 40,000 bytes
	c := ImageCache{
		MinSize:    1,
		MaxSize:    50,
		MaxBytes:   90_000, // fits at most 2 images (80,000 <= 90,000)
		DefaultTTL: time.Minute,
	}

	c.Set("a", makeTestRGBA(100, 100))
	c.Set("b", makeTestRGBA(100, 100))
	count, bytes := c.Stats()
	if count != 2 || bytes != 80_000 {
		t.Fatalf("expected count=2 bytes=80000, got count=%d bytes=%d", count, bytes)
	}

	c.Set("c", makeTestRGBA(100, 100))
	count, bytes = c.Stats()
	if count != 2 || bytes > 90_000 {
		t.Fatalf("expected byte-bounded eviction (count=2, bytes<=90000), got count=%d bytes=%d", count, bytes)
	}

	// Overwrite with larger image (200x200 = 160,000 bytes) should evict the other entry
	c.Set("c", makeTestRGBA(200, 200))
	count, bytes = c.Stats()
	if count != 1 || bytes != 160_000 {
		t.Fatalf("expected count=1 bytes=160000 after overwrite, got count=%d bytes=%d", count, bytes)
	}

	c.Clear()
	count, bytes = c.Stats()
	if count != 0 || bytes != 0 {
		t.Fatalf("expected empty cache after Clear, got count=%d bytes=%d", count, bytes)
	}
}

func TestDownscaleIfLarger(t *testing.T) {
	small := makeTestRGBA(200, 150)
	if got := downscaleIfLarger(small, 300); got != small {
		t.Errorf("expected small image to be returned unchanged")
	}

	large := makeTestRGBA(1200, 600)
	got := downscaleIfLarger(large, 300)
	b := got.Bounds()
	if b.Dx() > 300 || b.Dy() > 300 {
		t.Errorf("expected downscaled bounds <= 300, got %dx%d", b.Dx(), b.Dy())
	}
	if b.Dx() != 300 || b.Dy() != 150 {
		t.Errorf("expected aspect-ratio preserved 300x150, got %dx%d", b.Dx(), b.Dy())
	}
}
