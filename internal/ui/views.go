package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"gamerstore/internal/catalog"
	"gamerstore/internal/model"
)

// contentWidth returns a sane render width clamped to the terminal.
func (m Model) contentWidth() int {
	w := m.width - 2
	if w < 64 {
		w = 64
	}
	if w > 110 {
		w = 110
	}
	return w
}

// View implements tea.Model and composes header, body and footer.
func (m Model) View() string {
	if m.quitting {
		return m.st.dim.Render("\n  Thanks for shopping at GamerStore. GG! 👋\n\n")
	}

	// Full-screen animated screens render without the nav chrome.
	switch m.screen {
	case screenBoot:
		return m.st.app.Render(m.renderBoot())
	case screenProcessing:
		return m.st.app.Render(m.renderProcessing())
	}

	var b strings.Builder
	b.WriteString(m.renderHeader())
	b.WriteString("\n")

	switch m.screen {
	case screenDashboard:
		b.WriteString(m.renderDashboard())
	case screenCatalog:
		b.WriteString(m.renderCatalog())
	case screenDetail:
		b.WriteString(m.renderDetail())
	case screenCart:
		b.WriteString(m.renderCart())
	case screenCheckout:
		b.WriteString(m.renderCheckout())
	case screenReceipt:
		b.WriteString(m.renderReceipt())
	case screenOrders:
		b.WriteString(m.renderOrders())
	case screenOrderDetail:
		b.WriteString(m.renderOrderDetail())
	}

	b.WriteString("\n")
	b.WriteString(m.renderFooter())
	return m.st.app.Render(b.String())
}

// renderHeader draws the ASCII logo and the navigation bar.
func (m Model) renderHeader() string {
	logo := m.st.logo.Render("▰▱ GAMERSTORE")
	tag := m.st.tagline.Render(" // gaming rigs & gear, straight from the terminal")
	title := lipgloss.JoinHorizontal(lipgloss.Bottom, logo, tag)

	// Active tab is the current screen mapped back to its top-level tab.
	active := m.activeTab()
	var tabs []string
	for i, t := range navTabs {
		label := fmt.Sprintf("%d %s", i+1, t.label)
		if t.screen == screenCart {
			if n := m.store.Cart.Count(); n > 0 {
				label = fmt.Sprintf("%d Cart (%d)", i+1, n)
			} else {
				label = fmt.Sprintf("%d Cart", i+1)
			}
		}
		if t.screen == active {
			tabs = append(tabs, m.st.navActive.Render(label))
		} else {
			tabs = append(tabs, m.st.navItem.Render(label))
		}
	}
	nav := m.st.navBar.Render(lipgloss.JoinHorizontal(lipgloss.Center, tabs...))
	rule := m.st.divider.Render(strings.Repeat("─", m.contentWidth()))
	return title + "\n" + nav + "\n" + rule
}

// activeTab maps the current screen to the top-level tab to highlight.
func (m Model) activeTab() screen {
	switch m.screen {
	case screenDetail:
		return screenCatalog
	case screenCheckout, screenReceipt:
		return screenCart
	case screenOrderDetail:
		return screenOrders
	default:
		return m.screen
	}
}

// renderDashboard is the landing screen with quick stats and highlights.
func (m Model) renderDashboard() string {
	w := m.contentWidth()

	welcome := m.st.text.Render("Welcome back, commander. ") +
		m.st.accent.Render("Your loadout HQ:")

	// Stat tiles.
	cartCount := m.store.Cart.Count()
	cartTotal := model.Dollars(m.store.Cart.Total())
	openOrders := 0
	for _, o := range m.store.Orders {
		if o.Status != model.StatusDelivered {
			openOrders++
		}
	}
	tiles := lipgloss.JoinHorizontal(lipgloss.Top,
		m.statTile("CART ITEMS", fmt.Sprintf("%d", cartCount)),
		m.statTile("CART TOTAL", cartTotal),
		m.statTile("OPEN ORDERS", fmt.Sprintf("%d", openOrders)),
		m.statTile("CATALOG", fmt.Sprintf("%d items", len(m.products))),
	)

	// Featured / top-rated picks.
	var picks strings.Builder
	picks.WriteString(m.st.panelTitle.Render("🔥 Top-Rated Gear") + "\n")
	top := catalog.Apply(m.products, catalog.Filter{Sort: catalog.SortRating})
	for i := 0; i < 4 && i < len(top); i++ {
		p := top[i]
		line := fmt.Sprintf("  %s  %s  %s",
			m.st.text.Render(pad(truncate(p.Name, 30), 30)),
			m.st.rating.Render(pad(stars(p.Rating), 12)),
			m.st.price.Render(p.Price()))
		picks.WriteString(line + "\n")
	}

	body := welcome + "\n\n" + tiles + "\n\n" + picks.String() + "\n" +
		m.st.dim.Render("Press ") + m.st.helpKey.Render("Enter") +
		m.st.dim.Render(" or ") + m.st.helpKey.Render("s") +
		m.st.dim.Render(" to start shopping.")

	return m.st.panel.Width(w - 2).Render(body)
}

// statTile renders a small labeled metric box for the dashboard.
func (m Model) statTile(label, value string) string {
	inner := m.st.dim.Render(label) + "\n" + m.st.accent.Bold(true).Render(value)
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(colMagenta).
		Padding(0, 2).Margin(0, 1, 0, 0).
		Width(20).Render(inner)
}

// renderCatalog draws the filter bar and the scrollable product list.
func (m Model) renderCatalog() string {
	w := m.contentWidth()
	var b strings.Builder

	// Filter chips line.
	b.WriteString(m.renderFilterBar(w))
	b.WriteString("\n")

	if len(m.filtered) == 0 {
		b.WriteString(m.st.dim.Render("  No products match your filters. Press ") +
			m.st.helpKey.Render("x") + m.st.dim.Render(" to reset."))
		return m.st.panel.Width(w - 2).Render(b.String())
	}

	// Column header.
	header := fmt.Sprintf("  %s %s %s %s %s",
		pad("PRODUCT", 30), pad("BRAND", 13), pad("CATEGORY", 15),
		pad("RATING", 9), "PRICE")
	b.WriteString(m.st.dim.Render(header) + "\n")

	// Visible window of rows.
	const maxRows = 12
	start := 0
	if m.catCur >= maxRows {
		start = m.catCur - maxRows + 1
	}
	end := start + maxRows
	if end > len(m.filtered) {
		end = len(m.filtered)
	}

	for i := start; i < end; i++ {
		p := m.filtered[i]
		cursor := "  "
		if i == m.catCur {
			cursor = m.st.magenta.Render("▶ ")
		}
		name := truncate(p.Name, 29)
		stock := ""
		if !p.InStock() {
			stock = " " + m.st.badgeOut.Render("SOLD OUT")
		} else if p.Stock <= 8 {
			stock = " " + m.st.rating.Render(fmt.Sprintf("(%d left)", p.Stock))
		}

		rowText := fmt.Sprintf("%s %s %s %s %s",
			pad(name, 30), pad(truncate(p.Brand, 12), 13),
			pad(truncate(string(p.Category), 14), 15),
			pad(fmt.Sprintf("★ %.1f", p.Rating), 9),
			p.Price())

		line := cursor + rowText + stock
		if i == m.catCur {
			line = cursor + m.st.rowSel.Render(rowText) + stock
		}
		b.WriteString(line + "\n")
	}

	b.WriteString(m.st.dim.Render(fmt.Sprintf("\n  Showing %d of %d products",
		len(m.filtered), len(m.products))))

	return m.st.panel.Width(w - 2).Render(b.String())
}

// renderFilterBar draws the active filter/search/sort chips.
func (m Model) renderFilterBar(w int) string {
	if m.searchOn {
		return m.st.inputBox.Width(w - 6).Render(m.search.View())
	}

	cat := "All"
	if m.filter.Category != "" {
		cat = string(m.filter.Category)
	}
	price := "Any"
	if m.filter.MaxPriceCents > 0 {
		price = "≤ " + model.Dollars(m.filter.MaxPriceCents)
	}
	stock := "All"
	if m.filter.InStockOnly {
		stock = "In stock"
	}

	chip := func(label, val string, on bool) string {
		s := m.st.chip
		if on {
			s = m.st.chipOn
		}
		return s.Render(label + ": " + val)
	}

	chips := lipgloss.JoinHorizontal(lipgloss.Center,
		chip("Category", cat, m.filter.Category != ""),
		" ",
		chip("Sort", m.filter.Sort.String(), m.filter.Sort != catalog.SortFeatured),
		" ",
		chip("Price", price, m.filter.MaxPriceCents > 0),
		" ",
		chip("Stock", stock, m.filter.InStockOnly),
	)
	q := ""
	if m.filter.Query != "" {
		q = "  " + m.st.accent.Render("🔍 "+m.filter.Query)
	}
	return chips + q
}

// renderDetail draws a single product's full spec sheet.
func (m Model) renderDetail() string {
	w := m.contentWidth()
	p := m.detail
	var b strings.Builder

	b.WriteString(m.st.panelTitle.Render(p.Name) + "  " +
		m.st.dim.Render("by "+p.Brand) + "\n")
	b.WriteString(m.st.rating.Render(stars(p.Rating)) + "    " +
		m.st.price.Render(p.Price()) + "    ")
	if p.InStock() {
		b.WriteString(m.st.badge.Render(fmt.Sprintf("IN STOCK · %d", p.Stock)))
	} else {
		b.WriteString(m.st.badgeOut.Render("SOLD OUT"))
	}
	b.WriteString("\n\n")
	b.WriteString(m.st.text.Render(p.Blurb) + "\n\n")

	// Spec sheet — stable ordering for readability.
	b.WriteString(m.st.accent.Render("SPECIFICATIONS") + "\n")
	for _, k := range specOrder(p) {
		b.WriteString(fmt.Sprintf("  %s %s\n",
			m.st.dim.Render(pad(k, 14)), m.st.text.Render(p.Specs[k])))
	}

	if len(p.Tags) > 0 {
		b.WriteString("\n" + m.st.dim.Render("tags: "+strings.Join(p.Tags, ", ")) + "\n")
	}

	// Quantity selector.
	b.WriteString("\n" + m.st.dim.Render("Quantity:  ") +
		m.st.magenta.Render("◄ ") +
		m.st.accent.Bold(true).Render(fmt.Sprintf(" %d ", m.qty)) +
		m.st.magenta.Render(" ►") +
		m.st.dim.Render(fmt.Sprintf("   subtotal %s",
			model.Dollars(p.PriceCents*m.qty))))

	return m.st.panel.Width(w - 2).Render(b.String())
}

// specOrder returns spec keys in a friendly, deterministic order.
func specOrder(p model.Product) []string {
	preferred := []string{
		"CPU", "GPU", "RAM", "Storage", "Cooling", "PSU",
		"Memory", "Boost Clock", "TDP", "Ports",
		"Switches", "Layout", "Connection", "Build", "Keycaps",
		"Sensor", "Weight", "Polling", "Battery", "Cable",
		"Panel", "Resolution", "Refresh", "Response", "HDR",
		"Drivers", "Mic", "Extra",
		"Material", "Recline", "Lumbar", "Max Load",
	}
	seen := map[string]bool{}
	var out []string
	for _, k := range preferred {
		if _, ok := p.Specs[k]; ok {
			out = append(out, k)
			seen[k] = true
		}
	}
	for k := range p.Specs {
		if !seen[k] {
			out = append(out, k)
		}
	}
	return out
}

// renderCart draws the cart line items and the order summary.
func (m Model) renderCart() string {
	w := m.contentWidth()
	var b strings.Builder

	if len(m.store.Cart.Items) == 0 {
		body := m.st.panelTitle.Render("Your cart is empty") + "\n\n" +
			m.st.dim.Render("Press ") + m.st.helpKey.Render("2") +
			m.st.dim.Render(" to browse the shop and add some gear.")
		return m.st.panel.Width(w - 2).Render(body)
	}

	b.WriteString(m.st.panelTitle.Render("🛒 Your Cart") + "\n\n")
	header := fmt.Sprintf("  %s %s %s %s",
		pad("ITEM", 34), pad("QTY", 12), pad("UNIT", 12), "SUBTOTAL")
	b.WriteString(m.st.dim.Render(header) + "\n")

	for i, it := range m.store.Cart.Items {
		cursor := "  "
		if i == m.cartCur {
			cursor = m.st.magenta.Render("▶ ")
		}
		qtyBox := fmt.Sprintf("◄ %d ►", it.Quantity)
		rowText := fmt.Sprintf("%s %s %s %s",
			pad(truncate(it.Product.Name, 33), 34),
			pad(qtyBox, 12),
			pad(it.Product.Price(), 12),
			model.Dollars(it.Subtotal()))
		if i == m.cartCur {
			rowText = m.st.rowSel.Render(rowText)
		}
		b.WriteString(cursor + rowText + "\n")
	}

	// Summary block.
	c := &m.store.Cart
	ship := "FREE"
	if c.ShippingCents() > 0 {
		ship = model.Dollars(c.ShippingCents())
	}
	b.WriteString("\n" + m.st.divider.Render(strings.Repeat("─", w-6)) + "\n")
	b.WriteString(m.summaryLine(w, "Subtotal", model.Dollars(c.Subtotal())))
	b.WriteString(m.summaryLine(w, "Shipping", ship))
	b.WriteString(m.summaryLine(w, "Tax (8%)", model.Dollars(c.TaxCents())))
	b.WriteString(m.st.heroTotal.Render(rightAlign(w, "TOTAL", model.Dollars(c.Total()))) + "\n")

	return m.st.panel.Width(w - 2).Render(b.String())
}

// summaryLine renders one label/value pair with the value right-aligned to
// fit the current panel width.
func (m Model) summaryLine(w int, label, value string) string {
	return m.st.dim.Render("  "+label) +
		m.st.text.Render(rightAlignTail(w, label, value)) + "\n"
}

// rightAlign returns "  label<spaces>value" sized to the panel width.
func rightAlign(w int, label, value string) string {
	return "  " + label + rightAlignTail(w, label, value)
}

// rightAlignTail returns the spacer + value that right-aligns value within
// the panel content width, given a label already printed on the left.
func rightAlignTail(w int, label, value string) string {
	lineW := w - 6 // account for borders, padding and the 2-space indent
	gap := lineW - len([]rune(label)) - len([]rune(value))
	if gap < 1 {
		gap = 1
	}
	return strings.Repeat(" ", gap) + value
}

// renderCheckout draws the shipping form and the order total.
func (m Model) renderCheckout() string {
	w := m.contentWidth()
	var b strings.Builder

	b.WriteString(m.st.panelTitle.Render("💳 Checkout") + "  " +
		m.st.dim.Render("(simulated — no real payment is taken)") + "\n\n")

	labels := []string{"Full name", "Address", "City", "Email"}
	for i := range m.form {
		marker := "  "
		if i == m.formCur {
			marker = m.st.magenta.Render("▶ ")
		}
		b.WriteString(marker + m.st.inputLabel.Render(pad(labels[i], 12)) + "\n")
		box := m.st.inputBox
		if i == m.formCur {
			box = box.BorderForeground(colNeon)
		}
		b.WriteString("   " + box.Width(w-12).Render(m.form[i].View()) + "\n")
	}

	c := &m.store.Cart
	b.WriteString("\n" + m.st.divider.Render(strings.Repeat("─", w-6)) + "\n")
	b.WriteString(m.st.dim.Render("  "+plural(c.Count(), "item")+" · ") +
		m.st.heroTotal.Render("Order total "+model.Dollars(c.Total())) + "\n\n")
	b.WriteString(m.st.dim.Render("  Press ") + m.st.helpKey.Render("Enter") +
		m.st.dim.Render(" on the last field to place your order."))

	return m.st.panel.Width(w - 2).Render(b.String())
}

// renderReceipt draws the post-purchase confirmation.
func (m Model) renderReceipt() string {
	w := m.contentWidth()
	o := m.lastOrder
	var b strings.Builder

	// Celebration confetti rains for the first moments after confirmation.
	if m.celebrate > 0 {
		b.WriteString(m.renderConfetti(w-4, 2) + "\n")
	}

	// The title pulses between bold accent colors while celebrating.
	title := m.st.status.Render("✓ ORDER CONFIRMED")
	if m.celebrate > 0 && m.frame%2 == 0 {
		title = m.st.magenta.Bold(true).Render("✦ ORDER CONFIRMED ✦")
	}
	b.WriteString(title + "\n\n")
	b.WriteString(m.st.text.Render("Thanks, "+o.Shipping.Name+"! Your gear is on the way.") + "\n\n")
	b.WriteString(m.st.dim.Render("Order ID    ") + m.st.accent.Bold(true).Render(o.ID) + "\n")
	b.WriteString(m.st.dim.Render("Items       ") + m.st.text.Render(fmt.Sprintf("%d", o.ItemCount())) + "\n")
	b.WriteString(m.st.dim.Render("Total       ") + m.st.price.Render(o.Total()) + "\n")
	b.WriteString(m.st.dim.Render("Ship to     ") + m.st.text.Render(o.Shipping.Address+", "+o.Shipping.City) + "\n")
	b.WriteString(m.st.dim.Render("ETA         ") + m.st.text.Render(o.ETA.Format("Mon, Jan 2")) + "\n\n")
	b.WriteString(m.st.dim.Render("Press ") + m.st.helpKey.Render("o") +
		m.st.dim.Render(" to track your orders, or ") + m.st.helpKey.Render("s") +
		m.st.dim.Render(" to keep shopping."))

	return m.st.panel.Width(w - 2).BorderForeground(colGreen).Render(b.String())
}

// renderOrders draws the order-history list.
func (m Model) renderOrders() string {
	w := m.contentWidth()
	var b strings.Builder

	if len(m.store.Orders) == 0 {
		body := m.st.panelTitle.Render("No orders yet") + "\n\n" +
			m.st.dim.Render("Your placed orders and tracking will appear here.")
		return m.st.panel.Width(w - 2).Render(body)
	}

	b.WriteString(m.st.panelTitle.Render("📦 Order History & Tracking") + "\n\n")
	header := fmt.Sprintf("  %s %s %s %s %s",
		pad("ORDER", 11), pad("DATE", 14), pad("ITEMS", 7),
		pad("TOTAL", 13), "STATUS")
	b.WriteString(m.st.dim.Render(header) + "\n")

	for i, o := range m.store.Orders {
		cursor := "  "
		if i == m.orderCur {
			cursor = m.st.magenta.Render("▶ ")
		}
		rowText := fmt.Sprintf("%s %s %s %s %s",
			pad(o.ID, 11), pad(o.PlacedAt.Format("Jan 2 15:04"), 14),
			pad(fmt.Sprintf("%d", o.ItemCount()), 7),
			pad(o.Total(), 13), m.statusLabel(o.Status))
		if i == m.orderCur {
			rowText = m.st.rowSel.Render(rowText)
		}
		b.WriteString(cursor + rowText + "\n")
	}
	b.WriteString("\n" + m.st.dim.Render("  Press ") + m.st.helpKey.Render("Enter") +
		m.st.dim.Render(" to view tracking details."))

	return m.st.panel.Width(w - 2).Render(b.String())
}

// statusLabel colorizes an order status for the list view.
func (m Model) statusLabel(s model.OrderStatus) string {
	switch s {
	case model.StatusDelivered:
		return m.st.status.Render("● " + string(s))
	case model.StatusShipped:
		return m.st.accent.Render("● " + string(s))
	case model.StatusProcessing:
		return m.st.rating.Render("● " + string(s))
	default:
		return m.st.magenta.Render("● " + string(s))
	}
}

// renderOrderDetail draws a single order with a tracking timeline.
func (m Model) renderOrderDetail() string {
	w := m.contentWidth()
	o := m.viewing
	var b strings.Builder

	b.WriteString(m.st.panelTitle.Render("Order "+o.ID) + "   " +
		m.st.dim.Render("placed "+o.PlacedAt.Format("Mon Jan 2, 2006 15:04")) + "\n\n")

	// Tracking timeline.
	b.WriteString(m.renderTimeline(o) + "\n\n")

	// Items.
	b.WriteString(m.st.accent.Render("ITEMS") + "\n")
	for _, it := range o.Items {
		b.WriteString(fmt.Sprintf("  %s  %s  %s\n",
			pad(truncate(it.Product.Name, 34), 34),
			m.st.dim.Render(fmt.Sprintf("x%d", it.Quantity)),
			m.st.price.Render(model.Dollars(it.Subtotal()))))
	}

	b.WriteString("\n" + m.st.dim.Render("Ship to  ") +
		m.st.text.Render(o.Shipping.Name+", "+o.Shipping.Address+", "+o.Shipping.City) + "\n")
	b.WriteString(m.st.dim.Render("Total    ") + m.st.heroTotal.Render(o.Total()) + "\n")

	eta := o.ETA.Format("Mon, Jan 2")
	if o.Status == model.StatusDelivered {
		b.WriteString(m.st.status.Render("✓ Delivered") + "\n")
	} else {
		b.WriteString(m.st.dim.Render("ETA      ") + m.st.text.Render(eta) + "\n")
	}

	return m.st.panel.Width(w - 2).Render(b.String())
}

// renderTimeline draws the four-stage fulfillment progress bar.
func (m Model) renderTimeline(o model.Order) string {
	stages := []model.OrderStatus{
		model.StatusPlaced, model.StatusProcessing,
		model.StatusShipped, model.StatusDelivered,
	}
	cur := o.Status.Step()
	if m.timelineFill < cur {
		cur = m.timelineFill // animated reveal up to the true step
	}
	var parts []string
	for i, s := range stages {
		dot := "○"
		style := m.st.dim
		if i <= cur {
			dot = "●"
			style = m.st.status
		}
		parts = append(parts, style.Render(dot+" "+string(s)))
		if i < len(stages)-1 {
			conn := m.st.dim.Render("───")
			if i < cur {
				conn = m.st.status.Render("───")
			}
			parts = append(parts, conn)
		}
	}
	_ = time.Now
	return lipgloss.JoinHorizontal(lipgloss.Center, parts...)
}

// renderFooter draws the contextual key hints and any status flash.
func (m Model) renderFooter() string {
	w := m.contentWidth()
	rule := m.st.divider.Render(strings.Repeat("─", w))

	var hint string
	switch m.screen {
	case screenDashboard:
		hint = m.keys("↑↓ stats", "Enter shop", "1-4 nav", "q quit")
	case screenCatalog:
		if m.searchOn {
			hint = m.keys("type to search", "Enter apply", "Esc cancel")
		} else {
			hint = m.keys("↑↓ move", "Enter details", "a add", "/ search",
				"c category", "s sort", "p price", "i in-stock", "x reset")
		}
	case screenDetail:
		hint = m.keys("◄► qty", "a add to cart", "Esc back")
	case screenCart:
		hint = m.keys("↑↓ move", "◄► qty", "r remove", "x empty", "Enter checkout")
	case screenCheckout:
		hint = m.keys("Tab next", "Enter place order", "Esc back")
	case screenReceipt:
		hint = m.keys("o orders", "s shop")
	case screenOrders:
		hint = m.keys("↑↓ move", "Enter track", "1-4 nav")
	case screenOrderDetail:
		hint = m.keys("Esc back")
	}

	footer := rule + "\n" + hint
	if m.status != "" {
		st := m.st.status
		if m.isErr {
			st = m.st.statusErr
		}
		prefix := "✓ "
		if m.isErr {
			prefix = "✗ "
		}
		footer += "\n" + st.Render(prefix+m.status)
	}
	return footer
}

// renderBoot draws the animated launch splash: a logo that types itself in,
// a filling progress bar, a spinner and rotating boot messages.
func (m Model) renderBoot() string {
	w := m.contentWidth()
	elapsed := m.frame - m.bootStart
	reveal := float64(elapsed) / float64(bootRevealFrames)
	prog := float64(elapsed) / float64(bootHoldFrames)

	logo := "▰▱  G A M E R S T O R E  ▱▰"
	runes := []rune(logo)
	shown := int(reveal * float64(len(runes)))
	if shown > len(runes) {
		shown = len(runes)
	}
	if shown < 0 {
		shown = 0
	}
	caret := ""
	if shown < len(runes) && m.frame%2 == 0 {
		caret = m.st.magenta.Render("▌")
	}
	logoLine := m.st.logo.Render(string(runes[:shown])) +
		m.st.dim.Render(string(runes[shown:])) + caret

	tagline := " "
	if reveal >= 1 {
		tagline = m.st.tagline.Render("gaming rigs & gear, straight from the terminal")
	}

	done, rest := progressBar(prog, 34)
	bar := m.st.dim.Render("[") + m.st.accent.Render(done) +
		m.st.dim.Render(rest) + m.st.dim.Render("]")

	bootMsgs := []string{
		"Spinning up GPUs", "Loading inventory", "Warming the RGB",
		"Calibrating sensors", "Mounting shopping cart",
	}
	status := m.st.magenta.Render(m.spinner()) + " " +
		m.st.dim.Render(bootMsgs[(m.frame/4)%len(bootMsgs)]+"…")
	if prog >= 1 {
		status = m.st.status.Render("✓ Ready") + m.st.dim.Render(" — press any key to enter")
	}

	block := strings.Join([]string{
		"", "", logoLine, "", tagline, "", bar, "", status,
	}, "\n")
	centered := lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(block)
	return verticalPad(m.height, 11) + centered
}

// renderProcessing draws the animated payment step: a checklist whose items
// tick off as the simulated charge proceeds, plus a progress bar.
func (m Model) renderProcessing() string {
	w := m.contentWidth()
	o := m.lastOrder
	p := m.frame - m.payStart

	steps := []struct {
		at    int
		label string
	}{
		{2, "Validating cart"},
		{6, "Authorizing card •••• 4242"},
		{11, "Charging " + o.Total()},
		{16, "Reserving stock"},
		{20, "Booking courier"},
	}

	lines := []string{m.st.panelTitle.Render("💳 Processing payment"), ""}
	for _, s := range steps {
		switch {
		case p >= s.at:
			lines = append(lines, m.st.status.Render("  ✓ ")+m.st.text.Render(s.label))
		case p >= s.at-3:
			lines = append(lines, m.st.magenta.Render("  "+m.spinner()+" ")+
				m.st.dim.Render(s.label+"…"))
		default:
			lines = append(lines, m.st.dim.Render("  ○ "+s.label))
		}
	}
	done, rest := progressBar(float64(p)/float64(payFrames), 34)
	lines = append(lines, "",
		m.st.dim.Render("  [")+m.st.accent.Render(done)+
			m.st.dim.Render(rest)+m.st.dim.Render("]"))

	panel := m.st.panel.Width(w - 2).BorderForeground(colMagenta).
		Render(strings.Join(lines, "\n"))
	centered := lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(panel)
	return verticalPad(m.height, 14) + centered
}

// renderConfetti builds rows of colorful sparkles whose positions drift with
// the frame counter, used to celebrate a confirmed order.
func (m Model) renderConfetti(width, rows int) string {
	if width < 8 {
		width = 8
	}
	palette := []lipgloss.Color{colMagenta, colNeon, colGreen, colYellow, colRed}
	var lines []string
	for r := 0; r < rows; r++ {
		cells := make([]string, width)
		for i := range cells {
			cells[i] = " "
		}
		for c := (m.frame*2 + r) % 4; c < width; c += 4 {
			idx := c + m.frame + r
			g := confettiGlyphs[idx%len(confettiGlyphs)]
			col := palette[idx%len(palette)]
			cells[c] = lipgloss.NewStyle().Foreground(col).Render(g)
		}
		lines = append(lines, strings.Join(cells, ""))
	}
	return strings.Join(lines, "\n")
}

// verticalPad returns newlines to vertically center a block of blockHeight
// rows within a terminal of the given height (no padding when unknown/small).
func verticalPad(height, blockHeight int) string {
	pad := (height - blockHeight) / 2
	if pad <= 0 {
		return ""
	}
	return strings.Repeat("\n", pad)
}

// keys formats a list of "key action" hints into a single dim line.
func (m Model) keys(pairs ...string) string {
	var out []string
	for _, p := range pairs {
		parts := strings.SplitN(p, " ", 2)
		if len(parts) == 2 {
			out = append(out, m.st.helpKey.Render(parts[0])+m.st.help.Render(" "+parts[1]))
		} else {
			out = append(out, m.st.help.Render(p))
		}
	}
	return m.st.help.Render("  ") + strings.Join(out, m.st.dim.Render("  •  "))
}
