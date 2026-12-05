package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Validate returns the error texts for a parameter set. An empty list means the set is valid.
// The texts are the same as in the original, in the same order.
func Validate(raw Set) []string {
	s := withDefaults(raw)
	var errs []string

	var unknown []string
	for k := range s {
		if !isKnown(k) {
			unknown = append(unknown, k)
		}
	}
	sort.Strings(unknown)
	for _, k := range unknown {
		errs = append(errs, k+": unknown parameter")
	}

	for _, r := range ranges {
		v, ok := s[r.Name]
		if !ok {
			errs = append(errs, r.Name+": missing")
			continue
		}
		n, isNum := v.(Num)
		switch {
		case !isNum || math.IsNaN(n.V) || math.IsInf(n.V, 0):
			errs = append(errs, fmt.Sprintf("%s: not a number (%s)", r.Name, pyRepr(v)))
		case r.WholeNum && n.V != math.Trunc(n.V):
			errs = append(errs, fmt.Sprintf("%s: must be a whole number (%s)", r.Name, pyRepr(v)))
		case n.V < float64(r.Lo) || n.V > float64(r.Hi):
			errs = append(errs, fmt.Sprintf("%s: %s is outside %d..%d", r.Name, pyRepr(v), r.Lo, r.Hi))
		}
	}

	for _, c := range choices {
		v, ok := s[c.Name]
		if !ok {
			errs = append(errs, c.Name+": missing")
			continue
		}
		if t, isText := v.(string); !isText || !contains(c.Options, t) {
			errs = append(errs, fmt.Sprintf("%s: must be one of %s (%s)",
				c.Name, strings.Join(c.Options, ", "), pyRepr(v)))
		}
	}
	if len(errs) > 0 {
		return errs // the cross checks need valid values
	}
	return crossChecks(toParams(s))
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// crossChecks tests that the values of a set fit together.
func crossChecks(p Params) []string {
	d := derive(p)
	var errs []string
	add := func(format string, a ...any) { errs = append(errs, fmt.Sprintf(format, a...)) }

	if p.HeelWidth > p.ForefootWidth {
		add("heel_width must not exceed forefoot_width")
	}
	if d.CalfWidth <= p.AnkleWidth+10 {
		add("calf too small: calf width %s must exceed ankle_width + 10", fixed(d.CalfWidth, 1))
	}
	if p.TrimlineHeight >= d.AnkleZ {
		add("trimline_height must be below the ankle height (%s)", fixed(d.AnkleZ, 1))
	}
	if p.ShellHeight <= d.AnkleZ+50 {
		add("shell_height must exceed ankle height + 50 (%s)", fixed(d.AnkleZ+50, 1))
	}
	if p.WallThickness*4 > p.HeelWidth {
		add("wall_thickness is too large for the heel_width")
	}

	n := p.StrapSlotCount
	if n >= 1 && d.SlotZTop <= d.SlotZBottom {
		add("strap slots do not fit between the ankle and the shell top")
	}
	if n >= 2 {
		pitch := (d.SlotZTop - d.SlotZBottom) / (n - 1)
		if pitch < p.StrapSlotWidth+slotGapMin {
			add("strap slots overlap: pitch %s < slot width + %d", fixed(pitch, 1), slotGapMin)
		}
	}
	if p.EdgeRadius > d.AnkleZ-p.TrimlineHeight-5 {
		add("edge_radius does not fit between the trimline and the ankle")
	}

	threeQuarter := p.FootPlate == "three_quarter"
	plateY := p.FootLength - d.HeelDepth/2
	if threeQuarter {
		plateY = d.PlateEnd
	}
	if threeQuarter && d.PlateEnd < d.HeelDepth/2+10 {
		add("three_quarter foot plate is too short to hold the heel")
	}
	if d.legY(p.ShellHeight) > plateY-10 {
		add("ankle_angle leans the leg past the end of the foot plate")
	}

	rows, cols, vd := p.VentRows, p.VentCols, p.VentDiameter
	if rows >= 1 && cols >= 1 {
		lo, hi := d.VentZLo, d.VentZHi
		if hi < lo {
			add("ventilation holes do not fit between the ankle and the rim")
		} else if rows >= 2 && (hi-lo)/(rows-1) < vd+5 {
			add("ventilation rows overlap: pitch %s < diameter + 5", fixed((hi-lo)/(rows-1), 1))
		}
		halfSpan := (cols-1)/2*d.VentPitchX + vd/2
		if halfSpan > 0.3*legWidthAt(p, d, lo) {
			add("ventilation pattern is too wide for the posterior leaf")
		}
	}

	if p.PlateEndWall >= p.TrimlineHeight {
		add("plate_end_wall must be lower than trimline_height")
	}
	if p.RimRound >= p.WallThickness {
		add("rim_round must be less than wall_thickness")
	}
	if n >= 1 {
		// Slot Y span relative to the leg axis. It must stay in the side flanges of the leaf.
		yFront := slotY + p.StrapSlotOffset + float64(slotGap)/2
		yBack := slotY + p.StrapSlotOffset - float64(slotGap)/2
		zLow := d.SlotZBottom
		if n == 1 {
			zLow = d.SlotZTop
		}
		if yFront > -1 {
			add("strap_slot_offset moves the slots into the anterior cut")
		}
		if yBack < -(legDepthAt(d, zLow)/2 - 2) {
			add("strap_slot_offset moves the slots past the back of the leg cavity")
		}
	}
	return errs
}
