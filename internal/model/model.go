// Package model defines the core domain types for the GamerStore terminal
// e-commerce application: products, the shopping cart, and customer orders.
package model

import (
	"fmt"
	"time"
)

// Category groups products into shoppable departments.
type Category string

const (
	CategoryPC       Category = "Gaming PCs"
	CategoryGPU      Category = "Graphics Cards"
	CategoryKeyboard Category = "Keyboards"
	CategoryMouse    Category = "Mice"
	CategoryMonitor  Category = "Monitors"
	CategoryHeadset  Category = "Headsets"
	CategoryChair    Category = "Chairs"
)

// Categories is the canonical ordered list of departments used by filters.
var Categories = []Category{
	CategoryPC,
	CategoryGPU,
	CategoryKeyboard,
	CategoryMouse,
	CategoryMonitor,
	CategoryHeadset,
	CategoryChair,
}

// Product is a single item available for purchase.
type Product struct {
	ID       string
	Name     string
	Brand    string
	Category Category
	// PriceCents is the price in whole cents to avoid float rounding errors.
	PriceCents int
	Rating     float64 // 0.0 - 5.0
	Stock      int
	Tags       []string
	Specs      map[string]string
	Blurb      string
}

// Price returns the product price formatted as a dollar string.
func (p Product) Price() string { return Dollars(p.PriceCents) }

// InStock reports whether any units remain available.
func (p Product) InStock() bool { return p.Stock > 0 }

// CartItem couples a product with the quantity the shopper wants.
type CartItem struct {
	Product  Product
	Quantity int
}

// Subtotal returns the line total in cents (price * quantity).
func (c CartItem) Subtotal() int { return c.Product.PriceCents * c.Quantity }

// Cart holds the shopper's pending selections.
type Cart struct {
	Items []CartItem `json:"items"`
}

// Add places n units of a product into the cart, merging with an existing
// line for the same product when present. Quantity is clamped to stock.
func (c *Cart) Add(p Product, n int) {
	for i := range c.Items {
		if c.Items[i].Product.ID == p.ID {
			c.Items[i].Quantity += n
			if c.Items[i].Quantity > p.Stock {
				c.Items[i].Quantity = p.Stock
			}
			return
		}
	}
	if n > p.Stock {
		n = p.Stock
	}
	c.Items = append(c.Items, CartItem{Product: p, Quantity: n})
}

// SetQuantity updates the quantity for the line at index i. A quantity of
// zero or below removes the line entirely.
func (c *Cart) SetQuantity(i, n int) {
	if i < 0 || i >= len(c.Items) {
		return
	}
	if n <= 0 {
		c.Remove(i)
		return
	}
	if n > c.Items[i].Product.Stock {
		n = c.Items[i].Product.Stock
	}
	c.Items[i].Quantity = n
}

// Remove deletes the line at index i.
func (c *Cart) Remove(i int) {
	if i < 0 || i >= len(c.Items) {
		return
	}
	c.Items = append(c.Items[:i], c.Items[i+1:]...)
}

// Clear empties the cart.
func (c *Cart) Clear() { c.Items = nil }

// Count returns the total number of units across all lines.
func (c *Cart) Count() int {
	n := 0
	for _, it := range c.Items {
		n += it.Quantity
	}
	return n
}

// Subtotal returns the pre-shipping, pre-tax total in cents.
func (c *Cart) Subtotal() int {
	total := 0
	for _, it := range c.Items {
		total += it.Subtotal()
	}
	return total
}

// ShippingCents returns the shipping fee. Orders over $999 ship free.
func (c *Cart) ShippingCents() int {
	if c.Subtotal() == 0 || c.Subtotal() >= 99900 {
		return 0
	}
	return 1499
}

// TaxCents returns estimated sales tax (8%) on the subtotal.
func (c *Cart) TaxCents() int { return c.Subtotal() * 8 / 100 }

// Total returns the grand total in cents (subtotal + shipping + tax).
func (c *Cart) Total() int {
	return c.Subtotal() + c.ShippingCents() + c.TaxCents()
}

// OrderStatus tracks an order through fulfillment.
type OrderStatus string

const (
	StatusPlaced     OrderStatus = "Placed"
	StatusProcessing OrderStatus = "Processing"
	StatusShipped    OrderStatus = "Shipped"
	StatusDelivered  OrderStatus = "Delivered"
)

// statusOrder gives each status a position on the fulfillment timeline.
var statusOrder = map[OrderStatus]int{
	StatusPlaced:     0,
	StatusProcessing: 1,
	StatusShipped:    2,
	StatusDelivered:  3,
}

// Step returns the zero-based position of the status on the timeline.
func (s OrderStatus) Step() int { return statusOrder[s] }

// ShippingInfo captures where an order is sent.
type ShippingInfo struct {
	Name    string `json:"name"`
	Address string `json:"address"`
	City    string `json:"city"`
	Email   string `json:"email"`
}

// Order is a completed (fake) purchase, persisted for tracking.
type Order struct {
	ID         string       `json:"id"`
	Items      []CartItem   `json:"items"`
	Shipping   ShippingInfo `json:"shipping"`
	TotalCents int          `json:"total_cents"`
	Status     OrderStatus  `json:"status"`
	PlacedAt   time.Time    `json:"placed_at"`
	ETA        time.Time    `json:"eta"`
}

// Total returns the order grand total formatted as dollars.
func (o Order) Total() string { return Dollars(o.TotalCents) }

// ItemCount returns the total units in the order.
func (o Order) ItemCount() int {
	n := 0
	for _, it := range o.Items {
		n += it.Quantity
	}
	return n
}

// Dollars formats a cent amount as a "$1,234.56" string.
func Dollars(cents int) string {
	neg := cents < 0
	if neg {
		cents = -cents
	}
	dollars := cents / 100
	rem := cents % 100

	// Insert thousands separators into the dollar portion.
	s := fmt.Sprintf("%d", dollars)
	var out []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, c)
	}
	sign := ""
	if neg {
		sign = "-"
	}
	return fmt.Sprintf("%s$%s.%02d", sign, string(out), rem)
}
