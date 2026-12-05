package main

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// readText reads a text file and changes CRLF to LF, so git line-end changes do not matter.
func readText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// copyDir copies the files of src into dst.
func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

// runIn runs the program in a new temp folder that holds a copy of samples/.
func runIn(t *testing.T, args ...string) (dir string, code int, stdout, stderr string) {
	t.Helper()
	dir = t.TempDir()
	copyDir(t, "samples", filepath.Join(dir, "samples"))
	var out, errOut bytes.Buffer
	code = run(args, dir, &out, &errOut)
	return dir, code, out.String(), errOut.String()
}

type goldenCase struct {
	Args  []string          `json:"args"`
	Setup map[string]string `json:"setup"`
	Exit  int               `json:"exit"`
	Files []string          `json:"files"`
}

// portStdout changes the two "OpenSCAD was not found" lines of the original into the port lines.
func portStdout(original string) string {
	original = strings.Replace(original,
		"OpenSCAD was not found on this computer. No PNG or STL was rendered.\n", noRender1+"\n", 1)
	return strings.Replace(original,
		"Install OpenSCAD or set the OPENSCAD variable to its path, then run this again.\n", noRender2+"\n", 1)
}

func TestGoldenCases(t *testing.T) {
	entries, err := os.ReadDir(filepath.Join("golden", "cases"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) < 3 {
		t.Fatalf("want 3 or more golden cases, got %d", len(entries))
	}
	for _, e := range entries {
		name := e.Name()
		t.Run(name, func(t *testing.T) {
			caseDir := filepath.Join("golden", "cases", name)
			var gc goldenCase
			if err := json.Unmarshal([]byte(readText(t, filepath.Join(caseDir, "case.json"))), &gc); err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			copyDir(t, "samples", filepath.Join(dir, "samples"))
			for rel, sample := range gc.Setup {
				target := filepath.Join(dir, filepath.FromSlash(rel))
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					t.Fatal(err)
				}
				data, err := os.ReadFile(filepath.Join("samples", sample))
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(target, data, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			var out bytes.Buffer
			code := run(gc.Args, dir, &out, io.Discard)
			if code != gc.Exit {
				t.Errorf("exit code %d, want %d", code, gc.Exit)
			}
			want := portStdout(readText(t, filepath.Join(caseDir, "stdout.txt")))
			if got := out.String(); got != want {
				t.Errorf("stdout differs\n--- got ---\n%s\n--- want ---\n%s", got, want)
			}
			for _, rel := range gc.Files {
				got := readText(t, filepath.Join(dir, filepath.FromSlash(rel)))
				want := readText(t, filepath.Join(caseDir, "files", filepath.FromSlash(rel)))
				if got != want {
					t.Errorf("%s differs\n--- got ---\n%s\n--- want ---\n%s", rel, got, want)
				}
			}
		})
	}
}

// decodeSet turns JSON parameters into a Set. Number text keeps its type: 3 is whole, 3.0 is decimal.
func decodeSet(t *testing.T, raw json.RawMessage) Set {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		t.Fatal(err)
	}
	s := Set{}
	for k, v := range m {
		if n, ok := v.(json.Number); ok {
			f, err := n.Float64()
			if err != nil {
				t.Fatal(err)
			}
			s[k] = Num{V: f, Float: strings.ContainsAny(n.String(), ".eE")}
		} else {
			s[k] = v
		}
	}
	return s
}

func TestGoldenValidate(t *testing.T) {
	var cases []struct {
		Name   string          `json:"name"`
		Params json.RawMessage `json:"params"`
		Errors []string        `json:"errors"`
	}
	if err := json.Unmarshal([]byte(readText(t, filepath.Join("golden", "validate.json"))), &cases); err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			got := Validate(decodeSet(t, c.Params))
			if len(got) == 0 && len(c.Errors) == 0 {
				return
			}
			if !reflect.DeepEqual(got, c.Errors) {
				t.Errorf("errors\n got  %q\n want %q", got, c.Errors)
			}
		})
	}
}

func near(a, b float64) bool {
	return math.Abs(a-b) <= 1e-9*math.Max(1, math.Abs(b))
}

func TestGoldenGeometry(t *testing.T) {
	var g struct {
		Sets []struct {
			Name    string             `json:"name"`
			Params  json.RawMessage    `json:"params"`
			Derived map[string]float64 `json:"derived"`
			BboxMin [3]float64         `json:"bbox_min"`
			BboxMax [3]float64         `json:"bbox_max"`
		} `json:"sets"`
		CommonCamera map[string]int `json:"common_camera"`
	}
	if err := json.Unmarshal([]byte(readText(t, filepath.Join("golden", "geometry.json"))), &g); err != nil {
		t.Fatal(err)
	}
	all := allSets()
	if len(g.Sets) != len(all)+3 {
		t.Errorf("golden has %d sets, port has %d + 3", len(g.Sets), len(all))
	}
	for _, c := range g.Sets {
		t.Run(c.Name, func(t *testing.T) {
			s, ok := findSet(all, c.Name)
			if len(c.Params) > 0 {
				s, ok = decodeSet(t, c.Params), true
			}
			if !ok {
				t.Fatalf("set %s is not in the port", c.Name)
			}
			list := derive(toParams(s)).List()
			if len(list) != len(c.Derived) {
				t.Errorf("%d derived values, want %d", len(list), len(c.Derived))
			}
			for _, dv := range list {
				if want, ok := c.Derived[dv.Name]; !ok || !near(dv.Value, want) {
					t.Errorf("%s = %v, want %v", dv.Name, dv.Value, want)
				}
			}
			box := expectedBox(s)
			for i := 0; i < 3; i++ {
				if !near(box.Min[i], c.BboxMin[i]) || !near(box.Max[i], c.BboxMax[i]) {
					t.Errorf("box %v, want %v %v", box, c.BboxMin, c.BboxMax)
					break
				}
			}
		})
	}
	var boxes []Box
	for _, ns := range presets {
		boxes = append(boxes, expectedBox(ns.Set))
	}
	if d, _ := commonCamera(boxes); d != g.CommonCamera["presets"] {
		t.Errorf("common camera %d, want %d", d, g.CommonCamera["presets"])
	}
	if d, _ := commonCamera([]Box{{Max: [3]float64{10, 10, 10}}}); d != g.CommonCamera["tiny_box"] {
		t.Errorf("tiny box camera %d, want %d", d, g.CommonCamera["tiny_box"])
	}
}
