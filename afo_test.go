package main

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func demoM() Set { return presetSet("DEMO-M") }

func hasError(errs []string, part string) bool {
	for _, e := range errs {
		if strings.Contains(e, part) {
			return true
		}
	}
	return false
}

func TestPresetsAreValid(t *testing.T) {
	if len(presets) != 3 {
		t.Fatalf("want 3 presets, got %d", len(presets))
	}
	for _, ns := range presets {
		if errs := Validate(ns.Set); len(errs) > 0 {
			t.Errorf("%s: %v", ns.Name, errs)
		}
	}
}

// Each rule: a change that makes it fire. DEMO-M itself must not fire any rule.
func TestRulesFireAndDoNotFire(t *testing.T) {
	tests := []struct {
		rule    string
		changes Set
	}{
		{"is outside", Set{"foot_length": I(500)}},
		{"missing", Set{"heel_width": nil}}, // replaced below by a delete
		{"unknown parameter", Set{"colour": I(1)}},
		{"not a number", Set{"wall_thickness": "3"}},
		{"must be a whole number", Set{"strap_slot_count": F(1.5)}},
		{"must be one of right, left", Set{"side": "up"}},
		{"heel_width must not exceed forefoot_width", Set{"heel_width": I(90), "forefoot_width": I(80)}},
		{"calf too small", Set{"calf_circumference": I(150), "ankle_width": I(60)}},
		{"trimline_height must be below the ankle height", Set{"trimline_height": I(60), "foot_length": I(150)}},
		{"shell_height must exceed ankle height + 50", Set{"shell_height": I(120)}},
		{"strap slots do not fit", Set{"shell_height": I(150), "strap_slot_width": I(50)}},
		{"strap slots overlap", Set{"shell_height": I(200), "strap_slot_count": I(4), "strap_slot_width": I(50)}},
		{"edge_radius does not fit", Set{"edge_radius": I(10), "foot_length": I(130), "trimline_height": I(25)}},
		{"too short to hold the heel", Set{"foot_plate": "three_quarter", "foot_length": I(120), "heel_width": I(80),
			"forefoot_width": I(80), "trimline_height": I(10), "edge_radius": I(0)}},
		{"leans the leg past the end", Set{"ankle_angle": I(15), "shell_height": I(450), "foot_length": I(150)}},
		{"ventilation holes do not fit", Set{"shell_height": I(125), "vent_diameter": I(12), "strap_slot_count": I(0)}},
		{"ventilation rows overlap", Set{"vent_rows": I(4), "vent_diameter": I(12), "shell_height": I(170), "strap_slot_count": I(1)}},
		{"ventilation pattern is too wide", Set{"vent_cols": I(4), "vent_diameter": I(12)}},
		{"plate_end_wall must be lower", Set{"plate_end_wall": I(10), "trimline_height": I(10)}},
		{"rim_round must be less than wall_thickness", Set{"rim_round": I(3), "wall_thickness": I(3)}},
		{"into the anterior cut", Set{"strap_slot_offset": I(10)}},
		{"past the back of the leg cavity", Set{"strap_slot_offset": I(-10), "ankle_width": I(40), "foot_length": I(120),
			"heel_width": I(40), "forefoot_width": I(50), "calf_circumference": I(150)}},
	}
	for _, tc := range tests {
		t.Run(tc.rule, func(t *testing.T) {
			if hasError(Validate(demoM()), tc.rule) {
				t.Errorf("rule %q fires on DEMO-M", tc.rule)
			}
			s := copySet(demoM(), tc.changes)
			if tc.rule == "missing" {
				delete(s, "heel_width")
			}
			if errs := Validate(s); !hasError(errs, tc.rule) {
				t.Errorf("rule %q does not fire: %v", tc.rule, errs)
			}
		})
	}
}

func TestErrorTextMatchesPython(t *testing.T) {
	tests := []struct {
		changes Set
		want    string
	}{
		{Set{"foot_length": I(500)}, "foot_length: 500 is outside 120..320"},
		{Set{"wall_thickness": F(6.5)}, "wall_thickness: 6.5 is outside 2..6"},
		{Set{"ankle_angle": F(-20)}, "ankle_angle: -20.0 is outside -15..15"},
		{Set{"rim_flare": true}, "rim_flare: not a number (True)"},
		{Set{"edge_radius": nil}, "edge_radius: not a number (None)"},
		{Set{"rim_flare": F(math.NaN())}, "rim_flare: not a number (nan)"},
		{Set{"foot_plate": I(2)}, "foot_plate: must be one of full, three_quarter (2)"},
		{Set{"side": "up"}, "side: must be one of right, left ('up')"},
	}
	for _, tc := range tests {
		errs := Validate(copySet(demoM(), tc.changes))
		if len(errs) != 1 || errs[0] != tc.want {
			t.Errorf("got %q, want %q", errs, tc.want)
		}
	}
}

func TestWallRuleCannotFireInsideTheRanges(t *testing.T) {
	// 4 x 6 mm (largest wall) is less than 40 mm (smallest heel), so the rule is a guard only.
	errs := crossChecks(Params{WallThickness: 6, HeelWidth: 20, ForefootWidth: 60, FootLength: 240,
		AnkleWidth: 50, CalfCircumference: 340, ShellHeight: 320, TrimlineHeight: 30, StrapSlotWidth: 30,
		VentDiameter: 8, FootPlate: "full", Side: "right"})
	if !hasError(errs, "wall_thickness is too large") {
		t.Errorf("rule does not fire on a 20 mm heel: %v", errs)
	}
	if hasError(Validate(copySet(demoM(), Set{"wall_thickness": I(6), "heel_width": I(40), "forefoot_width": I(60)})),
		"wall_thickness is too large") {
		t.Error("rule fires inside the ranges")
	}
}

func TestCalfWidthGivesTheCircumference(t *testing.T) {
	d := derive(toParams(demoM()))
	a, b := d.CalfWidth/2, d.CalfDepth/2
	per := math.Pi * (3*(a+b) - math.Sqrt((3*a+b)*(a+3*b)))
	if math.Abs(per-340) > 1e-6 {
		t.Errorf("Ramanujan perimeter %v, want 340", per)
	}
}

func TestOptionalDefaultsKeepTheBox(t *testing.T) {
	plain := expectedBox(demoM())
	explicit := expectedBox(copySet(demoM(), Set{"plate_end_wall": I(0), "rim_round": I(0), "strap_slot_offset": I(0)}))
	if plain != explicit {
		t.Errorf("%v != %v", plain, explicit)
	}
	if expectedBox(copySet(demoM(), Set{"strap_slot_offset": I(-8)})) != plain {
		t.Error("strap_slot_offset changed the box")
	}
}

func TestLeftIsMirrorOfRight(t *testing.T) {
	r := expectedBox(demoM())
	l := expectedBox(copySet(demoM(), Set{"side": "left"}))
	if l.Min[0] != -r.Max[0] || l.Max[0] != -r.Min[0] || l.Min[1] != r.Min[1] || l.Max[2] != r.Max[2] {
		t.Errorf("left %v is not a mirror of right %v", l, r)
	}
}

func TestLeanMovesTheRim(t *testing.T) {
	base := expectedBox(demoM())
	back := expectedBox(copySet(demoM(), Set{"ankle_angle": I(-10)}))
	if back.Min[1] >= base.Min[1] {
		t.Errorf("a negative lean must move the back of the box: %v vs %v", back.Min[1], base.Min[1])
	}
	d := derive(toParams(copySet(demoM(), Set{"ankle_angle": I(10)})))
	if d.legY(d.AnkleZ) != 0 || d.legY(d.AnkleZ+100) <= 0 {
		t.Error("the leg must pivot at the ankle")
	}
}

func TestThreeQuarterPlateIsShorterAndNarrower(t *testing.T) {
	full := expectedBox(demoM())
	tq := expectedBox(copySet(demoM(), Set{"foot_plate": "three_quarter"}))
	if tq.Max[1] >= full.Max[1] {
		t.Errorf("three-quarter plate end %v, full %v", tq.Max[1], full.Max[1])
	}
	p := toParams(copySet(demoM(), Set{"foot_plate": "three_quarter"}))
	lo, hi := plateXRange(p, derive(p))
	p.FootPlate = "full"
	flo, fhi := plateXRange(p, derive(p))
	if lo < flo || hi > fhi {
		t.Errorf("clipped plate %v..%v is wider than full %v..%v", lo, hi, flo, fhi)
	}
}

func TestSweepSets(t *testing.T) {
	sets := sweepSets()
	want := []string{"SWEEP-base", "SWEEP-ankle_angle-m10", "SWEEP-ankle_angle-10", "SWEEP-rim_flare-0",
		"SWEEP-rim_flare-8", "SWEEP-vent_rows-0", "SWEEP-vent_rows-4", "SWEEP-foot_plate-three_quarter", "SWEEP-side-left"}
	if len(sets) != len(want) {
		t.Fatalf("got %d sets", len(sets))
	}
	for i, ns := range sets {
		if ns.Name != want[i] {
			t.Errorf("set %d is %s, want %s", i, ns.Name, want[i])
		}
		if errs := Validate(ns.Set); len(errs) > 0 {
			t.Errorf("%s: %v", ns.Name, errs)
		}
		diff := 0
		for _, k := range paramNames() {
			if !sameValue(withDefaults(ns.Set)[k], withDefaults(demoM())[k]) {
				diff++
			}
		}
		if (i == 0 && diff != 0) || (i > 0 && diff != 1) {
			t.Errorf("%s changes %d values", ns.Name, diff)
		}
	}
}

func TestSizeTable(t *testing.T) {
	valid, failed := sizeTable()
	if len(valid) != 7 || len(failed) != 0 {
		t.Fatalf("got %d valid, %d failed", len(valid), len(failed))
	}
	s := valid[0].Set
	if valid[0].Name != "SIZE-160" || pyRepr(s["forefoot_width"]) != "60.0" || pyRepr(s["heel_width"]) != "41.6" ||
		pyRepr(s["ankle_width"]) != "44.0" || pyRepr(s["foot_length"]) != "160" {
		t.Errorf("SIZE-160 is %v", s)
	}
}

func TestPresetJSONKeepsNumberTypes(t *testing.T) {
	text, err := presetsJSON(presets[:1])
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{`"wall_thickness": "3.0"`, `"foot_length": "170"`, `"side": "left"`} {
		if !strings.Contains(text, part) {
			t.Errorf("missing %s in\n%s", part, text)
		}
	}
	if _, err := presetsJSON([]NamedSet{{"BAD", copySet(demoM(), Set{"foot_length": I(500)})}}); err == nil {
		t.Error("an invalid set was written")
	}
}

func TestPythonNumberText(t *testing.T) {
	tests := []struct{ got, want string }{
		{pyG(170), "170"}, {pyG(41.6), "41.6"}, {pyG(3.5), "3.5"}, {pyG(0), "0"},
		{pyG(1234567), "1.23457e+06"}, {pyG(0.00001), "1e-05"}, {pyG(37.5), "37.5"}, {pyG(0.1 + 0.2), "0.3"},
		{pyRepr(F(3)), "3.0"}, {pyRepr(I(-10)), "-10"}, {pyRepr(F(1e16)), "1e+16"}, {pyRepr("it's"), `"it's"`},
		{fixed(0.125, 2), "0.12"}, {fixed(-0.001, 2), "-0.00"}, {sweepLabel(I(-10)), "m10"},
	}
	for i, tc := range tests {
		if tc.got != tc.want {
			t.Errorf("case %d: got %q, want %q", i, tc.got, tc.want)
		}
	}
	if round1(0.26*160) != 41.6 || round1(0.275*180) != 49.5 {
		t.Error("round1 does not match Python round")
	}
}

func TestDiffIdenticalAndChanged(t *testing.T) {
	same := diffLines("A", demoM(), "B", copySet(demoM(), nil))
	if len(same) != 1 || same[0] != "A -> B: no differences" {
		t.Errorf("got %q", same)
	}
	// 3 and 3.0 are the same value.
	if got := diffLines("A", demoM(), "B", copySet(demoM(), Set{"rim_flare": F(4)})); len(got) != 1 {
		t.Errorf("4 and 4.0 differ: %q", got)
	}
	got := diffLines("A", demoM(), "B", copySet(demoM(), Set{"side": "left"}))
	want := []string{"A -> B: 1 parameter(s) differ", "Parameters:", "  side: right -> left", "Derived values: no change"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got %q", got)
	}
}

func box(lo, hi vec3) []triangle {
	c := []vec3{}
	for _, x := range []float64{lo[0], hi[0]} {
		for _, y := range []float64{lo[1], hi[1]} {
			for _, z := range []float64{lo[2], hi[2]} {
				c = append(c, vec3{x, y, z})
			}
		}
	}
	faces := [][4]int{{0, 1, 3, 2}, {4, 6, 7, 5}, {0, 4, 5, 1}, {2, 3, 7, 6}, {0, 2, 6, 4}, {1, 5, 7, 3}} // outward winding
	var tris []triangle
	for _, f := range faces {
		tris = append(tris, triangle{c[f[0]], c[f[1]], c[f[2]]}, triangle{c[f[0]], c[f[2]], c[f[3]]})
	}
	return tris
}

func writeBinarySTL(t *testing.T, path string, tris []triangle) {
	t.Helper()
	var b bytes.Buffer
	b.Write(make([]byte, 80))
	binary.Write(&b, binary.LittleEndian, uint32(len(tris)))
	for _, tr := range tris {
		binary.Write(&b, binary.LittleEndian, [3]float32{})
		for _, v := range tr {
			binary.Write(&b, binary.LittleEndian, [3]float32{float32(v[0]), float32(v[1]), float32(v[2])})
		}
		b.Write([]byte{0, 0})
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSTLVolumeBinaryAndASCII(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "box.stl")
	writeBinarySTL(t, bin, box(vec3{0, 0, 0}, vec3{10, 20, 30}))
	n, cm3, grams, err := massReport(bin, 1.27)
	if err != nil || n != 12 || math.Abs(cm3-6) > 1e-9 || math.Abs(grams-7.62) > 1e-9 {
		t.Errorf("binary: %d %v %v %v", n, cm3, grams, err)
	}
	n, cm3, _, err = massReport(filepath.Join("samples", "demo_wedge.stl"), 1)
	if err != nil || n != 8 || math.Abs(cm3-15) > 1e-9 {
		t.Errorf("ascii: %d %v %v", n, cm3, err)
	}
	hollow := append(box(vec3{0, 0, 0}, vec3{10, 10, 10}), box(vec3{2, 2, 2}, vec3{8, 8, 8})...)
	// Both boxes have the same winding, so the sum is outer + inner; the original does the same.
	if v := stlVolume(hollow); math.Abs(v-(1000+216)) > 1e-9 && math.Abs(v-(1000-216)) > 1e-9 {
		t.Errorf("hollow volume %v", v)
	}
}

func TestBadSTLVertexIsAnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.stl")
	if err := os.WriteFile(path, []byte("solid x\n vertex 1 2 zz\nendsolid x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := readTriangles(path); err == nil {
		t.Error("want an error for a bad vertex")
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"--mass", path}, ".", &out, &errOut); code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
}

func TestMassWithInfill(t *testing.T) {
	if g := massWithInfill(262.8, 1.27, 20, 0.5); math.Round(g) != 200 {
		t.Errorf("PETG 20 %% infill: %v g, want 200", g)
	}
	if massWithInfill(10, 1, 100, 0.3) != 10 || massWithInfill(10, 1, 0, 0.3) != 3 {
		t.Error("100 % infill must equal the solid mass, 0 % the shell share")
	}
}

func TestCommonCamera(t *testing.T) {
	if _, err := commonCamera(nil); err == nil {
		t.Error("want an error for no boxes")
	}
	if d, _ := commonCamera([]Box{{Max: [3]float64{1, 1, 1}}}); d != 100 {
		t.Errorf("small box gives %d, want 100", d)
	}
}

func TestMissingFileExits2(t *testing.T) {
	_, code, out, _ := runIn(t, "--mass", "samples/nothing.stl")
	if code != 2 || !strings.Contains(out, "No such file: samples/nothing.stl") {
		t.Errorf("exit %d, out %q", code, out)
	}
}

func TestEmptyFileGivesZero(t *testing.T) {
	_, code, out, _ := runIn(t, "--mass", "samples/empty.stl")
	if code != 0 || !strings.Contains(out, "0 triangles, volume 0.0 cm3, mass 0 g") {
		t.Errorf("exit %d, out %q", code, out)
	}
}

func TestBadValuesExit2(t *testing.T) {
	for _, args := range [][]string{
		{"--infill", "120"}, {"--infill", "nan"}, {"--infill", "abc"}, {"--shell-fraction", "2"},
		{"--density", "-1"}, {"--density", "0"}, {"--material", "WOOD"}, {"--mass"},
	} {
		_, code, out, errOut := runIn(t, args...)
		if code != 2 || out != "" || !strings.Contains(errOut, "error:") {
			t.Errorf("%v: exit %d, out %q, err %q", args, code, out, errOut)
		}
	}
}

func TestWrongOptionExits2(t *testing.T) {
	for _, args := range [][]string{{"--colour"}, {"extra"}, {"--s"}, {"--sweep=yes"}, {"demo", "--sweep"}, {"--diff", "A"}} {
		if _, code, _, _ := runIn(t, args...); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
}

func TestOptionAbbreviationAndEquals(t *testing.T) {
	_, code, out, _ := runIn(t, "--mass=samples/demo_block.stl", "--mat", "PETG")
	if code != 0 || !strings.Contains(out, "mass 76 g (PETG, 1.27 g/cm3)") {
		t.Errorf("exit %d, out %q", code, out)
	}
}

func TestHelpExits0(t *testing.T) {
	_, code, out, _ := runIn(t, "--help")
	if code != 0 || !strings.HasPrefix(out, "usage:") {
		t.Errorf("exit %d, out %q", code, out)
	}
}

func TestDiffUnknownExits2(t *testing.T) {
	_, code, out, _ := runIn(t, "--diff", "NOPE", "DEMO-M")
	if code != 2 || !strings.Contains(out, "Unknown parameter set: NOPE. Known sets: DEMO-S, DEMO-M") {
		t.Errorf("exit %d, out %q", code, out)
	}
}

func TestReportRerunIsIdentical(t *testing.T) {
	dir, code, _, _ := runIn(t, "--report")
	first := readText(t, filepath.Join(dir, "out", "report.md"))
	var out bytes.Buffer
	if code != 0 || run([]string{"--report"}, dir, &out, &out) != 0 {
		t.Fatal("report failed")
	}
	if readText(t, filepath.Join(dir, "out", "report.md")) != first {
		t.Error("second report differs")
	}
}

func TestDemoExits0(t *testing.T) {
	dir, code, out, _ := runIn(t, "demo")
	if code != 0 {
		t.Fatalf("demo exit %d", code)
	}
	for _, part := range []string{banner, "Wrote presets/sweep_presets.json (9 sweep sets around DEMO-M, all valid)",
		"DEMO-M -> SWEEP-ankle_angle-10: 1 parameter(s) differ", "samples/demo_block.stl: 12 triangles", noRender1} {
		if !strings.Contains(out, part) {
			t.Errorf("demo output has no %q", part)
		}
	}
	for _, f := range []string{"afo_presets.json", "sweep_presets.json"} {
		if _, err := os.Stat(filepath.Join(dir, "presets", f)); err != nil {
			t.Error(err)
		}
	}
}
