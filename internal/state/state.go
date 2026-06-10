// Package state manages the persistent shopper session: the active cart and
// the order history, stored as JSON under the user's config directory so that
// order tracking survives between runs of the app.
package state

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	"gamerstore/internal/model"
)

// Store is the persisted application state for a single shopper.
type Store struct {
	Cart   model.Cart    `json:"cart"`
	Orders []model.Order `json:"orders"`

	path string
}

// dataPath returns the JSON file used to persist the store. It honors
// GAMERSTORE_DATA when set, otherwise falls back to the OS config dir.
func dataPath() string {
	if p := os.Getenv("GAMERSTORE_DATA"); p != "" {
		return p
	}
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		dir = "."
	}
	return filepath.Join(dir, "gamerstore", "store.json")
}

// Load reads persisted state from disk, returning an empty store when no
// save file exists yet. A corrupt file is treated as empty rather than fatal.
func Load() *Store {
	path := dataPath()
	s := &Store{path: path}

	b, err := os.ReadFile(path)
	if err != nil {
		return s // first run: nothing persisted yet
	}
	_ = json.Unmarshal(b, s) // tolerate a corrupt file by starting fresh
	s.path = path
	return s
}

// Save writes the current state to disk, creating parent directories.
func (s *Store) Save() error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, b, 0o644)
}

// Checkout converts the current cart into a placed order, clears the cart,
// and persists the result. It returns the created order.
func (s *Store) Checkout(ship model.ShippingInfo) (model.Order, error) {
	if len(s.Cart.Items) == 0 {
		return model.Order{}, fmt.Errorf("cart is empty")
	}

	now := time.Now()
	order := model.Order{
		ID:         newOrderID(),
		Items:      append([]model.CartItem(nil), s.Cart.Items...),
		Shipping:   ship,
		TotalCents: s.Cart.Total(),
		Status:     model.StatusPlaced,
		PlacedAt:   now,
		ETA:        now.Add(72 * time.Hour),
	}

	// Newest orders first.
	s.Orders = append([]model.Order{order}, s.Orders...)
	s.Cart.Clear()

	if err := s.Save(); err != nil {
		return order, err
	}
	return order, nil
}

// RefreshStatuses advances each order along the fulfillment timeline based on
// how long ago it was placed, simulating real shipping progress.
func (s *Store) RefreshStatuses() {
	now := time.Now()
	for i := range s.Orders {
		o := &s.Orders[i]
		elapsed := now.Sub(o.PlacedAt)
		switch {
		case elapsed >= 72*time.Hour:
			o.Status = model.StatusDelivered
		case elapsed >= 24*time.Hour:
			o.Status = model.StatusShipped
		case elapsed >= 1*time.Hour:
			o.Status = model.StatusProcessing
		default:
			o.Status = model.StatusPlaced
		}
	}
}

// newOrderID returns a short, human-readable order identifier.
func newOrderID() string {
	const letters = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 6)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return "GS-" + string(b)
}
