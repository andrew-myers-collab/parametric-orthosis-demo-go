# Golden files

These files come from the original Python project `parametric-orthosis-demo`, run on this computer
with Python 3.14. They were not typed by hand.

- `cases/<name>/case.json`: the command-line arguments, the files copied in before the run (`setup`),
  the exit code, and the list of files that the run wrote.
- `cases/<name>/stdout.txt`: the standard output of the original.
- `cases/<name>/files/`: the files that the original wrote (preset JSON files, `out/report.md`).
- `validate.json`: 26 parameter sets (clean sets, planted defects, edge values) and the error list that
  the original `validate()` gives for each.
- `geometry.json`: the derived values and the expected bounding box of each preset, sweep set and size
  set, three sets with optional parameters, and two common camera distances.

There are 20 command cases: the clean main command (`default`, `sweep`), planted defects (bad options,
a missing STL file, an unknown set name), and edge cases (an empty STL file, a report with one rendered
STL, the common scale, a diff of identical sets).

`make_golden.py` makes all of these files. It copies `afo.py` into a temporary folder for each case,
replaces the OpenSCAD finder so that nothing is rendered, and runs `main()` there. The original folder
does not change. It also writes the synthetic STL samples in `samples/`.

```
py -3 golden/make_golden.py <folder of parametric-orthosis-demo> <folder of this port>
```

The original prints two lines when OpenSCAD is not found. The port has no renderer and prints two
other lines in their place. The golden test changes these two lines before it compares the output.
All other output is compared as text, after CRLF is changed to LF.

All data is synthetic.
