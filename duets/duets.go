// Package duets holds Leraniode's official duets: pairs of neighbouring arc
// tones that belong together.
//
// The arc is a ring of ten tones spaced round the hue circle, all at Vibrancy
// 92 and Light 64, except amber, olive, and moss, which are lighter:
//
//	cyan 190 · blue 228 · indigo 266 · violet 304 · pink 342
//	red 20 · amber 53 · olive 86 · moss 119 · green 152 · (back to cyan)
//
// A duet is a lead tone plus the one neighbour it is paired with. The org
// duet is violet and pink. Every product tone leads exactly one duet, and its
// trail is the neighbour on the side nearest the org pair, so the pairing
// points inward from both directions and meets at the far side of the ring.
// That leaves one ring edge, moss to green, that no duet uses.
//
//	import "github.com/leraniode/glitter/duets"
//
//	d := duets.Tide
//	d.Lead().Hex()
//	d.Gradient(5)
//
// The names are working names. Nothing in this package depends on any
// design system: the tones come from this module and the duet type comes
// from wondertone.
package duets

import (
	"github.com/leraniode/glitter/palettes"
	"github.com/leraniode/glitter/tones"
	"github.com/leraniode/wondertone/duet"
	"github.com/leraniode/wondertone/tone"
)

var registry []duet.Duet

func register(d duet.Duet) duet.Duet {
	registry = append(registry, d)
	return d
}

func arc(name string) tone.Tone { return palettes.Spectrum.MustGet(name) }

// The arc tones the duets are built from.
var (
	cyan   = arc("spectrum.cyan")
	blue   = arc("spectrum.blue")
	indigo = arc("spectrum.indigo")
	violet = arc("spectrum.violet")
	pink   = arc("spectrum.pink")
)

// Paragon is the org duet: pink leading violet. It belongs to the products
// that relate directly to Leraniode.
var Paragon = register(duet.Must(pink, violet, duet.Named("paragon")))

// The product duets. Each is led by one of palettes.ProductTones.

// Ember is red leading pink.
var Ember = register(duet.Must(tones.Red, pink, duet.Named("ember")))

// Kiln is amber leading red.
var Kiln = register(duet.Must(tones.Amber, tones.Red, duet.Named("kiln")))

// Grove is olive leading amber.
var Grove = register(duet.Must(tones.Olive, tones.Amber, duet.Named("grove")))

// Moor is moss leading olive.
var Moor = register(duet.Must(tones.Moss, tones.Olive, duet.Named("moor")))

// Glade is green leading cyan.
var Glade = register(duet.Must(tones.Green, cyan, duet.Named("glade")))

// Tide is cyan leading blue.
var Tide = register(duet.Must(cyan, blue, duet.Named("tide")))

// Current is blue leading indigo.
var Current = register(duet.Must(blue, indigo, duet.Named("current")))

// Nocturne is indigo leading violet.
var Nocturne = register(duet.Must(indigo, violet, duet.Named("nocturne")))

// All returns every duet in registration order: the org duet first, then the
// eight product duets.
func All() []duet.Duet {
	out := make([]duet.Duet, len(registry))
	copy(out, registry)
	return out
}

// Products returns the eight product duets, in the order of
// palettes.ProductTones.
func Products() []duet.Duet {
	return All()[1:]
}

// ByName returns the duet with the given name.
func ByName(name string) (duet.Duet, bool) {
	for _, d := range registry {
		if d.Name() == name {
			return d, true
		}
	}
	return duet.Duet{}, false
}

// ByLead returns the duet led by the given tone, matched on hue.
func ByLead(t tone.Tone) (duet.Duet, bool) {
	for _, d := range registry {
		if d.Lead().Hue() == t.Hue() {
			return d, true
		}
	}
	return duet.Duet{}, false
}
