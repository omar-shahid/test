package catalog

import (
	"testing"

	"gamerstore/internal/model"
)

func TestProductsHaveValidData(t *testing.T) {
	ps := Products()
	if len(ps) < 10 {
		t.Fatalf("expected a populated catalog, got %d", len(ps))
	}
	ids := map[string]bool{}
	for _, p := range ps {
		if p.ID == "" || p.Name == "" {
			t.Errorf("product missing id/name: %+v", p)
		}
		if ids[p.ID] {
			t.Errorf("duplicate product id: %s", p.ID)
		}
		ids[p.ID] = true
		if p.PriceCents <= 0 {
			t.Errorf("%s has non-positive price", p.ID)
		}
	}
}

func TestFilterByCategory(t *testing.T) {
	ps := Products()
	out := Apply(ps, Filter{Category: model.CategoryGPU})
	if len(out) == 0 {
		t.Fatal("expected GPU results")
	}
	for _, p := range out {
		if p.Category != model.CategoryGPU {
			t.Errorf("got non-GPU product %s", p.ID)
		}
	}
}

func TestFilterQueryAndPriceCap(t *testing.T) {
	ps := Products()
	out := Apply(ps, Filter{Query: "wireless"})
	if len(out) == 0 {
		t.Error("expected matches for 'wireless'")
	}

	capped := Apply(ps, Filter{MaxPriceCents: 10000})
	for _, p := range capped {
		if p.PriceCents > 10000 {
			t.Errorf("%s exceeds price cap", p.ID)
		}
	}
}

func TestFilterInStockOnly(t *testing.T) {
	ps := Products()
	out := Apply(ps, Filter{InStockOnly: true})
	for _, p := range out {
		if !p.InStock() {
			t.Errorf("%s is out of stock but was included", p.ID)
		}
	}
}

func TestSortPriceAsc(t *testing.T) {
	ps := Products()
	out := Apply(ps, Filter{Sort: SortPriceAsc})
	for i := 1; i < len(out); i++ {
		if out[i-1].PriceCents > out[i].PriceCents {
			t.Fatalf("not sorted ascending at %d", i)
		}
	}
}

func TestFindByID(t *testing.T) {
	ps := Products()
	if _, ok := Find(ps, "gpu-4090"); !ok {
		t.Error("expected to find gpu-4090")
	}
	if _, ok := Find(ps, "nope"); ok {
		t.Error("did not expect to find missing id")
	}
}
