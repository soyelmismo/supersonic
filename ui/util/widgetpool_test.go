package util

import (
	"context"
	"testing"
	"time"

	"fyne.io/fyne/v2/canvas"
)

func TestWidgetPoolMaxCapAndNilRelease(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	p := NewWidgetPool(ctx)

	// Nil release should be ignored
	p.Release(WidgetTypeTracklist, nil)
	if got := p.Obtain(WidgetTypeTracklist); got != nil {
		t.Fatalf("expected nil from empty pool, got %v", got)
	}

	// Single-cap widget types should keep at most 1 item
	w1 := canvas.NewRectangle(nil)
	w2 := canvas.NewRectangle(nil)
	p.Release(WidgetTypeTracklist, w1)
	p.Release(WidgetTypeTracklist, w2)
	if len(p.pools[WidgetTypeTracklist]) != 1 {
		t.Fatalf("expected tracklist pool cap=1, got %d", len(p.pools[WidgetTypeTracklist]))
	}
	if got := p.Obtain(WidgetTypeTracklist); got != w1 {
		t.Fatalf("expected w1, got %v", got)
	}

	// GridView allows up to 2 items
	g1 := canvas.NewRectangle(nil)
	g2 := canvas.NewRectangle(nil)
	g3 := canvas.NewRectangle(nil)
	p.Release(WidgetTypeGridView, g1)
	p.Release(WidgetTypeGridView, g2)
	p.Release(WidgetTypeGridView, g3)
	if len(p.pools[WidgetTypeGridView]) != 2 {
		t.Fatalf("expected gridview pool cap=2, got %d", len(p.pools[WidgetTypeGridView]))
	}
}

func TestWidgetPoolCleanupReleasesBackingArray(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	p := NewWidgetPool(ctx)
	w := canvas.NewRectangle(nil)
	p.Release(WidgetTypeAlbumPageHeader, w)

	// Age item beyond singleItemExpiry
	p.mut.Lock()
	p.pools[WidgetTypeAlbumPageHeader][0].releasedAt = time.Now().Add(-2 * singleItemExpiry).UnixMilli()
	p.mut.Unlock()

	p.cleanUpExpiredItems()

	p.mut.Lock()
	defer p.mut.Unlock()
	if p.pools[WidgetTypeAlbumPageHeader] != nil {
		t.Fatalf("expected nil slice after all items expired, got len=%d", len(p.pools[WidgetTypeAlbumPageHeader]))
	}
}
