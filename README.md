<p align="center">
    <img width="1024" src="https://raw.githubusercontent.com/leraniode/metabox/main/readme/glitter-header-3200x1280.png" alt="Glitter, by Leraniode. The tones Leraniode is drawn with." />
</p>

# Glitter

[![written in Go](https://raw.githubusercontent.com/leraniode/metabox/main/badges/go.svg)](./go.mod)
[![license MIT](https://raw.githubusercontent.com/leraniode/metabox/main/badges/license-mit.svg)](./LICENSE)

[![tests](https://raw.githubusercontent.com/leraniode/glitter/live/tests.svg)](https://github.com/leraniode/glitter/actions/workflows/ci.yml)
[![version](https://raw.githubusercontent.com/leraniode/glitter/live/version.svg)](https://github.com/leraniode/glitter/releases)
[![Go reference](https://raw.githubusercontent.com/leraniode/metabox/main/badges/go-reference.svg)](https://pkg.go.dev/github.com/leraniode/glitter)

Official Leraniode tones and palettes gallery, built on [wondertone](https://github.com/leraniode/wondertone).

## Install

```bash
go get github.com/leraniode/glitter
```

## Packages

### `tones`

Standalone accent and neutral tone definitions.

```go
import "github.com/leraniode/glitter/tones"

for _, t := range tones.All() {
    fmt.Println(t.Name(), t.Hex())
}
```

### `palettes`

Available palettes:

| Palette      | Description                                    |
| ------------ | ---------------------------------------------- |
| `Leraniode`  | Full base palette (arc + product tones + neutrals) |
| `Spectrum`   | The identity arc, cyan to pink (5 tones)       |

```go
import "github.com/leraniode/glitter/palettes"

pink := palettes.Spectrum.MustGet("spectrum.pink")
_ = pink
for _, p := range palettes.All() {
    fmt.Println(p.Name(), p.Len())
}
```

### `duets`

Pairs of neighbouring arc tones. The org duet is pink leading violet; each
product tone leads one duet, paired with its neighbour on the side nearest
the org pair. Built on `wondertone/duet`.

| Duet       | Lead   | Trail  |
| ---------- | ------ | ------ |
| `Paragon`  | pink   | violet |
| `Ember`    | red    | pink   |
| `Kiln`     | amber  | red    |
| `Grove`    | olive  | amber  |
| `Moor`     | moss   | olive  |
| `Glade`    | green  | cyan   |
| `Tide`     | cyan   | blue   |
| `Current`  | blue   | indigo |
| `Nocturne` | indigo | violet |

The names are working names.

```go
import "github.com/leraniode/glitter/duets"

d, _ := duets.ByName("tide")
d.Lead().Hex()
steps, _ := d.Gradient(5)
```

### `utils`

Query, transform, and **export** tones/palettes.

#### Lookup & filter

```go
import (
    "github.com/leraniode/glitter/tones"
    "github.com/leraniode/glitter/utils"
)

ember, _ := utils.ToneByName(tones.All(), "ember")
dark := utils.Dark(tones.All())
warm := utils.ByMood(tones.All(), "warm")
nearRed := utils.ByHueRange(tones.All(), 350, 30)
```

Helpers: `ToneByName`, `MustToneByName`, `HasTone`, `First`, `Last`, `Skip`, `Range`, `At`,  
`PaletteByName`, `MustPaletteByName`, `HasPalette`, `PaletteNames`,  
`Filter`, `ByMood`, `ByLightRange`, `ByHueRange`, `Light`, `Dark`, `Names`, `Map`, `Find`.

#### Build & transform

```go
merged := utils.MergeTones(a, b)
gradient, _ := utils.GradientBetween(palettes.Spectrum.All(), "spectrum.cyan", "spectrum.pink", 10)
p, _ := utils.BuildPalette("warm", utils.ByMood(tones.All(), "warm"),
    utils.WithDescription("warm accents only"),
)
```

Helpers: `MergeTones`, `RenamePrefix`, `WithEnergyAll`, `GradientBetween`, `MustGradientBetween`,  
`BuildPalette`, `MustBuildPalette`, `GoSource`.

#### Export: CSS / SCSS / Tailwind / JSON

```go
css := utils.CSSVariables(palettes.Leraniode.All(), utils.CSSOptions{
    Prefix: "--lera-",
    Format: "oklch", // or "hex", "rgb"
})

scss := utils.SCSSMap(palettes.Spectrum.All(), "spectrum", utils.CSSOptions{})
tw := utils.TailwindTheme(palettes.Leraniode.All(), utils.CSSOptions{})

// one rule per duet: :root[data-duet="tide"] { --duet-lead: ...; --duet-trail: ...; }
duetCSS := utils.CSSDuets(duets.All(), utils.CSSOptions{Format: "oklch"})

jsonBytes, _ := utils.JSON(palettes.Spectrum.All())
jsonPal, _ := utils.JSONPalette(palettes.Leraniode)
```

---

## License

MIT — Leraniode

---

[![part of leraniode](https://raw.githubusercontent.com/leraniode/metabox/main/badges/part-of-leraniode.svg)](https://github.com/leraniode)

<p align="center">
    <br/>
    <a href="https://github.com/leraniode">
        <img src="https://raw.githubusercontent.com/leraniode/metabox/main/readme/leraniode-footer-3200x560.png" width="1024" alt="Leraniode, deliberate edge of software" />
    </a>
</p>
