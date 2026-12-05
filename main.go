// Command parametric-orthosis-demo-go checks the parameter sets of a demo ankle-foot orthosis
// shell, writes the OpenSCAD Customizer preset files, and gives reports, diffs and a mass estimate.
//
// DEMONSTRATION ONLY. Not a medical device. Not for patient use.
package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const banner = "Demo AFO shell generator. DEMONSTRATION ONLY - not a medical device, not for patient use."

// The port has no renderer. These two lines take the place of the "OpenSCAD was not found" lines.
const (
	noRender1 = "This port does not render. No PNG or STL was rendered."
	noRender2 = "Use the original Python project with OpenSCAD to render the STL and PNG files."
)

const usage = `usage: parametric-orthosis-demo-go [-h] [demo] [--material {PA12,PETG,PLA,PP}] [--density DENSITY]
       [--sweep] [--mass STL] [--infill PCT] [--shell-fraction F] [--common-scale]
       [--report] [--diff A B] [--size-table]

Demo AFO shell generator (not a medical device).

commands:
  demo                  run the sweep, a diff and a mass estimate on the sample data

options:
  -h, --help            show this help message and exit
  --material {PA12,PETG,PLA,PP}
                        material for the mass estimate (default PP)
  --density DENSITY     density in g/cm3; overrides --material
  --sweep               also write the parameter sweep sets
  --mass STL            print volume and mass of one STL file, then stop
  --infill PCT          print infill in percent for the --mass estimate, 0 to 100 (default 100)
  --shell-fraction F    share of the volume printed solid as walls, 0 to 1 (default 0.5)
  --common-scale        print the common camera distance for all sets
  --report              write out/report.md (parameters, derived values, bbox, volume, mass), then stop
  --diff A B            print how parameter set B differs from set A, then stop
  --size-table          write presets/size_presets.json (foot length 160 to 280 mm), then stop
`

// options are the parsed command-line options.
type options struct {
	demo, help                            bool
	material                              string
	density                               *float64
	sweep, commonScale, report, sizeTable bool
	mass                                  *string
	infill, shellFraction                 float64
	diff                                  []string
}

// usageError is a command-line error. It gives exit code 2.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

// optionArgs gives the number of values that each option takes.
var optionArgs = map[string]int{
	"--help": 0, "--material": 1, "--density": 1, "--sweep": 0, "--mass": 1, "--infill": 1,
	"--shell-fraction": 1, "--common-scale": 0, "--report": 0, "--diff": 2, "--size-table": 0,
}

// matchOption finds an option by its full name or by a unique start of its name.
func matchOption(name string) (string, error) {
	if _, ok := optionArgs[name]; ok {
		return name, nil
	}
	var found []string
	for opt := range optionArgs {
		if strings.HasPrefix(opt, name) {
			found = append(found, opt)
		}
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 0:
		return "", usageError{"unrecognized arguments: " + name}
	default:
		return "", usageError{"ambiguous option: " + name}
	}
}

// looksLikeOption is true for "-x" or "--x" text that is not a negative number.
func looksLikeOption(s string) bool {
	if !strings.HasPrefix(s, "-") || s == "-" {
		return false
	}
	_, err := strconv.ParseFloat(s, 64)
	return err != nil
}

func parseFloatOption(name, text string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return 0, usageError{fmt.Sprintf("argument %s: invalid float value: '%s'", name, text)}
	}
	return v, nil
}

func parseArgs(args []string) (options, error) {
	o := options{material: "PP", infill: 100, shellFraction: 0.5}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "-h" {
			o.help = true
			continue
		}
		if !strings.HasPrefix(arg, "--") || arg == "--" {
			if arg == "demo" && !o.demo {
				o.demo = true
				continue
			}
			return o, usageError{"unrecognized arguments: " + arg}
		}
		name, inline, hasInline := strings.Cut(arg, "=")
		name, err := matchOption(name)
		if err != nil {
			return o, err
		}
		n := optionArgs[name]
		var values []string
		switch {
		case hasInline && n == 1:
			values = []string{inline}
		case hasInline:
			return o, usageError{fmt.Sprintf("argument %s: does not take a value in the form %s=VALUE", name, name)}
		default:
			for j := 0; j < n; j++ {
				if i+1 >= len(args) || looksLikeOption(args[i+1]) {
					return o, usageError{fmt.Sprintf("argument %s: expected %d argument(s)", name, n)}
				}
				i++
				values = append(values, args[i])
			}
		}
		switch name {
		case "--help":
			o.help = true
		case "--material":
			if _, ok := materials[values[0]]; !ok {
				return o, usageError{fmt.Sprintf("argument --material: invalid choice: '%s' (choose from %s)",
					values[0], strings.Join(materialNames(), ", "))}
			}
			o.material = values[0]
		case "--density":
			v, err := parseFloatOption(name, values[0])
			if err != nil {
				return o, err
			}
			o.density = &v
		case "--infill":
			if o.infill, err = parseFloatOption(name, values[0]); err != nil {
				return o, err
			}
		case "--shell-fraction":
			if o.shellFraction, err = parseFloatOption(name, values[0]); err != nil {
				return o, err
			}
		case "--mass":
			o.mass = &values[0]
		case "--diff":
			o.diff = values
		case "--sweep":
			o.sweep = true
		case "--common-scale":
			o.commonScale = true
		case "--report":
			o.report = true
		case "--size-table":
			o.sizeTable = true
		}
	}
	if o.demo && len(args) > 1 {
		return o, usageError{"demo takes no options"}
	}
	return o, nil
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

// run is the whole program. dir is the base folder for presets/, out/ and relative input paths.
func run(args []string, dir string, stdout, stderr io.Writer) int {
	o, err := parseArgs(args)
	if err == nil && o.help {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if err == nil {
		switch {
		case !(finite(o.infill) && 0 <= o.infill && o.infill <= 100):
			err = usageError{"--infill must be 0 to 100"}
		case !(finite(o.shellFraction) && 0 <= o.shellFraction && o.shellFraction <= 1):
			err = usageError{"--shell-fraction must be 0 to 1"}
		case o.density != nil && !(finite(*o.density) && *o.density > 0):
			err = usageError{"--density must be a positive number"}
		}
	}
	if err != nil {
		fmt.Fprint(stderr, strings.SplitN(usage, "\n\n", 2)[0]+"\n")
		fmt.Fprintf(stderr, "parametric-orthosis-demo-go: error: %s\n", err)
		return 2
	}
	material, density := o.material, materials[o.material]
	if o.density != nil {
		material, density = "custom", *o.density
	}

	fmt.Fprintln(stdout, banner)
	code, err := dispatch(o, material, density, dir, stdout)
	if err != nil {
		fmt.Fprintf(stderr, "error: %s\n", err)
		return 1
	}
	return code
}

func dispatch(o options, material string, density float64, dir string, out io.Writer) (int, error) {
	switch {
	case o.demo:
		return runDemo(dir, out)
	case o.mass != nil && *o.mass != "":
		return runMass(*o.mass, material, density, o.infill, o.shellFraction, dir, out)
	case o.diff != nil:
		return runDiff(o.diff[0], o.diff[1], out), nil
	case o.report:
		text, err := reportText(filepath.Join(dir, "out"), material, density)
		if err != nil {
			return 1, err
		}
		if err := writeText(filepath.Join(dir, "out", "report.md"), text); err != nil {
			return 1, err
		}
		fmt.Fprintf(out, "Wrote out/report.md (%d presets, %d parameter rows)\n", len(presets), len(paramNames()))
		return 0, nil
	case o.sizeTable:
		valid, failed := sizeTable()
		text, err := presetsJSON(valid)
		if err != nil {
			return 1, err
		}
		if err := writeText(filepath.Join(dir, "presets", "size_presets.json"), text); err != nil {
			return 1, err
		}
		fmt.Fprintf(out, "Wrote presets/size_presets.json (%d size sets, all valid)\n", len(valid))
		for _, f := range failed {
			fmt.Fprintf(out, "  %s not written: %s\n", f.Name, strings.Join(f.Errors, "; "))
		}
		return 0, nil
	}
	return runPresets(o.sweep, o.commonScale, dir, out)
}

// runPresets is the main command: validate and write the presets (and the sweep sets), then summarize.
func runPresets(sweep, commonScale bool, dir string, out io.Writer) (int, error) {
	text, err := presetsJSON(presets)
	if err != nil {
		return 1, err
	}
	if err := writeText(filepath.Join(dir, "presets", "afo_presets.json"), text); err != nil {
		return 1, err
	}
	fmt.Fprintf(out, "Wrote presets/afo_presets.json (%d synthetic presets, all valid)\n", len(presets))
	for _, ns := range presets {
		d := derive(toParams(ns.Set))
		fmt.Fprintf(out, "  %s: calf width %s mm, ankle z %s mm, expected envelope %s mm\n",
			ns.Name, fixed(d.CalfWidth, 1), fixed(d.AnkleZ, 0), envelope(expectedBox(ns.Set)))
	}
	if sweep {
		sets := sweepSets()
		text, err := presetsJSON(sets)
		if err != nil {
			return 1, err
		}
		if err := writeText(filepath.Join(dir, "presets", "sweep_presets.json"), text); err != nil {
			return 1, err
		}
		fmt.Fprintf(out, "Wrote presets/sweep_presets.json (%d sweep sets around %s, all valid)\n", len(sets), sweepBase)
	}
	if commonScale {
		rendered := append([]NamedSet{}, presets...)
		if sweep {
			rendered = append(rendered, sweepSets()...)
		}
		boxes := make([]Box, len(rendered))
		for i, ns := range rendered {
			boxes[i] = expectedBox(ns.Set)
		}
		dist, err := commonCamera(boxes)
		if err != nil {
			return 1, err
		}
		fmt.Fprintf(out, "Common scale: camera distance %d mm for all images\n", dist)
	}
	fmt.Fprintln(out, noRender1)
	fmt.Fprintln(out, noRender2)
	return 0, nil
}

func resolve(dir, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(dir, path)
}

// runMass prints the volume and mass of one STL file. A missing file gives exit code 2.
func runMass(path, material string, density, infill, shellFraction float64, dir string, out io.Writer) (int, error) {
	full := resolve(dir, path)
	if info, err := os.Stat(full); err != nil || !info.Mode().IsRegular() {
		fmt.Fprintf(out, "No such file: %s\n", path)
		return 2, nil
	}
	tris, cm3, grams, err := massReport(full, density)
	if err != nil {
		return 1, err
	}
	fmt.Fprintf(out, "%s: %d triangles, volume %s cm3, mass %s g (%s, %s g/cm3)\n",
		path, tris, fixed(cm3, 1), fixed(grams, 0), material, fixed(density, 2))
	if infill != 100 {
		g := massWithInfill(cm3, density, infill, shellFraction)
		fmt.Fprintf(out, "  with %s %% infill and shell fraction %s: mass %s g (rough planning number)\n",
			pyG(infill), pyG(shellFraction), fixed(g, 0))
	}
	return 0, nil
}

// runDiff prints how set b differs from set a. An unknown set name gives exit code 2.
func runDiff(a, b string, out io.Writer) int {
	sets := allSets()
	var unknown []string
	for _, n := range []string{a, b} {
		if _, ok := findSet(sets, n); !ok {
			unknown = append(unknown, n)
		}
	}
	if len(unknown) > 0 {
		known := make([]string, len(sets))
		for i, ns := range sets {
			known[i] = ns.Name
		}
		fmt.Fprintf(out, "Unknown parameter set: %s. Known sets: %s\n", strings.Join(unknown, ", "), strings.Join(known, ", "))
		return 2
	}
	sa, _ := findSet(sets, a)
	sb, _ := findSet(sets, b)
	fmt.Fprintln(out, strings.Join(diffLines(a, sa, b, sb), "\n"))
	return 0
}

// runDemo runs the main command with the sweep, one diff, and the mass of the sample block.
func runDemo(dir string, out io.Writer) (int, error) {
	if code, err := runPresets(true, false, dir, out); code != 0 || err != nil {
		return code, err
	}
	runDiff("DEMO-M", "SWEEP-ankle_angle-10", out)
	sample := filepath.Join("samples", "demo_block.stl")
	if _, err := os.Stat(resolve(dir, sample)); errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	return runMass(filepath.ToSlash(sample), "PP", materials["PP"], 100, 0.5, dir, out)
}

func main() {
	os.Exit(run(os.Args[1:], ".", os.Stdout, os.Stderr))
}
