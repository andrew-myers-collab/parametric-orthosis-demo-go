package main

import (
	"errors"
	"math"
	"sort"
)

const (
	calfRatio     = 0.85
	forefootShift = 0.08 // medial forefoot shift / forefoot width
	flareZone     = 15   // height of the flared rim zone
	slotGapMin    = 10   // minimum solid material between two strap slots
	slotY         = -11  // strap slot center in Y, just behind the anterior cut
	slotGap       = 5    // strap slot size along Y
)

// Params is a valid parameter set as typed values. Lengths in mm, angles in degrees.
type Params struct {
	FootLength, ForefootWidth, HeelWidth, AnkleWidth, CalfCircumference, ShellHeight float64
	WallThickness, TrimlineHeight, StrapSlotCount, StrapSlotWidth, AnkleAngle        float64
	RimFlare, EdgeRadius, VentRows, VentCols, VentDiameter                           float64
	PlateEndWall, RimRound, StrapSlotOffset                                          float64
	Side, FootPlate                                                                  string
}

// toParams reads a set into Params. Call it only after Validate found no type errors.
func toParams(s Set) Params {
	s = withDefaults(s)
	num := func(name string) float64 {
		if n, ok := s[name].(Num); ok {
			return n.V
		}
		return 0
	}
	str := func(name string) string {
		t, _ := s[name].(string)
		return t
	}
	return Params{
		FootLength: num("foot_length"), ForefootWidth: num("forefoot_width"),
		HeelWidth: num("heel_width"), AnkleWidth: num("ankle_width"),
		CalfCircumference: num("calf_circumference"), ShellHeight: num("shell_height"),
		WallThickness: num("wall_thickness"), TrimlineHeight: num("trimline_height"),
		StrapSlotCount: num("strap_slot_count"), StrapSlotWidth: num("strap_slot_width"),
		AnkleAngle: num("ankle_angle"), RimFlare: num("rim_flare"), EdgeRadius: num("edge_radius"),
		VentRows: num("vent_rows"), VentCols: num("vent_cols"), VentDiameter: num("vent_diameter"),
		PlateEndWall: num("plate_end_wall"), RimRound: num("rim_round"),
		StrapSlotOffset: num("strap_slot_offset"),
		Side:            str("side"), FootPlate: str("foot_plate"),
	}
}

// Derived holds the values that follow from the parameters.
type Derived struct {
	AnkleZ, HeelDepth, AnkleDepth, ForefootDepth, ForefootY, ForefootShift float64
	CalfWidth, CalfDepth, CalfZ, Lean, PlateEnd                            float64
	SlotZTop, SlotZBottom, VentPitchX, VentZLo, VentZHi                    float64
}

// namedValue is one derived value with its report name.
type namedValue struct {
	Name  string
	Value float64
}

// List returns the derived values in report order.
func (d Derived) List() []namedValue {
	return []namedValue{
		{"ankle_z", d.AnkleZ}, {"heel_depth", d.HeelDepth}, {"ankle_depth", d.AnkleDepth},
		{"forefoot_depth", d.ForefootDepth}, {"forefoot_y", d.ForefootY},
		{"forefoot_shift", d.ForefootShift}, {"calf_width", d.CalfWidth},
		{"calf_depth", d.CalfDepth}, {"calf_z", d.CalfZ}, {"lean", d.Lean},
		{"plate_end", d.PlateEnd}, {"slot_z_top", d.SlotZTop}, {"slot_z_bottom", d.SlotZBottom},
		{"vent_pitch_x", d.VentPitchX}, {"vent_z_lo", d.VentZLo}, {"vent_z_hi", d.VentZHi},
	}
}

// derive computes the derived values. Variables (not constants) keep each step in float64,
// so the results match the original bit for bit where the math library agrees.
func derive(p Params) Derived {
	k := float64(calfRatio)
	pi := math.Pi
	calfWidth := p.CalfCircumference / (pi / 2 * (3*(1+k) - math.Sqrt((3+k)*(1+3*k))))
	heelDepth := p.HeelWidth * 1.1
	ankleZ := 0.3 * p.FootLength
	forefootDepth := p.ForefootWidth * 0.6
	calfZ := p.ShellHeight - flareZone
	vd := p.VentDiameter
	return Derived{
		AnkleZ:        ankleZ,
		HeelDepth:     heelDepth,
		AnkleDepth:    p.AnkleWidth * 0.85,
		ForefootDepth: forefootDepth,
		ForefootY:     p.FootLength - heelDepth/2 - forefootDepth/2,
		ForefootShift: forefootShift * p.ForefootWidth,
		CalfWidth:     calfWidth,
		CalfDepth:     calfWidth * k,
		CalfZ:         calfZ,
		Lean:          math.Tan(p.AnkleAngle * (pi / 180)),
		PlateEnd:      0.75*p.FootLength - heelDepth/2,
		SlotZTop:      p.ShellHeight - 15 - p.StrapSlotWidth/2,
		SlotZBottom:   ankleZ + 20 + p.StrapSlotWidth/2,
		VentPitchX:    vd + 6,
		VentZLo:       ankleZ + 25 + vd/2,
		VentZHi:       calfZ - 20 - vd/2,
	}
}

// legY is the Y of the leg axis at height z. The leg pivots at the ankle.
func (d Derived) legY(z float64) float64 {
	if z > d.AnkleZ {
		return d.Lean * (z - d.AnkleZ)
	}
	return 0
}

// legWidthAt is the inner leg width at height z between the ankle and the calf ring.
func legWidthAt(p Params, d Derived, z float64) float64 {
	f := (z - d.AnkleZ) / (d.CalfZ - d.AnkleZ)
	return p.AnkleWidth + (d.CalfWidth-p.AnkleWidth)*f
}

// legDepthAt is the inner leg depth (Y) at height z between the ankle and the calf ring.
func legDepthAt(d Derived, z float64) float64 {
	f := (z - d.AnkleZ) / (d.CalfZ - d.AnkleZ)
	return d.AnkleDepth + (d.CalfDepth-d.AnkleDepth)*f
}

type point struct{ X, Y float64 }

// ellipse returns n points on an ellipse with center (cx, cy) and half axes a, b.
func ellipse(cx, cy, a, b float64, n int) []point {
	pts := make([]point, n)
	for i := range pts {
		t := 2 * math.Pi * float64(i) / float64(n)
		pts[i] = point{cx + a*math.Cos(t), cy + b*math.Sin(t)}
	}
	return pts
}

func cross(o, a, b point) float64 {
	return (a.X-o.X)*(b.Y-o.Y) - (a.Y-o.Y)*(b.X-o.X)
}

// convexHull is a monotone chain hull, counter-clockwise.
func convexHull(in []point) []point {
	pts := append([]point{}, in...)
	sort.Slice(pts, func(i, j int) bool {
		if pts[i].X != pts[j].X {
			return pts[i].X < pts[j].X
		}
		return pts[i].Y < pts[j].Y
	})
	uniq := pts[:0]
	for i, pt := range pts {
		if i == 0 || pt != uniq[len(uniq)-1] {
			uniq = append(uniq, pt)
		}
	}
	half := func(seq []point) []point {
		var h []point
		for _, pt := range seq {
			for len(h) >= 2 && cross(h[len(h)-2], h[len(h)-1], pt) <= 0 {
				h = h[:len(h)-1]
			}
			h = append(h, pt)
		}
		if len(h) == 0 {
			return h
		}
		return h[:len(h)-1]
	}
	rev := make([]point, len(uniq))
	for i, pt := range uniq {
		rev[len(uniq)-1-i] = pt
	}
	return append(half(uniq), half(rev)...)
}

// clipBelow clips a convex polygon to y <= yMax.
func clipBelow(poly []point, yMax float64) []point {
	var out []point
	for i, a := range poly {
		b := poly[(i+1)%len(poly)]
		if a.Y <= yMax {
			out = append(out, a)
		}
		if (a.Y-yMax)*(b.Y-yMax) < 0 {
			t := (yMax - a.Y) / (b.Y - a.Y)
			out = append(out, point{a.X + t*(b.X-a.X), yMax})
		}
	}
	return out
}

// plateXRange is the X range of the sole plate (right side), after the three-quarter cut.
func plateXRange(p Params, d Derived) (float64, float64) {
	w := p.WallThickness
	pts := append(ellipse(0, 0, p.HeelWidth/2+w, d.HeelDepth/2+w, 720),
		ellipse(-d.ForefootShift, d.ForefootY, p.ForefootWidth/2+w, d.ForefootDepth/2+w, 720)...)
	if p.FootPlate == "three_quarter" {
		pts = clipBelow(convexHull(pts), d.PlateEnd)
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, pt := range pts {
		lo = math.Min(lo, pt.X)
		hi = math.Max(hi, pt.X)
	}
	return lo, hi
}

// Box is an axis-aligned bounding box in mm.
type Box struct {
	Min, Max [3]float64
}

// expectedBox returns the bounding box of the shell for a valid set.
func expectedBox(s Set) Box {
	p := toParams(s)
	d := derive(p)
	w, h, flare, rr := p.WallThickness, p.ShellHeight, p.RimFlare, p.RimRound
	plateLo, plateHi := plateXRange(p, d)
	legHalf := math.Max(math.Max(d.CalfWidth+2*flare, p.AnkleWidth), p.HeelWidth)/2 + w
	xLo, xHi := math.Min(-legHalf, plateLo), math.Max(legHalf, plateHi)
	if p.Side == "left" {
		xLo, xHi = -xHi, -xLo
	}
	rings := [][2]float64{
		{0, d.HeelDepth}, {0, d.AnkleDepth},
		{d.legY(d.CalfZ), d.CalfDepth},
		{d.legY(h - rr), d.CalfDepth + 2*flare},
		{d.legY(h), d.CalfDepth + 2*flare - 2*rr},
	}
	// The toe wall sits inside the plate outline and below the trimline, and the slot
	// offset only moves holes inside the shell, so neither changes the box.
	yMin := math.Inf(1)
	for _, r := range rings {
		yMin = math.Min(yMin, r[0]-r[1]/2)
	}
	yMin -= w
	yPlate := p.FootLength - d.HeelDepth/2 + w
	if p.FootPlate == "three_quarter" {
		yPlate = d.PlateEnd
	}
	yMax := math.Max(yPlate, d.legY(h))
	return Box{Min: [3]float64{xLo, yMin, -w}, Max: [3]float64{xHi, yMax, h}}
}

// commonCamera is the camera distance in mm that fits the largest box:
// 2.2 x the largest diagonal, rounded half to even, at least 100.
func commonCamera(boxes []Box) (int, error) {
	if len(boxes) == 0 {
		return 0, errors.New("common_camera needs at least one bounding box")
	}
	diag := 0.0
	for _, b := range boxes {
		dx, dy, dz := b.Max[0]-b.Min[0], b.Max[1]-b.Min[1], b.Max[2]-b.Min[2]
		diag = math.Max(diag, math.Sqrt(dx*dx+dy*dy+dz*dz))
	}
	return max(100, int(math.RoundToEven(2.2*diag))), nil
}
