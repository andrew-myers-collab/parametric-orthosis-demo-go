# Parametric orthosis demo (Go port)

[![ci](https://github.com/andrew-myers-collab/parametric-orthosis-demo-go/actions/workflows/ci.yml/badge.svg)](https://github.com/andrew-myers-collab/parametric-orthosis-demo-go/actions/workflows/ci.yml)

> **Demonstration only. This is not a medical device. Do not use it for patient care, fitting or fabrication.**
> The geometry is a teaching simplification built from general public knowledge. It has no clinical validation.

This is a Go port of the Python project `parametric-orthosis-demo`. It uses the same rules, the same
messages, the same rounding and the same exit codes, and it gives the same results on the same synthetic data.

## Problem

Custom ankle-foot orthoses (AFOs) are shaped from a few body measurements. The original project describes
a posterior-leaf style shell with sixteen numbers (plus three optional ones) and two choices, in a
parametric OpenSCAD model. Before anything is rendered, a script checks that each parameter set is in
range and consistent, and writes the sets as OpenSCAD Customizer preset files.

This port does the checks and the numbers in Go with the standard library only: parameter validation,
derived values, the expected bounding box, preset files, the sweep and size sets, the Markdown report,
the two-set diff, and the volume and mass of an STL file. It does not render.

## Quick start (30 seconds)

Go 1.22 or later. No other dependency.

```
go run . demo                                   # sweep, one diff and one mass estimate
go run .                                        # validate and write presets/afo_presets.json
go run . --sweep                                # same, plus presets/sweep_presets.json
go run . --mass samples/demo_block.stl --material PETG
go run . --mass samples/demo_wedge.stl --infill 20 --shell-fraction 0.4
go run . --sweep --common-scale                 # also print the common camera distance
go run . --report                               # write out/report.md
go run . --diff DEMO-M SWEEP-ankle_angle-10     # what differs between two parameter sets
go run . --size-table                           # write presets/size_presets.json
go test ./...                                   # run the tests
```

The program writes `presets/` and `out/` in the current folder.

Exit codes: 0 = done; 2 = usage error, a missing STL file or an unknown set name (as in the original);
1 = an STL file that cannot be read (the original stops with a Python error there).

## Sample output

Real output of `go run . demo`:

```
Demo AFO shell generator. DEMONSTRATION ONLY - not a medical device, not for patient use.
Wrote presets/afo_presets.json (3 synthetic presets, all valid)
  DEMO-S: calf width 75.6 mm, ankle z 51 mm, expected envelope 88 x 140 x 203 mm
  DEMO-M: calf width 116.8 mm, ankle z 72 mm, expected envelope 132 x 267 x 324 mm
  DEMO-L: calf width 140.9 mm, ankle z 87 mm, expected envelope 160 x 299 x 394 mm
Wrote presets/sweep_presets.json (9 sweep sets around DEMO-M, all valid)
This port does not render. No PNG or STL was rendered.
Use the original Python project with OpenSCAD to render the STL and PNG files.
DEMO-M -> SWEEP-ankle_angle-10: 1 parameter(s) differ
Parameters:
  ankle_angle: 0 -> 10
Derived values:
  lean: 0.00 -> 0.18 (+0.18)
samples/demo_block.stl: 12 triangles, volume 60.0 cm3, mass 54 g (PP, 0.90 g/cm3)
```

Part of `out/report.md` (the same text as the original):

```
| Item | DEMO-S | DEMO-M | DEMO-L |
|---|---|---|---|
| bbox min x, y, z (mm) | -43.8, -38.1, -3.0 | -65.9, -57.1, -3.5 | -79.9, -45.2, -4.5 |
| bbox max x, y, z (mm) | 43.8, 102.2, 200.0 | 65.9, 209.4, 320.0 | 79.9, 253.8, 390.0 |
| envelope (mm) | 88 x 140 x 203 | 132 x 267 x 324 | 160 x 299 x 394 |
| volume | not rendered | not rendered | not rendered |
| mass (PP) | not rendered | not rendered | not rendered |
```

## Parameters and checks

The parameters, ranges and defaults are the same as in the original:

| Name | Range | Meaning |
|---|---|---|
| foot_length | 120-320 mm | heel to toe |
| forefoot_width | 50-120 mm | width across the forefoot |
| heel_width | 40-90 mm | width of the heel |
| foot_plate | full, three_quarter | foot plate length |
| ankle_width | 40-100 mm | width at the ankle |
| calf_circumference | 150-450 mm | girth at the calf ring, 15 mm below the shell top |
| shell_height | 120-450 mm | floor to shell top |
| ankle_angle | -15 to 15 deg | leg lean at the ankle; + is dorsiflexion |
| side | right, left | which leg; left is a mirror image of right |
| wall_thickness | 2-6 mm | shell wall |
| trimline_height | 10-60 mm | height of the foot side walls and the anterior cut |
| rim_flare | 0-10 mm | outward flare of the calf rim on each side |
| edge_radius | 0-10 mm | fillet radius where the foot wall meets the leaf |
| strap_slot_count | 0-4 | number of strap slot pairs |
| strap_slot_width | 15-50 mm | strap width |
| vent_rows | 0-4 | rows of ventilation holes |
| vent_cols | 0-4 | columns of ventilation holes |
| vent_diameter | 4-12 mm | ventilation hole diameter |
| plate_end_wall | 0-10 mm, default 0 | toe wall height at the end of a three_quarter plate |
| rim_round | 0-3 mm, default 0 | chamfer of the outer rim top edge |
| strap_slot_offset | -10 to 10 mm, default 0 | shift of the strap slot centers along Y |

The original has no rule IDs. Each check keeps its exact message text, its condition and its order:
unknown parameter, missing, not a number, whole number, range, choice, then the cross checks (heel not
wider than forefoot, calf wider than ankle + 10, trimline below the ankle, shell taller than ankle + 50,
wall not more than a quarter of the heel, strap slots fit and do not overlap, edge radius fits, a
three-quarter plate holds the heel, the leaning leg stays 10 mm behind the plate end, vents fit and do
not overlap, vent pattern in the middle 60 % of the leaf, toe wall lower than the trimline, rim chamfer
less than the wall, strap slot offset stays between the anterior cut and the back of the leg cavity).

The size table ratios (`forefoot_width = 0.375 x L`, `heel_width = 0.26 x L`, `ankle_width = 0.275 x L`)
are demo round numbers, not anthropometric data. The infill mass is a rough planning number, not a
slicer result.

## Design notes

- A raw parameter set is a `map[string]any`, so validation can report wrong types the way the original
  does. A valid set becomes a typed `Params` struct, and all geometry works on that struct.
- `Num` keeps the difference between `3` and `3.0`. The original writes them differently in the preset
  files ("3" and "3.0") and in error text, so the port must know which one it has.
- Number text follows the Python rules: `pyG` gives `{:g}`, `pyRepr` gives `repr()`, and `fixed` gives
  `{:.nf}`. Go and Python both round the exact binary value half to even, so the digits are the same.
- Formulas use float64 variables, not Go constants, so each step rounds like the Python code.
- The bounding box uses the same 720-point ellipses, monotone chain hull and clip as the original.
- `run(args, dir, stdout, stderr)` is the whole program. Tests call it in a temp folder; `main` calls it
  with the current folder.
- Tests: `golden_test.go` compares the port with the golden files of the original (20 command cases,
  26 validation cases, 22 geometry sets). `afo_test.go` has table-driven rule, input and demo tests.

## Differences from the original

- No rendering. The port does not call OpenSCAD, so it writes no STL or PNG files, no standard views,
  no sweep gallery HTML, and does no STL bounding-box or PNG checks after a render. Where the original
  says that OpenSCAD was not found, the port says that it does not render (two lines).
- `--common-scale` only prints the camera distance. The original also uses it for the PNG camera.
- Not ported: `afo_shell.scad`, `stl_view.scad`, the render images in `docs/`, and the OpenSCAD finder.
- Files go to `presets/` and `out/` in the current folder. The original writes them next to its script.
- The preset JSON files always have LF line ends. On Windows the original writes CRLF.
- Command-line errors go to stderr with exit code 2, as in the original, but the usage text is shorter.
- An STL file with a bad vertex line gives a short error and exit code 1. The original stops with a
  Python traceback (also exit code 1).
- New command `demo`: it runs the sweep, one diff and the mass of `samples/demo_block.stl`.

## Limits

- Not a medical device. No clinical, mechanical or material validation of any kind.
- Shapes are ellipses, not scanned anatomy. The ankle angle is a simple shear, not a joint model.
- The mass estimate is volume x density. The infill option is a simple two-part blend. It ignores slicer
  settings, top and bottom layers, supports and tolerances.
- The size table scales only the foot length and three widths. All other values stay at DEMO-M.
- `--report` reads any `out/<preset>.stl` that exists. It does not check that the STL is current.
- The wall rule ("wall_thickness is too large for the heel_width") cannot fire inside the ranges
  (4 x 6 mm is less than 40 mm). The port keeps it, as the original does.
- Go's `math.Tan`, `math.Sin` and `math.Cos` can differ from the C library in the last bit. The tests
  compare derived values with a relative tolerance of 1e-9 and all printed text exactly.

## Data

All data is synthetic. The three presets (DEMO-S, DEMO-M, DEMO-L), the sweep sets, the size sets and the
STL samples (a block and a wedge) are invented round numbers, not measurements of any person.

## License

MIT. See `LICENSE`.
