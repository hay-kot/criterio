// Command benchfmt reads `go test -bench -benchmem` output on stdin and
// writes the README benchmark tables to stdout. With -svg <base> it also
// writes light and dark grouped bar charts to <base>-light.svg and
// <base>-dark.svg.
//
// Benchmark names must follow Benchmark<Scenario>_<Impl>_<Case>. With -count
// above 1, each metric is reported as the median of its runs.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

type impl string

const (
	manual     impl = "Manual"
	criterio   impl = "Criterio"
	playground impl = "Playground"
)

var columns = []struct {
	impl  impl
	title string
}{
	{criterio, "criterio"},
	{playground, "validator"},
	{manual, "manual"},
}

type samples struct{ ns, bytes, allocs []float64 }

type result struct{ ns, bytes, allocs float64 }

type scenario struct {
	label   string
	results map[impl]result
}

func main() {
	svgPath := flag.String("svg", "", "also write light and dark charts to <base>-light.svg and <base>-dark.svg")
	flag.Parse()

	scenarios, err := parse(os.Stdin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "benchfmt:", err)
		os.Exit(1)
	}
	if len(scenarios) == 0 {
		fmt.Fprintln(os.Stderr, "benchfmt: no benchmark results on stdin")
		os.Exit(1)
	}
	if *svgPath != "" {
		if err := writeSVGFiles(*svgPath, scenarios); err != nil {
			fmt.Fprintln(os.Stderr, "benchfmt:", err)
			os.Exit(1)
		}
	}
	var out strings.Builder
	writeTimeTable(&out, scenarios)
	writeMemoryTable(&out, scenarios)
	if _, err := os.Stdout.WriteString(out.String()); err != nil {
		fmt.Fprintln(os.Stderr, "benchfmt:", err)
		os.Exit(1)
	}
}

func parse(r io.Reader) ([]scenario, error) {
	var order []string
	raw := map[string]map[impl]*samples{}

	sc := bufio.NewScanner(r)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 8 || !strings.HasPrefix(fields[0], "Benchmark") {
			continue
		}
		name := strings.TrimPrefix(fields[0], "Benchmark")
		if i := strings.LastIndexByte(name, '-'); i > 0 {
			name = name[:i]
		}
		parts := strings.Split(name, "_")
		if len(parts) != 3 {
			return nil, fmt.Errorf("benchmark %q is not Scenario_Impl_Case", name)
		}
		key := parts[0] + ", " + strings.ToLower(parts[2])
		if raw[key] == nil {
			raw[key] = map[impl]*samples{}
			order = append(order, key)
		}
		s := raw[key][impl(parts[1])]
		if s == nil {
			s = &samples{}
			raw[key][impl(parts[1])] = s
		}
		ns, err1 := strconv.ParseFloat(fields[2], 64)
		b, err2 := strconv.ParseFloat(fields[4], 64)
		allocs, err3 := strconv.ParseFloat(fields[6], 64)
		if err1 != nil || err2 != nil || err3 != nil {
			return nil, fmt.Errorf("cannot parse line %q", sc.Text())
		}
		s.ns = append(s.ns, ns)
		s.bytes = append(s.bytes, b)
		s.allocs = append(s.allocs, allocs)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}

	out := make([]scenario, 0, len(order))
	for _, key := range order {
		results := map[impl]result{}
		for im, s := range raw[key] {
			results[im] = result{ns: median(s.ns), bytes: median(s.bytes), allocs: median(s.allocs)}
		}
		out = append(out, scenario{label: key, results: results})
	}
	return out, nil
}

func median(v []float64) float64 {
	s := slices.Clone(v)
	slices.Sort(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

func speedup(s scenario) (float64, bool) {
	c, ok1 := s.results[criterio]
	p, ok2 := s.results[playground]
	if !ok1 || !ok2 || c.ns == 0 {
		return 0, false
	}
	return p.ns / c.ns, true
}

func writeTimeTable(w *strings.Builder, scenarios []scenario) {
	fmt.Fprintln(w, "Time per operation (lower is better):")
	fmt.Fprintln(w)
	writeHeader(w, "criterio vs validator")
	for _, s := range scenarios {
		cells := []string{s.label}
		for _, c := range columns {
			cells = append(cells, cell(s, c.impl, func(r result) string { return formatNs(r.ns) }))
		}
		ratio := "-"
		if x, ok := speedup(s); ok {
			ratio = formatRatio(x)
		}
		cells = append(cells, ratio)
		fmt.Fprintf(w, "| %s |\n", strings.Join(cells, " | "))
	}
	fmt.Fprintln(w)
}

func writeMemoryTable(w *strings.Builder, scenarios []scenario) {
	fmt.Fprintln(w, "Memory per operation, as bytes / allocations:")
	fmt.Fprintln(w)
	writeHeader(w, "")
	for _, s := range scenarios {
		cells := []string{s.label}
		for _, c := range columns {
			cells = append(cells, cell(s, c.impl, func(r result) string {
				return fmt.Sprintf("%.0f B / %.0f", r.bytes, r.allocs)
			}))
		}
		fmt.Fprintf(w, "| %s |\n", strings.Join(cells, " | "))
	}
}

func writeHeader(w *strings.Builder, extra string) {
	head := []string{"Scenario"}
	align := []string{"---"}
	for _, c := range columns {
		head = append(head, c.title)
		align = append(align, "---:")
	}
	if extra != "" {
		head = append(head, extra)
		align = append(align, "---:")
	}
	fmt.Fprintf(w, "| %s |\n|%s|\n", strings.Join(head, " | "), strings.Join(align, "|"))
}

func cell(s scenario, im impl, format func(result) string) string {
	r, ok := s.results[im]
	if !ok {
		return "-"
	}
	text := format(r)
	if im == criterio {
		return "**" + text + "**"
	}
	return text
}

func formatNs(ns float64) string {
	switch {
	case ns >= 1000:
		return fmt.Sprintf("%.2f µs", ns/1000)
	case ns >= 100:
		return fmt.Sprintf("%.0f ns", ns)
	default:
		return fmt.Sprintf("%.1f ns", ns)
	}
}

func formatRatio(x float64) string {
	if x >= 1 {
		return fmt.Sprintf("%.1fx faster", x)
	}
	return fmt.Sprintf("%.1fx slower", 1/x)
}
