package duets_test

import (
	"math"
	"testing"

	"github.com/leraniode/glitter/duets"
	"github.com/leraniode/glitter/palettes"
	"github.com/leraniode/wondertone/duet"
)

func TestCount(t *testing.T) {
	if n := len(duets.All()); n != 9 {
		t.Fatalf("expected 9 duets (org + 8 product), got %d", n)
	}
	if n := len(duets.Products()); n != 8 {
		t.Fatalf("expected 8 product duets, got %d", n)
	}
}

func TestOrgDuetIsPinkAndViolet(t *testing.T) {
	p := duets.Paragon
	if p.Lead().Hue() != 342 || p.Trail().Hue() != 304 {
		t.Errorf("org duet should be pink (342) leading violet (304), got %.0f / %.0f",
			p.Lead().Hue(), p.Trail().Hue())
	}
}

// Every product tone leads exactly one duet, in ProductTones order.
func TestEveryProductToneLeadsOneDuet(t *testing.T) {
	prods := duets.Products()
	for i, pt := range palettes.ProductTones {
		if got := prods[i].Lead().Hue(); got != pt.Hue() {
			t.Errorf("product duet %d (%s) led by %.0f, want ProductTones[%d] %.0f",
				i, prods[i].Name(), got, i, pt.Hue())
		}
	}
}

// Every duet is a ring neighbour pair: its gap is one arc step (38° on the
// spectrum, 33° through the red to green stretch).
func TestEveryDuetIsARingNeighbourPair(t *testing.T) {
	for _, d := range duets.All() {
		g := math.Abs(d.Gap())
		if math.Abs(g-38) > 1e-9 && math.Abs(g-33) > 1e-9 {
			t.Errorf("%s: gap %.1f° is not a single arc step", d.Name(), g)
		}
		if !d.Validate().OK() {
			t.Errorf("%s: %s", d.Name(), d.Validate())
		}
	}
}

// Products pair toward the org duet: every trail is the ring neighbour on
// the side with the shorter path to the org pair's midpoint (323°).
func TestProductsPairTowardTheOrg(t *testing.T) {
	const orgMid = 323.0
	for _, d := range duets.Products() {
		leadToOrg := duet.HueGap(d.Lead().Hue(), orgMid)
		if (leadToOrg > 0) != (d.Gap() > 0) {
			t.Errorf("%s: trail steps away from the org pair (gap %+.0f°, org is %+.0f° away)",
				d.Name(), d.Gap(), leadToOrg)
		}
	}
}

// The ring has ten edges; nine duets cover nine of them. The one left out
// is moss to green.
func TestOnlyMossGreenEdgeIsUnused(t *testing.T) {
	ring := []float64{190, 228, 266, 304, 342, 20, 53, 86, 119, 152}
	used := map[[2]float64]bool{}
	for _, d := range duets.All() {
		a, b := d.Lead().Hue(), d.Trail().Hue()
		used[[2]float64{math.Min(a, b), math.Max(a, b)}] = true
	}
	var unused [][2]float64
	for i := range ring {
		a, b := ring[i], ring[(i+1)%len(ring)]
		if !used[[2]float64{math.Min(a, b), math.Max(a, b)}] {
			unused = append(unused, [2]float64{a, b})
		}
	}
	if len(unused) != 1 || unused[0] != [2]float64{119, 152} {
		t.Errorf("expected only the moss-green edge (119, 152) unused, got %v", unused)
	}
}

func TestLookups(t *testing.T) {
	if d, ok := duets.ByName("tide"); !ok || d.Name() != "tide" {
		t.Error("ByName(tide) failed")
	}
	if _, ok := duets.ByName("nope"); ok {
		t.Error("ByName(nope) should miss")
	}
	if d, ok := duets.ByLead(palettes.ProductTones[0]); !ok || d.Name() != "ember" {
		t.Error("ByLead(red) should be ember")
	}
}

func TestAllReturnsCopy(t *testing.T) {
	a := duets.All()
	a[0] = a[1]
	if duets.All()[0].Name() != "paragon" {
		t.Error("All must not expose the registry slice")
	}
}

func TestDuetsClearTheNeutralPage(t *testing.T) {
	page := palettes.Leraniode.MustGet("neutral.page")
	for _, d := range duets.All() {
		if !d.ReadableOn(page, "AA") {
			l, tr := d.ContrastOn(page)
			t.Errorf("%s fails AA on neutral.page (lead %.2f, trail %.2f)", d.Name(), l, tr)
		}
	}
}
