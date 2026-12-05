package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// scadValue writes one value for the OpenSCAD Customizer file (all values are text).
func scadValue(v any) string {
	if b, ok := v.(bool); ok {
		if b {
			return "true"
		}
		return "false"
	}
	return pyStr(v)
}

func jsonText(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// presetsJSON validates all sets and returns the Customizer JSON text, indented by 2 like the original.
func presetsJSON(sets []NamedSet) (string, error) {
	for _, ns := range sets {
		if errs := Validate(ns.Set); len(errs) > 0 {
			return "", fmt.Errorf("preset %s is invalid: %s", ns.Name, strings.Join(errs, "; "))
		}
	}
	var b strings.Builder
	b.WriteString("{\n  \"fileFormatVersion\": \"1\",\n  \"parameterSets\": ")
	if len(sets) == 0 {
		b.WriteString("{}\n}\n")
		return b.String(), nil
	}
	b.WriteString("{\n")
	for i, ns := range sets {
		b.WriteString("    " + jsonText(ns.Name) + ": ")
		keys := orderedKeys(ns.Set)
		if len(keys) == 0 {
			b.WriteString("{}")
		} else {
			b.WriteString("{\n")
			for j, k := range keys {
				b.WriteString("      " + jsonText(k) + ": " + jsonText(scadValue(ns.Set[k])))
				if j < len(keys)-1 {
					b.WriteString(",")
				}
				b.WriteString("\n")
			}
			b.WriteString("    }")
		}
		if i < len(sets)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("  }\n}\n")
	return b.String(), nil
}

// writeText writes a file with LF line ends and makes its folder.
func writeText(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

// diffLines lists the parameter and derived-value changes from set a to set b.
func diffLines(nameA string, a Set, nameB string, b Set) []string {
	a, b = withDefaults(a), withDefaults(b)
	var params []string
	for _, k := range paramNames() {
		if !sameValue(a[k], b[k]) {
			params = append(params, k)
		}
	}
	if len(params) == 0 {
		return []string{fmt.Sprintf("%s -> %s: no differences", nameA, nameB)}
	}
	lines := []string{fmt.Sprintf("%s -> %s: %d parameter(s) differ", nameA, nameB, len(params)), "Parameters:"}
	for _, k := range params {
		lines = append(lines, fmt.Sprintf("  %s: %s -> %s", k, numText(a[k]), numText(b[k])))
	}
	da, db := derive(toParams(a)).List(), derive(toParams(b)).List()
	var changed []string
	for i := range da {
		if math.Abs(db[i].Value-da[i].Value) > 1e-9 {
			changed = append(changed, fmt.Sprintf("  %s: %s -> %s (%+.2f)",
				da[i].Name, fixed(da[i].Value, 2), fixed(db[i].Value, 2), db[i].Value-da[i].Value))
		}
	}
	if len(changed) == 0 {
		lines = append(lines, "Derived values: no change")
	} else {
		lines = append(lines, "Derived values:")
	}
	return append(lines, changed...)
}

// sameValue compares two parameter values the way the original does: 3 equals 3.0.
func sameValue(x, y any) bool {
	nx, okx := x.(Num)
	ny, oky := y.(Num)
	if okx && oky {
		return nx.V == ny.V
	}
	if okx || oky {
		return false
	}
	return x == y
}

// reportText is the Markdown report: parameters, derived values, bounding box, volume and mass
// of each preset. Volume and mass come from stlDir/<preset>.stl when that file exists.
func reportText(stlDir, material string, density float64) (string, error) {
	var names []string
	sets := map[string]Set{}
	for _, ns := range presets {
		names = append(names, ns.Name)
		sets[ns.Name] = withDefaults(ns.Set)
	}
	row := func(label string, cells []string) string {
		return "| " + label + " | " + strings.Join(cells, " | ") + " |"
	}
	cells := func(f func(name string) string) []string {
		out := make([]string, len(names))
		for i, n := range names {
			out[i] = f(n)
		}
		return out
	}
	sep := "|---|" + strings.Repeat("---|", len(names))
	lines := []string{
		"# AFO parameter report", "",
		"Demonstration only. Not a medical device. Not for patient use. All data is synthetic.", "",
		fmt.Sprintf("Mass material: %s (%s g/cm3). Volume and mass come from the rendered STL "+
			"files; without OpenSCAD the cells say \"not rendered\".", material, fixed(density, 2)), "",
		"## Parameters", "", row("Parameter", names), sep,
	}
	for _, k := range paramNames() {
		lines = append(lines, row(k, cells(func(n string) string { return numText(sets[n][k]) })))
	}
	lines = append(lines, "", "## Derived values (mm; lean is tan of ankle_angle)", "", row("Value", names), sep)
	derived := map[string][]namedValue{}
	for _, n := range names {
		derived[n] = derive(toParams(sets[n])).List()
	}
	for i, dv := range derived[names[0]] {
		lines = append(lines, row(dv.Name, cells(func(n string) string { return fixed(derived[n][i].Value, 2) })))
	}

	boxes := map[string]Box{}
	var vol, mass []string
	for _, n := range names {
		boxes[n] = expectedBox(sets[n])
		stl := filepath.Join(stlDir, n+".stl")
		if info, err := os.Stat(stl); err == nil && info.Mode().IsRegular() {
			_, cm3, grams, err := massReport(stl, density)
			if err != nil {
				return "", err
			}
			vol = append(vol, fixed(cm3, 1)+" cm3")
			mass = append(mass, fixed(grams, 0)+" g")
		} else {
			vol = append(vol, "not rendered")
			mass = append(mass, "not rendered")
		}
	}
	join := func(v [3]float64, decimals int, sepText string) string {
		parts := make([]string, 3)
		for i := range v {
			parts[i] = fixed(v[i], decimals)
		}
		return strings.Join(parts, sepText)
	}
	lines = append(lines, "", "## Bounding box, volume and mass", "", row("Item", names), sep,
		row("bbox min x, y, z (mm)", cells(func(n string) string { return join(boxes[n].Min, 1, ", ") })),
		row("bbox max x, y, z (mm)", cells(func(n string) string { return join(boxes[n].Max, 1, ", ") })),
		row("envelope (mm)", cells(func(n string) string { return envelope(boxes[n]) })),
		row("volume", vol), row("mass ("+material+")", mass))
	return strings.Join(lines, "\n") + "\n", nil
}

// envelope is the box size as "X x Y x Z" in whole mm.
func envelope(b Box) string {
	parts := make([]string, 3)
	for i := range parts {
		parts[i] = fixed(b.Max[i]-b.Min[i], 0)
	}
	return strings.Join(parts, " x ")
}
