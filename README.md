# 🎮 GamerStore — a terminal e-commerce store

A fully terminal-based e-commerce store for **gaming PCs and peripherals**,
built in Go with a rich text-UI ([Bubble Tea](https://github.com/charmbracelet/bubbletea)
+ [Lipgloss](https://github.com/charmbracelet/lipgloss)). Browse a catalog of
rigs, GPUs, keyboards, mice, monitors, headsets and chairs, filter and sort,
manage a cart, run a **simulated checkout**, and **track your orders** — all
without leaving your terminal.

```
▰▱ GAMERSTORE // gaming rigs & gear, straight from the terminal
 1 Dashboard    2 Shop    3 Cart (2)    4 Orders
────────────────────────────────────────────────────────────────
  PRODUCT                        BRAND         CATEGORY      RATING   PRICE
▶ Titan X9 Battlestation         Vortex        Gaming PCs    ★ 4.9    $3,299.00
  Raptor RTX Gaming Rig          Vortex        Gaming PCs    ★ 4.7    $1,849.00
  GeForce RTX 4090 Founders      NVIDIA        Graphics ...  ★ 4.9    $1,599.00
```

## Features

- **Product catalog** — 22 products across 7 departments, each with a full
  spec sheet, rating, stock level and tags.
- **Filtering & sorting** — filter by category, max price, and in-stock-only;
  sort by featured / price / rating / name; live fuzzy **search** (`/`).
- **Shopping cart** — add from the list or detail page, adjust quantities,
  remove lines, with automatic subtotal, **shipping** (free over $999),
  **tax** and grand total.
- **Simulated checkout** — a shipping form with validation; no real payment is
  taken.
- **Order tracking & dashboard** — every order is saved to disk and shown with
  a live fulfillment timeline (Placed → Processing → Shipped → Delivered) that
  advances over time. The dashboard summarizes cart, open orders and top gear.
- **Persistence** — cart and order history survive between runs.

## Run it

```bash
go run .
# or build a binary
go build -o gamerstore . && ./gamerstore
```

> Requires Go 1.24+. Best viewed in a terminal at least 80 columns wide with
> truecolor support.

## Keyboard shortcuts

| Context   | Keys                                                                 |
|-----------|----------------------------------------------------------------------|
| Global    | `1`-`4` switch tabs · `q` / `Ctrl+C` quit                            |
| Shop      | `↑↓`/`jk` move · `Enter` details · `a` add · `/` search             |
|           | `c` category · `s` sort · `p` price cap · `i` in-stock · `x` reset  |
| Detail    | `◄ ►` / `+ -` change quantity · `a` add to cart · `Esc` back        |
| Cart      | `↑↓` move · `◄ ►` quantity · `r` remove · `x` empty · `Enter` checkout |
| Checkout  | `Tab` next field · `Enter` place order · `Esc` back                 |
| Orders    | `↑↓` move · `Enter` view tracking                                    |

## Project layout

```
main.go                  program entry point
internal/model/          domain types: Product, Cart, Order, money helpers
internal/catalog/        product inventory + filtering/sorting
internal/state/          persistent cart + orders (JSON on disk)
internal/ui/             Bubble Tea model, update logic, views and styles
```

State is persisted to `$XDG_CONFIG_HOME/gamerstore/store.json` (override with
the `GAMERSTORE_DATA` environment variable).

## Tests

```bash
go test ./...
```

Covers money formatting, cart math, catalog filtering/sorting, checkout &
persistence, and a full browse → add → checkout UI flow driven through the
Bubble Tea model.
