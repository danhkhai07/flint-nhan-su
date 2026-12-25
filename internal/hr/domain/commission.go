package domain

import (
	"slices"

	"flintsoftware.vn/flint-nhan-su/internal/kernel"
)

// Basis is the figure a commission is worked out from.
type Basis string

const (
	Revenue Basis = "revenue" // of the goods they sold, without tax
	Margin  Basis = "margin"  // what is left of it after the cost of the goods
	Labour  Basis = "labour"  // of the work they did on vehicles
	Advised Basis = "advised" // of the jobs they received
	Typed   Basis = "typed"   // written down by hand each month
)

var Bases = []Basis{Revenue, Margin, Labour, Advised, Typed}

// Tier says which share is paid from a figure on.
type Tier struct {
	From int64   `json:"from"`
	Pct  float64 `json:"pct"`
}

// Rule is one line of a plan. Stepwise pays each part of the figure at its own share; otherwise the share that is
// reached counts for the whole figure.
type Rule struct {
	Label    string `json:"label"`
	Basis    Basis  `json:"basis"`
	Stepwise bool   `json:"stepwise"`
	Tiers    []Tier `json:"tiers"`
}

// Plan is an agreement about commission that several people can share.
type Plan struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Rules  []Rule `json:"rules"`
	Active bool   `json:"active"`
}

// Check puts the tiers in order and refuses a rule that cannot be worked out.
func (r *Rule) Check() error {
	slices.SortFunc(r.Tiers, func(a, b Tier) int { return int(min(1, max(-1, a.From-b.From))) })
	if len(r.Tiers) == 0 {
		return kernel.Invalid("Mỗi cách tính hoa hồng cần ít nhất một mức.")
	}
	for i, t := range r.Tiers {
		if t.From < 0 || !(t.Pct >= 0 && t.Pct <= 100) {
			return kernel.Invalid("Mức hoa hồng từ 0 đến 100%%.")
		}
		if i > 0 && t.From == r.Tiers[i-1].From {
			return kernel.Invalid("Hai mức hoa hồng trùng mốc %s.", kernel.FormatVN(float64(t.From)))
		}
	}
	return nil
}

// Pay is the commission on a figure. pct is the share that was reached. A figure below zero, when more came back than
// was sold, takes back commission at the lowest share.
func (r Rule) Pay(figure int64) (amount int64, pct float64) {
	if len(r.Tiers) == 0 || figure == 0 {
		return 0, 0
	}
	if figure < 0 {
		if first := r.Tiers[0]; first.From == 0 {
			return kernel.Round(float64(figure) * first.Pct / 100), first.Pct
		}
		return 0, 0
	}
	sum := 0.0
	for i, t := range r.Tiers {
		if figure < t.From {
			break
		}
		pct = t.Pct
		part := figure - t.From
		if i+1 < len(r.Tiers) {
			part = min(figure, r.Tiers[i+1].From) - t.From
		}
		sum += float64(part) * t.Pct / 100
	}
	if !r.Stepwise {
		sum = float64(figure) * pct / 100
	}
	return kernel.Round(sum), pct
}

// Next is the tier above the figure, or nil at the top.
func (r Rule) Next(figure int64) *Tier {
	for i, t := range r.Tiers {
		if t.From > figure {
			return &r.Tiers[i]
		}
	}
	return nil
}

// Earned is what one rule comes to in a month.
type Earned struct {
	Label  string  `json:"label"`
	Basis  Basis   `json:"basis"`
	Figure int64   `json:"figure"`
	Pct    float64 `json:"pct"`
	Amount int64   `json:"amount"`
	Next   *Tier   `json:"next"`
}

// Earn works out a plan.
func (p Plan) Earn(figure func(Basis) int64) (out []Earned, total int64) {
	out = []Earned{}
	for _, r := range p.Rules {
		n := figure(r.Basis)
		amount, pct := r.Pay(n)
		out = append(out, Earned{r.Label, r.Basis, n, pct, amount, r.Next(n)})
		total += amount
	}
	return out, total
}
