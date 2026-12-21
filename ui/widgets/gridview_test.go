package widgets

import (
	"image"
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestGridViewClearReleasesCardsAndIter(t *testing.T) {
	test.NewApp()
	card := NewGridViewItem(nil)
	card.itemID = "album-1"
	card.secondaryIDs = []string{"artist-1"}
	card.model = &GridViewItemModel{ID: "album-1", Name: "Album"}
	card.NextUpdateModel = card.model
	card.Cover.SetImage(image.NewRGBA(image.Rect(0, 0, 16, 16)))

	gv := &GridView{
		GridViewState: GridViewState{
			items: []GridViewItemModel{{ID: "album-1"}},
		},
		itemForIndex: map[int]*GridViewItem{0: card},
	}

	gv.Clear()

	if len(gv.items) != 0 {
		t.Fatalf("expected items cleared, got %d", len(gv.items))
	}
	if len(gv.itemForIndex) != 0 {
		t.Fatalf("expected itemForIndex cleared, got %d", len(gv.itemForIndex))
	}
	if card.itemID != "" || card.model != nil || card.NextUpdateModel != nil || card.secondaryIDs != nil {
		t.Fatalf("expected card metadata cleared, got id=%q model=%v next=%v sec=%v",
			card.itemID, card.model, card.NextUpdateModel, card.secondaryIDs)
	}
	if card.Cover.Im.image != nil {
		t.Fatal("expected card cover image cleared to nil")
	}
}
