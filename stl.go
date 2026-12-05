package main

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type vec3 [3]float64

type triangle [3]vec3

// readTriangles reads an ASCII or binary STL file.
// A file is binary when its triangle count matches its length exactly.
func readTriangles(path string) ([]triangle, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) >= 84 {
		count := int64(binary.LittleEndian.Uint32(data[80:84]))
		if 84+count*50 == int64(len(data)) {
			tris := make([]triangle, count)
			for i := range tris {
				off := 84 + i*50 + 12 // skip the normal
				for v := 0; v < 3; v++ {
					for a := 0; a < 3; a++ {
						bits := binary.LittleEndian.Uint32(data[off+v*12+a*4:])
						tris[i][v][a] = float64(math.Float32frombits(bits))
					}
				}
			}
			return tris, nil
		}
	}
	var verts []vec3
	for _, line := range strings.FieldsFunc(string(data), isLineBreak) {
		parts := strings.Fields(line)
		if len(parts) == 0 || parts[0] != "vertex" {
			continue
		}
		if len(parts) < 4 {
			return nil, fmt.Errorf("%s: vertex line needs three numbers: %q", path, line)
		}
		var v vec3
		for a := 0; a < 3; a++ {
			f, err := strconv.ParseFloat(parts[1+a], 64)
			if err != nil {
				return nil, fmt.Errorf("%s: bad vertex value %q", path, parts[1+a])
			}
			v[a] = f
		}
		verts = append(verts, v)
	}
	var tris []triangle
	for i := 0; i+2 < len(verts); i += 3 {
		tris = append(tris, triangle{verts[i], verts[i+1], verts[i+2]})
	}
	return tris, nil
}

func isLineBreak(r rune) bool {
	switch r {
	case '\n', '\r', '\v', '\f', 0x1c, 0x1d, 0x1e:
		return true
	}
	return false
}

// stlVolume is the volume in mm3 of a closed mesh: the sum of signed tetrahedra from the origin.
func stlVolume(tris []triangle) float64 {
	total := 0.0
	for _, t := range tris {
		a, b, c := t[0], t[1], t[2]
		total += a[0]*(b[1]*c[2]-b[2]*c[1]) -
			a[1]*(b[0]*c[2]-b[2]*c[0]) +
			a[2]*(b[0]*c[1]-b[1]*c[0])
	}
	return math.Abs(total) / 6
}

// massReport returns the triangle count, the volume in cm3 and the mass in g.
func massReport(path string, density float64) (int, float64, float64, error) {
	tris, err := readTriangles(path)
	if err != nil {
		return 0, 0, 0, err
	}
	cm3 := stlVolume(tris) / 1000
	return len(tris), cm3, cm3 * density, nil
}

// massWithInfill is a rough printed mass in g: the shell share is solid, the rest is filled at infillPct.
func massWithInfill(volumeCm3, density, infillPct, shellFraction float64) float64 {
	return density * volumeCm3 * (shellFraction + (1-shellFraction)*infillPct/100)
}
