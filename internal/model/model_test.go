package model

import "testing"

func sampleProduct(stock int) Product {
	return Product{ID: "x", Name: "Test", PriceCents: 1000, Stock: stock}
}

func TestDollars(t *testing.T) {
	cases := map[int]string{
		0:        "$0.00",
		5:        "$0.05",
		199:      "$1.99",
		100000:   "$1,000.00",
		329900:   "$3,299.00",
		-1500:    "-$15.00",
		12345678: "$123,456.78",
	}
	for cents, want := range cases {
		if got := Dollars(cents); got != want {
			t.Errorf("Dollars(%d) = %q, want %q", cents, got, want)
		}
	}
}

func TestCartAddMergesAndClampsToStock(t *testing.T) {
	c := &Cart{}
	p := sampleProduct(3)
	c.Add(p, 2)
	c.Add(p, 5) // 2+5=7 but stock is 3 -> clamp to 3
	if len(c.Items) != 1 {
		t.Fatalf("expected 1 line, got %d", len(c.Items))
	}
	if c.Items[0].Quantity != 3 {
		t.Errorf("quantity = %d, want 3 (clamped)", c.Items[0].Quantity)
	}
}

func TestCartSetQuantityZeroRemoves(t *testing.T) {
	c := &Cart{}
	c.Add(sampleProduct(10), 4)
	c.SetQuantity(0, 0)
	if len(c.Items) != 0 {
		t.Errorf("expected line removed, got %d lines", len(c.Items))
	}
}

func TestCartTotals(t *testing.T) {
	c := &Cart{}
	c.Add(Product{ID: "a", PriceCents: 5000, Stock: 10}, 2) // 10000
	if c.Subtotal() != 10000 {
		t.Errorf("subtotal = %d, want 10000", c.Subtotal())
	}
	// Under free-ship threshold -> shipping fee applies.
	if c.ShippingCents() != 1499 {
		t.Errorf("shipping = %d, want 1499", c.ShippingCents())
	}
	if c.TaxCents() != 800 {
		t.Errorf("tax = %d, want 800", c.TaxCents())
	}
	if c.Total() != 10000+1499+800 {
		t.Errorf("total = %d, want %d", c.Total(), 10000+1499+800)
	}
}

func TestFreeShippingOverThreshold(t *testing.T) {
	c := &Cart{}
	c.Add(Product{ID: "big", PriceCents: 99900, Stock: 5}, 1)
	if c.ShippingCents() != 0 {
		t.Errorf("expected free shipping at threshold, got %d", c.ShippingCents())
	}
}

func TestOrderStatusStep(t *testing.T) {
	if StatusPlaced.Step() != 0 || StatusDelivered.Step() != 3 {
		t.Errorf("unexpected status steps")
	}
}
