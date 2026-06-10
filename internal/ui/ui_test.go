package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// key builds a tea.KeyMsg for a single rune.
func key(r rune) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
}

// named builds a tea.KeyMsg for a special key like enter or esc.
func named(t tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: t} }

// send applies a message and returns the concrete model.
func send(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

// newTestModel builds a model with an isolated, sized viewport and an
// in-memory data path so tests never touch the real save file.
func newTestModel(t *testing.T) Model {
	t.Helper()
	t.Setenv("GAMERSTORE_DATA", t.TempDir()+"/store.json")
	m := New()
	m = send(m, tea.WindowSizeMsg{Width: 100, Height: 40})
	// Skip past the animated boot splash so tests start on the dashboard.
	m.screen = screenDashboard
	return m
}

// TestEveryScreenRenders walks each screen and ensures View never panics
// and always produces output.
func TestEveryScreenRenders(t *testing.T) {
	m := newTestModel(t)
	screens := []screen{
		screenDashboard, screenCatalog, screenDetail, screenCart,
		screenCheckout, screenReceipt, screenOrders, screenOrderDetail,
	}
	for _, s := range screens {
		m.screen = s
		if s == screenDetail {
			m.detail = m.products[0]
		}
		if s == screenOrderDetail && len(m.store.Orders) > 0 {
			m.viewing = m.store.Orders[0]
		}
		if out := m.View(); strings.TrimSpace(out) == "" {
			t.Errorf("screen %d rendered empty", s)
		}
	}
}

// TestBrowseAddCheckoutFlow exercises the full happy path end to end.
func TestBrowseAddCheckoutFlow(t *testing.T) {
	m := newTestModel(t)

	// Go to shop, open first product, add 2 to cart.
	m = send(m, key('2'))
	if m.screen != screenCatalog {
		t.Fatalf("expected catalog, got %d", m.screen)
	}
	m = send(m, named(tea.KeyEnter)) // open detail
	if m.screen != screenDetail {
		t.Fatalf("expected detail, got %d", m.screen)
	}
	m = send(m, key('+')) // qty -> 2
	m = send(m, key('a')) // add to cart
	if got := m.store.Cart.Count(); got != 2 {
		t.Fatalf("cart count = %d, want 2", got)
	}

	// Go to cart, then checkout.
	m = send(m, key('3'))
	m = send(m, named(tea.KeyEnter)) // -> checkout form
	if m.screen != screenCheckout {
		t.Fatalf("expected checkout, got %d", m.screen)
	}

	// Fill the form fields.
	values := []string{"Ada Lovelace", "1 Render Ln", "Silicon City", "ada@b.io"}
	for i, v := range values {
		m.focusForm(i)
		m.form[i].SetValue(v)
	}
	m.formCur = fldEmail
	m = send(m, named(tea.KeyEnter)) // place order -> processing animation

	if m.screen != screenProcessing {
		t.Fatalf("expected processing after order, got %d", m.screen)
	}
	if m.store.Cart.Count() != 0 {
		t.Errorf("cart should be empty after checkout")
	}
	if len(m.store.Orders) != 1 {
		t.Errorf("expected 1 saved order, got %d", len(m.store.Orders))
	}

	// Let the payment animation play out; it should land on the receipt.
	for i := 0; i < payFrames+2; i++ {
		m = send(m, tickMsg(time.Now()))
	}
	if m.screen != screenReceipt {
		t.Fatalf("expected receipt after processing, got %d", m.screen)
	}
	if m.celebrate <= 0 {
		t.Errorf("expected confetti celebration to be active on receipt")
	}
}

// TestBootSplashAutoAdvances confirms the splash animates and then lands on
// the dashboard once it has played out.
func TestBootSplashAutoAdvances(t *testing.T) {
	t.Setenv("GAMERSTORE_DATA", t.TempDir()+"/store.json")
	m := send(New(), tea.WindowSizeMsg{Width: 100, Height: 40})
	if m.screen != screenBoot {
		t.Fatalf("expected to start on boot splash, got %d", m.screen)
	}
	if strings.TrimSpace(m.View()) == "" {
		t.Error("boot splash rendered empty")
	}
	for i := 0; i < bootHoldFrames+2; i++ {
		m = send(m, tickMsg(time.Now()))
	}
	if m.screen != screenDashboard {
		t.Errorf("expected dashboard after boot, got %d", m.screen)
	}
}

// TestBootSkippableByKey confirms any key dismisses the splash.
func TestBootSkippableByKey(t *testing.T) {
	t.Setenv("GAMERSTORE_DATA", t.TempDir()+"/store.json")
	m := send(New(), tea.WindowSizeMsg{Width: 100, Height: 40})
	m = send(m, named(tea.KeyEnter))
	if m.screen != screenDashboard {
		t.Errorf("expected key to skip boot to dashboard, got %d", m.screen)
	}
}

// TestCheckoutValidationRejectsBlankFields ensures empty forms are blocked.
func TestCheckoutValidationRejectsBlankFields(t *testing.T) {
	m := newTestModel(t)
	m.store.Cart.Add(m.products[0], 1)
	m.screen = screenCheckout
	m.formCur = fldEmail
	m = send(m, named(tea.KeyEnter))
	if m.screen != screenCheckout {
		t.Errorf("blank checkout should stay on form, got screen %d", m.screen)
	}
	if !m.isErr {
		t.Errorf("expected validation error flash")
	}
}

// TestCatalogFilters checks category cycling and reset.
func TestCatalogFilters(t *testing.T) {
	m := newTestModel(t)
	m.screen = screenCatalog
	all := len(m.filtered)

	m = send(m, key('c')) // pick a category
	if m.filter.Category == "" {
		t.Error("expected a category to be selected")
	}
	if len(m.filtered) > all {
		t.Error("filtered set should not grow when narrowing")
	}

	m = send(m, key('x')) // reset
	if m.filter.Category != "" || len(m.filtered) != all {
		t.Error("reset should restore the full catalog")
	}
}

// TestQuickAddFromList adds straight from the catalog row.
func TestQuickAddFromList(t *testing.T) {
	m := newTestModel(t)
	m.screen = screenCatalog
	// Ensure cursor is on an in-stock product.
	for i, p := range m.filtered {
		if p.InStock() {
			m.catCur = i
			break
		}
	}
	m = send(m, key('a'))
	if m.store.Cart.Count() != 1 {
		t.Errorf("quick-add failed, cart count = %d", m.store.Cart.Count())
	}
}
