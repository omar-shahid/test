// Package catalog provides the in-memory product inventory for GamerStore
// along with helpers for filtering and sorting the catalog.
package catalog

import (
	"sort"
	"strings"

	"gamerstore/internal/model"
)

// SortMode controls the ordering of a product listing.
type SortMode int

const (
	SortFeatured SortMode = iota
	SortPriceAsc
	SortPriceDesc
	SortRating
	SortNameAsc
)

// String returns a short human label for the sort mode.
func (s SortMode) String() string {
	switch s {
	case SortPriceAsc:
		return "Price ↑"
	case SortPriceDesc:
		return "Price ↓"
	case SortRating:
		return "Rating"
	case SortNameAsc:
		return "Name A-Z"
	default:
		return "Featured"
	}
}

// Filter describes the active product filters applied to the catalog.
type Filter struct {
	// Category restricts results to a department. Empty means "all".
	Category model.Category
	// Query is a case-insensitive substring match over name, brand and tags.
	Query string
	// MaxPriceCents caps results by price. Zero means "no cap".
	MaxPriceCents int
	// InStockOnly hides sold-out products when true.
	InStockOnly bool
	Sort        SortMode
}

// Apply returns the products matching the filter, ordered per the sort mode.
func Apply(products []model.Product, f Filter) []model.Product {
	q := strings.ToLower(strings.TrimSpace(f.Query))
	var out []model.Product
	for _, p := range products {
		if f.Category != "" && p.Category != f.Category {
			continue
		}
		if f.MaxPriceCents > 0 && p.PriceCents > f.MaxPriceCents {
			continue
		}
		if f.InStockOnly && !p.InStock() {
			continue
		}
		if q != "" && !matches(p, q) {
			continue
		}
		out = append(out, p)
	}
	sortProducts(out, f.Sort)
	return out
}

// matches reports whether the product satisfies the search query.
func matches(p model.Product, q string) bool {
	if strings.Contains(strings.ToLower(p.Name), q) {
		return true
	}
	if strings.Contains(strings.ToLower(p.Brand), q) {
		return true
	}
	if strings.Contains(strings.ToLower(string(p.Category)), q) {
		return true
	}
	for _, t := range p.Tags {
		if strings.Contains(strings.ToLower(t), q) {
			return true
		}
	}
	return false
}

// sortProducts orders products in place according to mode.
func sortProducts(p []model.Product, mode SortMode) {
	switch mode {
	case SortPriceAsc:
		sort.SliceStable(p, func(i, j int) bool { return p[i].PriceCents < p[j].PriceCents })
	case SortPriceDesc:
		sort.SliceStable(p, func(i, j int) bool { return p[i].PriceCents > p[j].PriceCents })
	case SortRating:
		sort.SliceStable(p, func(i, j int) bool { return p[i].Rating > p[j].Rating })
	case SortNameAsc:
		sort.SliceStable(p, func(i, j int) bool { return p[i].Name < p[j].Name })
	}
}

// Find returns the product with the given ID, or false if not present.
func Find(products []model.Product, id string) (model.Product, bool) {
	for _, p := range products {
		if p.ID == id {
			return p, true
		}
	}
	return model.Product{}, false
}

// Products returns the full GamerStore inventory.
func Products() []model.Product {
	return []model.Product{
		// ---- Gaming PCs ----
		{
			ID: "pc-titan", Name: "Titan X9 Battlestation", Brand: "Vortex",
			Category: model.CategoryPC, PriceCents: 329900, Rating: 4.9, Stock: 7,
			Tags: []string{"rtx4090", "4k", "flagship", "watercooled"},
			Specs: map[string]string{
				"CPU": "Intel Core i9-14900K", "GPU": "NVIDIA RTX 4090 24GB",
				"RAM": "64GB DDR5-6000", "Storage": "4TB NVMe Gen4",
				"Cooling": "360mm AIO Liquid", "PSU": "1000W 80+ Platinum",
			},
			Blurb: "No-compromise 4K flagship. Chews through ray-traced AAA titles at max settings.",
		},
		{
			ID: "pc-raptor", Name: "Raptor RTX Gaming Rig", Brand: "Vortex",
			Category: model.CategoryPC, PriceCents: 184900, Rating: 4.7, Stock: 12,
			Tags: []string{"rtx4070", "1440p", "rgb", "popular"},
			Specs: map[string]string{
				"CPU": "AMD Ryzen 7 7800X3D", "GPU": "NVIDIA RTX 4070 Ti 12GB",
				"RAM": "32GB DDR5-5600", "Storage": "2TB NVMe Gen4",
				"Cooling": "240mm AIO Liquid", "PSU": "850W 80+ Gold",
			},
			Blurb: "The sweet-spot 1440p high-refresh build. Best-seller for a reason.",
		},
		{
			ID: "pc-falcon", Name: "Falcon Starter Build", Brand: "Nexus",
			Category: model.CategoryPC, PriceCents: 99900, Rating: 4.5, Stock: 20,
			Tags: []string{"rtx4060", "1080p", "budget", "value"},
			Specs: map[string]string{
				"CPU": "AMD Ryzen 5 7600", "GPU": "NVIDIA RTX 4060 8GB",
				"RAM": "16GB DDR5-5200", "Storage": "1TB NVMe Gen4",
				"Cooling": "Air Tower Cooler", "PSU": "650W 80+ Bronze",
			},
			Blurb: "Smooth 1080p esports performance without breaking the bank.",
		},
		{
			ID: "pc-itx", Name: "Nano ITX Cube", Brand: "Nexus",
			Category: model.CategoryPC, PriceCents: 159900, Rating: 4.6, Stock: 0,
			Tags: []string{"sff", "rtx4070", "compact", "lan"},
			Specs: map[string]string{
				"CPU": "Intel Core i5-14600K", "GPU": "NVIDIA RTX 4070 12GB",
				"RAM": "32GB DDR5-6000", "Storage": "2TB NVMe Gen4",
				"Cooling": "240mm AIO Liquid", "PSU": "750W SFX Gold",
			},
			Blurb: "Full-power gaming in a backpack-friendly small-form-factor case.",
		},

		// ---- Graphics Cards ----
		{
			ID: "gpu-4090", Name: "GeForce RTX 4090 Founders", Brand: "NVIDIA",
			Category: model.CategoryGPU, PriceCents: 159900, Rating: 4.9, Stock: 5,
			Tags: []string{"24gb", "4k", "flagship"},
			Specs: map[string]string{
				"Memory": "24GB GDDR6X", "Boost Clock": "2.52 GHz",
				"TDP": "450W", "Ports": "3x DP 1.4a, 1x HDMI 2.1",
			},
			Blurb: "The undisputed king of consumer graphics. 4K144 ready.",
		},
		{
			ID: "gpu-4070ti", Name: "RTX 4070 Ti SUPER OC", Brand: "ASUS ROG",
			Category: model.CategoryGPU, PriceCents: 84900, Rating: 4.7, Stock: 14,
			Tags: []string{"16gb", "1440p", "rgb"},
			Specs: map[string]string{
				"Memory": "16GB GDDR6X", "Boost Clock": "2.67 GHz",
				"TDP": "285W", "Ports": "3x DP 1.4a, 2x HDMI 2.1",
			},
			Blurb: "Triple-fan factory-overclocked card built for high-refresh 1440p.",
		},
		{
			ID: "gpu-7800xt", Name: "Radeon RX 7800 XT", Brand: "AMD",
			Category: model.CategoryGPU, PriceCents: 49900, Rating: 4.6, Stock: 18,
			Tags: []string{"16gb", "1440p", "value"},
			Specs: map[string]string{
				"Memory": "16GB GDDR6", "Boost Clock": "2.43 GHz",
				"TDP": "263W", "Ports": "2x DP 2.1, 1x HDMI 2.1",
			},
			Blurb: "Rasterization value champion with a generous 16GB framebuffer.",
		},

		// ---- Keyboards ----
		{
			ID: "kb-tkl", Name: "Apex Pro TKL Wireless", Brand: "SteelSeries",
			Category: model.CategoryKeyboard, PriceCents: 18900, Rating: 4.8, Stock: 30,
			Tags: []string{"mechanical", "hall-effect", "wireless", "tkl"},
			Specs: map[string]string{
				"Switches": "Adjustable Hall-Effect", "Layout": "Tenkeyless",
				"Connection": "2.4GHz / BT / USB-C", "Battery": "40h RGB on",
			},
			Blurb: "Per-key adjustable actuation with rapid-trigger for twitch shooters.",
		},
		{
			ID: "kb-65", Name: "Vortex65 Hot-Swap", Brand: "Vortex",
			Category: model.CategoryKeyboard, PriceCents: 12900, Rating: 4.7, Stock: 25,
			Tags: []string{"mechanical", "hotswap", "65", "rgb", "popular"},
			Specs: map[string]string{
				"Switches": "Gateron Yellow (hot-swap)", "Layout": "65%",
				"Connection": "USB-C", "Build": "Gasket-mounted aluminum",
			},
			Blurb: "Thocky gasket-mounted 65% board you can re-switch without soldering.",
		},
		{
			ID: "kb-full", Name: "Command Full-Size RGB", Brand: "Nexus",
			Category: model.CategoryKeyboard, PriceCents: 7900, Rating: 4.3, Stock: 40,
			Tags: []string{"mechanical", "fullsize", "budget"},
			Specs: map[string]string{
				"Switches": "Nexus Red Linear", "Layout": "Full-size 104-key",
				"Connection": "USB-A", "Keycaps": "Double-shot PBT",
			},
			Blurb: "Dependable full-size daily driver with durable PBT keycaps.",
		},

		// ---- Mice ----
		{
			ID: "mouse-viper", Name: "Viper V3 Pro Wireless", Brand: "Razer",
			Category: model.CategoryMouse, PriceCents: 15900, Rating: 4.9, Stock: 22,
			Tags: []string{"wireless", "lightweight", "esports", "popular"},
			Specs: map[string]string{
				"Sensor": "35K DPI Optical", "Weight": "54g",
				"Polling": "8000Hz", "Battery": "95h",
			},
			Blurb: "Featherweight 54g esports mouse with an 8KHz wireless dongle.",
		},
		{
			ID: "mouse-superlight", Name: "GX Superlight 2", Brand: "Logitech",
			Category: model.CategoryMouse, PriceCents: 15900, Rating: 4.8, Stock: 19,
			Tags: []string{"wireless", "lightweight", "esports"},
			Specs: map[string]string{
				"Sensor": "32K DPI HERO 2", "Weight": "60g",
				"Polling": "4000Hz", "Battery": "95h",
			},
			Blurb: "The pro-circuit staple, now lighter and faster than ever.",
		},
		{
			ID: "mouse-budget", Name: "Nexus Glide Wired", Brand: "Nexus",
			Category: model.CategoryMouse, PriceCents: 3900, Rating: 4.2, Stock: 50,
			Tags: []string{"wired", "budget", "value"},
			Specs: map[string]string{
				"Sensor": "16K DPI Optical", "Weight": "68g",
				"Polling": "1000Hz", "Cable": "Paracord",
			},
			Blurb: "Honest, accurate, and cheap. A flawless first gaming mouse.",
		},

		// ---- Monitors ----
		{
			ID: "mon-oled", Name: "27\" OLED 240Hz QHD", Brand: "LG UltraGear",
			Category: model.CategoryMonitor, PriceCents: 79900, Rating: 4.9, Stock: 9,
			Tags: []string{"oled", "240hz", "1440p", "flagship"},
			Specs: map[string]string{
				"Panel": "27\" OLED", "Resolution": "2560x1440",
				"Refresh": "240Hz", "Response": "0.03ms GtG",
			},
			Blurb: "Infinite-contrast OLED with insane motion clarity for competitive play.",
		},
		{
			ID: "mon-4k", Name: "32\" 4K 160Hz IPS", Brand: "Vortex",
			Category: model.CategoryMonitor, PriceCents: 59900, Rating: 4.6, Stock: 11,
			Tags: []string{"4k", "160hz", "ips", "hdr"},
			Specs: map[string]string{
				"Panel": "32\" IPS", "Resolution": "3840x2160",
				"Refresh": "160Hz", "HDR": "DisplayHDR 600",
			},
			Blurb: "Big, sharp, and fast — a do-it-all 4K panel for games and work.",
		},
		{
			ID: "mon-1080", Name: "24\" 180Hz Esports", Brand: "Nexus",
			Category: model.CategoryMonitor, PriceCents: 16900, Rating: 4.4, Stock: 28,
			Tags: []string{"1080p", "180hz", "budget", "esports"},
			Specs: map[string]string{
				"Panel": "24\" Fast IPS", "Resolution": "1920x1080",
				"Refresh": "180Hz", "Response": "1ms GtG",
			},
			Blurb: "The classic competitive 24-inch, now at a buttery 180Hz.",
		},

		// ---- Headsets ----
		{
			ID: "hs-nova", Name: "Arctis Nova Pro Wireless", Brand: "SteelSeries",
			Category: model.CategoryHeadset, PriceCents: 34900, Rating: 4.8, Stock: 15,
			Tags: []string{"wireless", "anc", "flagship"},
			Specs: map[string]string{
				"Drivers": "40mm Neodymium", "Connection": "2.4GHz + BT",
				"Mic": "Retractable ClearCast", "Extra": "Hot-swap dual battery",
			},
			Blurb: "Audiophile-grade wireless with active noise cancelling and a swap battery.",
		},
		{
			ID: "hs-cloud", Name: "Cloud III Wired", Brand: "HyperX",
			Category: model.CategoryHeadset, PriceCents: 9900, Rating: 4.6, Stock: 33,
			Tags: []string{"wired", "comfort", "value", "popular"},
			Specs: map[string]string{
				"Drivers": "53mm Angled", "Connection": "USB-C / 3.5mm",
				"Mic": "Detachable", "Extra": "Memory-foam earcups",
			},
			Blurb: "Legendary all-day comfort and clear comms at a fair price.",
		},

		// ---- Chairs ----
		{
			ID: "chair-titan", Name: "Titan Evo Gaming Chair", Brand: "Secretlab",
			Category: model.CategoryChair, PriceCents: 54900, Rating: 4.7, Stock: 8,
			Tags: []string{"ergonomic", "lumbar", "premium"},
			Specs: map[string]string{
				"Material": "NEO Hybrid Leatherette", "Recline": "165°",
				"Lumbar": "4-way adaptive", "Max Load": "130kg",
			},
			Blurb: "Magnetic head pillow and adaptive lumbar for those 12-hour raids.",
		},
		{
			ID: "chair-mesh", Name: "AirFlow Mesh Chair", Brand: "Nexus",
			Category: model.CategoryChair, PriceCents: 24900, Rating: 4.3, Stock: 16,
			Tags: []string{"mesh", "breathable", "value"},
			Specs: map[string]string{
				"Material": "Breathable Mesh", "Recline": "135°",
				"Lumbar": "Adjustable", "Max Load": "120kg",
			},
			Blurb: "Stays cool under pressure with a fully breathable mesh back.",
		},
	}
}
