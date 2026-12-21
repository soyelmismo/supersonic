package browsing

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"github.com/supersonic-app/supersonic/ui/controller"
)

type stubSavedPage struct {
	id int
}

func (s *stubSavedPage) Restore() Page {
	return &stubPage{id: s.id}
}

type stubPage struct {
	widget.BaseWidget
	id int
}

func (s *stubPage) Save() SavedPage                     { return &stubSavedPage{id: s.id} }
func (s *stubPage) Reload()                             {}
func (s *stubPage) Route() controller.Route             { return controller.Route{} }
func (s *stubPage) CreateRenderer() fyne.WidgetRenderer { return nil }

func TestBrowsingPaneHistoryCapped(t *testing.T) {
	bp := &BrowsingPane{}

	total := maxHistoryEntries + 10
	for i := 0; i < total; i++ {
		bp.addPageToHistory(&stubPage{id: i}, true)
	}

	if len(bp.history) != maxHistoryEntries {
		t.Fatalf("expected history len=%d, got %d", maxHistoryEntries, len(bp.history))
	}
	if bp.historyIdx != maxHistoryEntries {
		t.Fatalf("expected historyIdx=%d, got %d", maxHistoryEntries, bp.historyIdx)
	}
	// Oldest retained item should be id=10
	first, ok := bp.history[0].(*stubSavedPage)
	if !ok || first.id != 10 {
		t.Fatalf("expected oldest retained id=10, got %+v", bp.history[0])
	}
	last, ok := bp.history[maxHistoryEntries-1].(*stubSavedPage)
	if !ok || last.id != total-1 {
		t.Fatalf("expected newest retained id=%d, got %+v", total-1, bp.history[maxHistoryEntries-1])
	}
	if !bp.CanGoBack() {
		t.Fatal("expected CanGoBack() to be true")
	}
	if bp.CanGoForward() {
		t.Fatal("expected CanGoForward() to be false at tail")
	}
}
