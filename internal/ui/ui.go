// Package ui implements the GamerStore terminal interface using Bubble Tea.
package ui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"gamerstore/internal/catalog"
	"gamerstore/internal/model"
	"gamerstore/internal/state"
)

// screen identifies the currently visible view.
type screen int

const (
	screenDashboard screen = iota
	screenCatalog
	screenDetail
	screenCart
	screenCheckout
	screenReceipt
	screenOrders
	screenOrderDetail
	screenBoot       // animated splash shown at launch
	screenProcessing // animated payment-processing step
)

// navTabs are the top-level destinations reachable from the nav bar.
var navTabs = []struct {
	label  string
	screen screen
}{
	{"Dashboard", screenDashboard},
	{"Shop", screenCatalog},
	{"Cart", screenCart},
	{"Orders", screenOrders},
}

// checkout form field indices.
const (
	fldName = iota
	fldAddress
	fldCity
	fldEmail
	fldCount
)

// Model is the root Bubble Tea model holding all application state.
type Model struct {
	store    *state.Store
	products []model.Product
	st       styles

	width  int
	height int

	screen   screen
	prevTab  screen // last top-level tab, for "back" navigation
	quitting bool

	// catalog/listing state
	filter   catalog.Filter
	filtered []model.Product
	catCur   int // cursor in product list
	search   textinput.Model
	searchOn bool

	// detail state
	detail model.Product
	qty    int

	// cart state
	cartCur int

	// checkout state
	form      []textinput.Model
	formCur   int
	lastOrder model.Order

	// orders state
	orderCur int
	viewing  model.Order

	// transient status line
	status      string
	isErr       bool
	statusFrame int // frame the status was set on, for auto-dismiss

	// animation state
	frame        int // monotonically increasing animation frame
	bootStart    int // frame the boot splash began
	payStart     int // frame payment processing began
	celebrate    int // remaining confetti frames on the receipt
	timelineFill int // animated fill level of the order-tracking timeline
}

// New constructs the root model with persisted state loaded from disk.
func New() Model {
	s := state.Load()
	s.RefreshStatuses()

	search := textinput.New()
	search.Placeholder = "search products…"
	search.CharLimit = 40
	search.Prompt = "🔍 "

	m := Model{
		store:    s,
		products: catalog.Products(),
		st:       newStyles(),
		screen:   screenBoot,
		prevTab:  screenDashboard,
		filter:   catalog.Filter{Sort: catalog.SortFeatured},
		search:   search,
		qty:      1,
		form:     newCheckoutForm(),
	}
	m.applyFilter()
	return m
}

// newCheckoutForm builds the four checkout text inputs.
func newCheckoutForm() []textinput.Model {
	labels := []struct{ ph string }{
		{"Ada Lovelace"},
		{"123 Render Lane"},
		{"Silicon City"},
		{"you@example.com"},
	}
	fields := make([]textinput.Model, fldCount)
	for i := range fields {
		ti := textinput.New()
		ti.Placeholder = labels[i].ph
		ti.CharLimit = 60
		ti.Prompt = "› "
		fields[i] = ti
	}
	return fields
}

// applyFilter recomputes the visible product slice and clamps the cursor.
func (m *Model) applyFilter() {
	m.filtered = catalog.Apply(m.products, m.filter)
	if m.catCur >= len(m.filtered) {
		m.catCur = len(m.filtered) - 1
	}
	if m.catCur < 0 {
		m.catCur = 0
	}
}

// Init implements tea.Model and starts the cursor blink and animation loop.
func (m Model) Init() tea.Cmd { return tea.Batch(textinput.Blink, tick()) }

// flash sets a transient status message that auto-dismisses after a while.
func (m *Model) flash(msg string, isErr bool) {
	m.status = msg
	m.isErr = isErr
	m.statusFrame = m.frame
}

// Update implements tea.Model and dispatches per-screen key handling.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tickMsg:
		m.advanceAnim()
		return m, tick()

	case tea.KeyMsg:
		// The boot splash can be skipped with any key.
		if m.screen == screenBoot {
			if k := msg.String(); k == "ctrl+c" || k == "q" {
				m.quitting = true
				return m, tea.Quit
			}
			m.enterStore()
			return m, nil
		}
		// Payment processing ignores input while it plays out.
		if m.screen == screenProcessing {
			if msg.String() == "ctrl+c" {
				m.quitting = true
				return m, tea.Quit
			}
			return m, nil
		}
		// When the search box is focused it captures most keys.
		if m.searchOn {
			return m.updateSearch(msg)
		}
		// The checkout form captures input while on that screen.
		if m.screen == screenCheckout {
			return m.updateCheckout(msg)
		}

		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "1":
			return m.goTab(screenDashboard), nil
		case "2":
			return m.goTab(screenCatalog), nil
		case "3":
			return m.goTab(screenCart), nil
		case "4":
			m.store.RefreshStatuses()
			return m.goTab(screenOrders), nil
		}

		switch m.screen {
		case screenDashboard:
			return m.updateDashboard(msg)
		case screenCatalog:
			return m.updateCatalog(msg)
		case screenDetail:
			return m.updateDetail(msg)
		case screenCart:
			return m.updateCart(msg)
		case screenReceipt:
			return m.updateReceipt(msg)
		case screenOrders:
			return m.updateOrders(msg)
		case screenOrderDetail:
			return m.updateOrderDetail(msg)
		}
	}
	return m, nil
}

// goTab switches to a top-level destination, clearing transient status.
func (m Model) goTab(s screen) Model {
	m.screen = s
	m.prevTab = s
	m.status = ""
	return m
}

// updateDashboard handles keys on the landing screen.
func (m Model) updateDashboard(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "s":
		return m.goTab(screenCatalog), nil
	}
	return m, nil
}

// updateCatalog handles browsing, filtering and sorting the catalog.
func (m Model) updateCatalog(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.catCur > 0 {
			m.catCur--
		}
	case "down", "j":
		if m.catCur < len(m.filtered)-1 {
			m.catCur++
		}
	case "/":
		m.searchOn = true
		m.search.SetValue(m.filter.Query)
		m.search.CursorEnd()
		return m, m.search.Focus()
	case "c":
		// cycle category filter
		m.cycleCategory(1)
		m.applyFilter()
	case "C":
		m.cycleCategory(-1)
		m.applyFilter()
	case "s":
		m.filter.Sort = (m.filter.Sort + 1) % 5
		m.applyFilter()
	case "p":
		m.cyclePriceCap()
		m.applyFilter()
	case "i":
		m.filter.InStockOnly = !m.filter.InStockOnly
		m.applyFilter()
	case "x":
		m.filter = catalog.Filter{Sort: catalog.SortFeatured}
		m.applyFilter()
		m.flash("Filters cleared", false)
	case "a":
		// quick add-to-cart from the list
		if p, ok := m.currentProduct(); ok && p.InStock() {
			m.store.Cart.Add(p, 1)
			_ = m.store.Save()
			m.flash("Added "+p.Name+" to cart", false)
		} else if ok {
			m.flash(p.Name+" is out of stock", true)
		}
	case "enter":
		if p, ok := m.currentProduct(); ok {
			m.detail = p
			m.qty = 1
			m.screen = screenDetail
			m.status = ""
		}
	}
	return m, nil
}

// cycleCategory moves the category filter forward (dir=1) or back (dir=-1),
// treating "all" as a slot before the first category.
func (m *Model) cycleCategory(dir int) {
	cur := -1 // -1 == all
	for i, c := range model.Categories {
		if c == m.filter.Category {
			cur = i
			break
		}
	}
	cur += dir
	n := len(model.Categories)
	switch {
	case cur < -1:
		cur = n - 1
	case cur >= n:
		cur = -1
	}
	if cur == -1 {
		m.filter.Category = ""
	} else {
		m.filter.Category = model.Categories[cur]
	}
	m.catCur = 0
}

// priceCaps are the selectable maximum-price filter steps in cents.
var priceCaps = []int{0, 9900, 19900, 49900, 99900, 199900}

// cyclePriceCap advances the maximum-price filter through preset steps.
func (m *Model) cyclePriceCap() {
	idx := 0
	for i, c := range priceCaps {
		if c == m.filter.MaxPriceCents {
			idx = i
			break
		}
	}
	idx = (idx + 1) % len(priceCaps)
	m.filter.MaxPriceCents = priceCaps[idx]
}

// updateSearch routes keys to the search input while it is focused.
func (m Model) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "esc":
		m.filter.Query = m.search.Value()
		m.searchOn = false
		m.search.Blur()
		m.applyFilter()
		return m, nil
	}
	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)
	m.filter.Query = m.search.Value()
	m.applyFilter()
	return m, cmd
}

// updateDetail handles the product detail screen.
func (m Model) updateDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "backspace", "b":
		m.screen = screenCatalog
	case "left", "h", "-":
		if m.qty > 1 {
			m.qty--
		}
	case "right", "l", "+", "=":
		if m.qty < m.detail.Stock {
			m.qty++
		}
	case "a", "enter":
		if !m.detail.InStock() {
			m.flash(m.detail.Name+" is out of stock", true)
			return m, nil
		}
		m.store.Cart.Add(m.detail, m.qty)
		_ = m.store.Save()
		m.flash(plural(m.qty, "unit")+" of "+m.detail.Name+" added to cart", false)
	}
	return m, nil
}

// updateCart handles the cart screen: quantity edits and removal.
func (m Model) updateCart(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := m.store.Cart.Items
	switch msg.String() {
	case "up", "k":
		if m.cartCur > 0 {
			m.cartCur--
		}
	case "down", "j":
		if m.cartCur < len(items)-1 {
			m.cartCur++
		}
	case "left", "h", "-":
		if m.cartCur < len(items) {
			it := items[m.cartCur]
			m.store.Cart.SetQuantity(m.cartCur, it.Quantity-1)
			_ = m.store.Save()
			m.clampCartCursor()
		}
	case "right", "l", "+", "=":
		if m.cartCur < len(items) {
			it := items[m.cartCur]
			m.store.Cart.SetQuantity(m.cartCur, it.Quantity+1)
			_ = m.store.Save()
		}
	case "r", "d", "delete":
		if m.cartCur < len(items) {
			name := items[m.cartCur].Product.Name
			m.store.Cart.Remove(m.cartCur)
			_ = m.store.Save()
			m.clampCartCursor()
			m.flash("Removed "+name, false)
		}
	case "x":
		m.store.Cart.Clear()
		_ = m.store.Save()
		m.cartCur = 0
		m.flash("Cart emptied", false)
	case "enter", "C":
		if len(m.store.Cart.Items) == 0 {
			m.flash("Your cart is empty", true)
			return m, nil
		}
		m.screen = screenCheckout
		m.formCur = 0
		for i := range m.form {
			m.form[i].Blur()
		}
		m.form[0].Focus()
		m.status = ""
		return m, textinput.Blink
	}
	return m, nil
}

// clampCartCursor keeps the cart cursor within bounds after a removal.
func (m *Model) clampCartCursor() {
	if m.cartCur >= len(m.store.Cart.Items) {
		m.cartCur = len(m.store.Cart.Items) - 1
	}
	if m.cartCur < 0 {
		m.cartCur = 0
	}
}

// updateCheckout drives the shipping form and order placement.
func (m Model) updateCheckout(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenCart
		for i := range m.form {
			m.form[i].Blur()
		}
		return m, nil
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "tab", "down":
		m.focusForm(m.formCur + 1)
		return m, textinput.Blink
	case "shift+tab", "up":
		m.focusForm(m.formCur - 1)
		return m, textinput.Blink
	case "enter":
		// Advance through fields; place the order from the last field.
		if m.formCur < fldCount-1 {
			m.focusForm(m.formCur + 1)
			return m, textinput.Blink
		}
		return m.placeOrder()
	}

	var cmd tea.Cmd
	m.form[m.formCur], cmd = m.form[m.formCur].Update(msg)
	return m, cmd
}

// focusForm moves focus to field i (wrapping) and blurs the rest.
func (m *Model) focusForm(i int) {
	if i < 0 {
		i = fldCount - 1
	}
	i %= fldCount
	for j := range m.form {
		m.form[j].Blur()
	}
	m.formCur = i
	m.form[i].Focus()
}

// placeOrder validates the form, creates the order, and shows the receipt.
func (m Model) placeOrder() (tea.Model, tea.Cmd) {
	ship := model.ShippingInfo{
		Name:    trimmed(m.form[fldName].Value()),
		Address: trimmed(m.form[fldAddress].Value()),
		City:    trimmed(m.form[fldCity].Value()),
		Email:   trimmed(m.form[fldEmail].Value()),
	}
	if ship.Name == "" || ship.Address == "" || ship.City == "" || ship.Email == "" {
		m.flash("Please fill in every shipping field", true)
		return m, nil
	}

	order, err := m.store.Checkout(ship)
	if err != nil {
		m.flash("Checkout failed: "+err.Error(), true)
		return m, nil
	}
	m.lastOrder = order
	for i := range m.form {
		m.form[i].SetValue("")
		m.form[i].Blur()
	}
	m.cartCur = 0
	// Play the payment-processing animation; advanceAnim flips us to the
	// receipt (with confetti) once it finishes.
	m.screen = screenProcessing
	m.payStart = m.frame
	m.flash("", false)
	return m, nil
}

// updateReceipt handles the order-confirmation screen.
func (m Model) updateReceipt(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "o":
		m.store.RefreshStatuses()
		return m.goTab(screenOrders), nil
	case "s", "esc":
		return m.goTab(screenCatalog), nil
	}
	return m, nil
}

// updateOrders handles the order-history list.
func (m Model) updateOrders(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "k":
		if m.orderCur > 0 {
			m.orderCur--
		}
	case "down", "j":
		if m.orderCur < len(m.store.Orders)-1 {
			m.orderCur++
		}
	case "enter":
		if m.orderCur < len(m.store.Orders) {
			m.viewing = m.store.Orders[m.orderCur]
			m.screen = screenOrderDetail
			m.timelineFill = 0 // replay the tracking timeline fill animation
		}
	}
	return m, nil
}

// updateOrderDetail handles the single-order tracking screen.
func (m Model) updateOrderDetail(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "backspace", "b":
		m.screen = screenOrders
	}
	return m, nil
}

// currentProduct returns the product under the catalog cursor.
func (m Model) currentProduct() (model.Product, bool) {
	if m.catCur < 0 || m.catCur >= len(m.filtered) {
		return model.Product{}, false
	}
	return m.filtered[m.catCur], true
}
