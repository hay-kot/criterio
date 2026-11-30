package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	svgWidth    = 720
	labelWidth  = 130
	valueWidth  = 64
	barHeight   = 14
	barGap      = 3
	groupGap    = 18
	headerSpace = 64
)

type palette struct {
	text, muted string
	series      map[impl]string
}

// Colors match GitHub's light and dark themes. The README picks a variant
// with <picture> and prefers-color-scheme, which GitHub evaluates against
// the viewer's GitHub theme rather than the OS setting.
var (
	lightPalette = palette{
		text:   "#1f2328",
		muted:  "#59636e",
		series: map[impl]string{criterio: "#0969da", playground: "#d4762c", manual: "#8c959f"},
	}
	darkPalette = palette{
		text:   "#e6edf3",
		muted:  "#9198a1",
		series: map[impl]string{criterio: "#4493f8", playground: "#e0823d", manual: "#6e7781"},
	}
)

// writeSVGFiles writes <base>-light.svg and <base>-dark.svg.
func writeSVGFiles(base string, scenarios []scenario) error {
	base = strings.TrimSuffix(base, filepath.Ext(base))
	for suffix, p := range map[string]palette{"-light.svg": lightPalette, "-dark.svg": darkPalette} {
		f, err := os.Create(base + suffix)
		if err != nil {
			return err
		}
		writeSVG(f, scenarios, p)
		if err := f.Close(); err != nil {
			return err
		}
	}
	return nil
}

// writeSVG draws one bar group per scenario. Bars are scaled to the slowest
// result within their own group, because scenarios span 1000x (a few ns for a
// slice to microseconds for a nested struct) and a shared axis would flatten
// the fast ones to nothing.
func writeSVG(w io.Writer, scenarios []scenario, p palette) {
	groupHeight := len(columns)*barHeight + (len(columns)-1)*barGap
	height := headerSpace + len(scenarios)*(groupHeight+groupGap) - groupGap + 4
	barArea := float64(svgWidth - labelWidth - valueWidth)

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" font-family="-apple-system, BlinkMacSystemFont, 'Segoe UI', Helvetica, Arial, sans-serif" font-size="12" fill="%s">`+"\n",
		svgWidth, height, svgWidth, height, p.text)
	b.WriteString(`<text x="0" y="16" font-size="14" font-weight="600">Time per operation (shorter is faster)</text>` + "\n")
	fmt.Fprintf(&b, `<text x="0" y="34" fill="%s">Bars are scaled within each scenario.</text>`+"\n", p.muted)

	legendX := 0
	for _, c := range columns {
		fmt.Fprintf(&b, `<rect x="%d" y="44" width="10" height="10" rx="2" fill="%s"/><text x="%d" y="53">%s</text>`+"\n",
			legendX, p.series[c.impl], legendX+14, c.title)
		legendX += 14 + 7*len(c.title) + 20
	}

	y := headerSpace
	for _, s := range scenarios {
		slowest := 0.0
		for _, r := range s.results {
			slowest = max(slowest, r.ns)
		}
		fmt.Fprintf(&b, `<text x="0" y="%d" dominant-baseline="middle">%s</text>`+"\n", y+groupHeight/2, escape(s.label))
		for i, c := range columns {
			by := y + i*(barHeight+barGap)
			r, ok := s.results[c.impl]
			if !ok || slowest == 0 {
				continue
			}
			width := max(1, r.ns/slowest*barArea)
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%.1f" height="%d" rx="2" fill="%s"/>`+"\n",
				labelWidth, by, width, barHeight, p.series[c.impl])
			fmt.Fprintf(&b, `<text x="%.1f" y="%d" dominant-baseline="middle" fill="%s">%s</text>`+"\n",
				float64(labelWidth)+width+6, by+barHeight/2+1, p.muted, escape(formatNs(r.ns)))
		}
		y += groupHeight + groupGap
	}
	b.WriteString("</svg>\n")
	_, _ = io.WriteString(w, b.String())
}

func escape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}
