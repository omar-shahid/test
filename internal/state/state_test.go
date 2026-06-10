package state

import (
	"path/filepath"
	"testing"
	"time"

	"gamerstore/internal/model"
)

// newTempStore returns a Store backed by a temp file for isolated tests.
func newTempStore(t *testing.T) *Store {
	t.Helper()
	return &Store{path: filepath.Join(t.TempDir(), "store.json")}
}

func TestCheckoutCreatesOrderAndClearsCart(t *testing.T) {
	s := newTempStore(t)
	s.Cart.Add(model.Product{ID: "a", Name: "Rig", PriceCents: 100000, Stock: 5}, 1)

	order, err := s.Checkout(model.ShippingInfo{
		Name: "Ada", Address: "1 Render Ln", City: "SF", Email: "a@b.c",
	})
	if err != nil {
		t.Fatalf("checkout error: %v", err)
	}
	if order.ID == "" {
		t.Error("expected an order id")
	}
	if len(s.Cart.Items) != 0 {
		t.Error("cart should be cleared after checkout")
	}
	if len(s.Orders) != 1 {
		t.Fatalf("expected 1 order, got %d", len(s.Orders))
	}
	if s.Orders[0].Status != model.StatusPlaced {
		t.Errorf("new order status = %s, want Placed", s.Orders[0].Status)
	}
}

func TestCheckoutEmptyCartFails(t *testing.T) {
	s := newTempStore(t)
	if _, err := s.Checkout(model.ShippingInfo{}); err == nil {
		t.Error("expected error checking out empty cart")
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "store.json")

	s := &Store{path: path}
	s.Cart.Add(model.Product{ID: "x", Name: "Mouse", PriceCents: 3900, Stock: 9}, 2)
	if err := s.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}

	t.Setenv("GAMERSTORE_DATA", path)
	loaded := Load()
	if loaded.Cart.Count() != 2 {
		t.Errorf("loaded cart count = %d, want 2", loaded.Cart.Count())
	}
}

func TestRefreshStatusesAdvancesByElapsed(t *testing.T) {
	s := newTempStore(t)
	now := time.Now()
	s.Orders = []model.Order{
		{ID: "1", PlacedAt: now},                       // Placed
		{ID: "2", PlacedAt: now.Add(-2 * time.Hour)},   // Processing
		{ID: "3", PlacedAt: now.Add(-30 * time.Hour)},  // Shipped
		{ID: "4", PlacedAt: now.Add(-100 * time.Hour)}, // Delivered
	}
	s.RefreshStatuses()
	want := []model.OrderStatus{
		model.StatusPlaced, model.StatusProcessing,
		model.StatusShipped, model.StatusDelivered,
	}
	for i, w := range want {
		if s.Orders[i].Status != w {
			t.Errorf("order %d status = %s, want %s", i, s.Orders[i].Status, w)
		}
	}
}
