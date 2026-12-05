"""Make the golden files of the Go port from the original Python project.

Run from any folder:  py -3 golden/make_golden.py <original folder> <port folder>
The script copies afo.py of the original into a temporary folder for each case, so the
original folder does not change. It writes the synthetic STL samples, golden/cases/*,
golden/validate.json and golden/geometry.json. All data is synthetic.
"""
import contextlib
import io
import json
import os
import shutil
import struct
import sys
import tempfile
from pathlib import Path

sys.dont_write_bytecode = True  # keep the original folder free of new cache files

ORIG = Path(sys.argv[1])
PORT = Path(sys.argv[2])
GOLDEN = PORT / "golden"
SAMPLES = PORT / "samples"


def box_tris(lo, hi):
    (x0, y0, z0), (x1, y1, z1) = lo, hi
    c = [(x, y, z) for x in (x0, x1) for y in (y0, y1) for z in (z0, z1)]
    faces = [(0, 1, 3, 2), (4, 6, 7, 5), (0, 4, 5, 1), (2, 3, 7, 6), (0, 2, 6, 4), (1, 5, 7, 3)]  # outward winding
    t = []
    for a, b, cc, d in faces:
        t += [(c[a], c[b], c[cc]), (c[a], c[cc], c[d])]
    return t


def wedge_tris():
    # Triangular prism: right triangle 30 x 50 in XY, 20 high in Z. Volume 15000 mm3.
    a, b, c = (5, -10, 2), (35, -10, 2), (5, 40, 2)
    A, B, C = [(x, y, z + 20) for x, y, z in (a, b, c)]
    return [(a, c, b), (A, B, C), (a, b, B), (a, B, A), (b, c, C), (b, C, B), (c, a, A), (c, A, C)]


def write_binary(path, tris):
    data = bytearray(b"synthetic demo block".ljust(80, b" "))
    data += struct.pack("<I", len(tris))
    for t in tris:
        data += struct.pack("<3f", 0, 0, 0)
        for v in t:
            data += struct.pack("<3f", *v)
        data += b"\0\0"
    path.write_bytes(bytes(data))


def write_ascii(path, tris):
    lines = ["solid synthetic_wedge"]
    for t in tris:
        lines += ["  facet normal 0 0 0", "    outer loop"]
        lines += [f"      vertex {v[0]} {v[1]} {v[2]}" for v in t]
        lines += ["    endloop", "  endfacet"]
    lines.append("endsolid synthetic_wedge")
    path.write_text("\n".join(lines) + "\n", encoding="ascii", newline="\n")


SAMPLES.mkdir(parents=True, exist_ok=True)
write_binary(SAMPLES / "demo_block.stl", box_tris((-20, -30, 0), (20, 30, 25)))
write_ascii(SAMPLES / "demo_wedge.stl", wedge_tris())
(SAMPLES / "empty.stl").write_bytes(b"")

# name: (args, setup {relative path: sample file})
CASES = {
    "default": ([], {}),
    "sweep": (["--sweep"], {}),
    "sweep_common_scale": (["--sweep", "--common-scale", "--material", "PLA"], {}),
    "size_table": (["--size-table"], {}),
    "report_pp": (["--report"], {}),
    "report_petg_with_stl": (["--report", "--material", "PETG"], {"out/DEMO-M.stl": "demo_block.stl"}),
    "diff_angle": (["--diff", "DEMO-M", "SWEEP-ankle_angle-10"], {}),
    "diff_same": (["--diff", "DEMO-M", "SWEEP-base"], {}),
    "diff_size_vs_large": (["--diff", "SIZE-160", "DEMO-L"], {}),
    "diff_unknown": (["--diff", "DEMO-M", "DEMO-XL"], {}),
    "mass_binary_petg": (["--mass", "samples/demo_block.stl", "--material", "PETG"], {}),
    "mass_ascii_infill": (["--mass", "samples/demo_wedge.stl", "--infill", "20", "--shell-fraction", "0.4"], {}),
    "mass_custom_density": (["--mass", "samples/demo_block.stl", "--density", "1.05", "--infill", "37.5"], {}),
    "mass_missing_file": (["--mass", "samples/no_such.stl"], {}),
    "mass_empty_file": (["--mass", "samples/empty.stl"], {}),
    "bad_infill": (["--infill", "120"], {}),
    "bad_infill_text": (["--infill", "abc"], {}),
    "bad_density": (["--density", "-1"], {}),
    "bad_material": (["--material", "WOOD"], {}),
    "unknown_option": (["--colour"], {}),
}

shutil.rmtree(GOLDEN / "cases", ignore_errors=True)
(GOLDEN / "cases").mkdir(parents=True, exist_ok=True)

for name, (args, setup) in CASES.items():
    with tempfile.TemporaryDirectory() as tmp:
        tmp = Path(tmp)
        shutil.copy(ORIG / "afo.py", tmp / "afo.py")
        shutil.copytree(SAMPLES, tmp / "samples")
        for rel, sample in setup.items():
            (tmp / rel).parent.mkdir(parents=True, exist_ok=True)
            shutil.copy(SAMPLES / sample, tmp / rel)
        before = {p for p in tmp.rglob("*") if p.is_file()}
        sys.path.insert(0, str(tmp))
        sys.modules.pop("afo", None)
        import afo
        afo.find_openscad = lambda: None  # golden runs never render
        out, err = io.StringIO(), io.StringIO()
        cwd = os.getcwd()
        os.chdir(tmp)
        try:
            with contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
                try:
                    code = afo.main(args)
                except SystemExit as e:
                    code = e.code
        finally:
            os.chdir(cwd)
            sys.path.remove(str(tmp))
        files = {}
        for p in sorted(tmp.rglob("*")):
            if p.is_file() and p not in before and "__pycache__" not in p.parts:
                files[p.relative_to(tmp).as_posix()] = p.read_text(encoding="utf-8")
        d = GOLDEN / "cases" / name
        d.mkdir(parents=True)
        (d / "case.json").write_text(json.dumps(
            {"args": args, "setup": setup, "exit": code, "files": sorted(files)}, indent=2) + "\n",
            encoding="utf-8", newline="\n")
        (d / "stdout.txt").write_text(out.getvalue(), encoding="utf-8", newline="\n")
        for rel, text in files.items():
            f = d / "files" / rel
            f.parent.mkdir(parents=True, exist_ok=True)
            f.write_text(text, encoding="utf-8", newline="\n")
        print(name, code, len(files), err.getvalue().strip().splitlines()[-1:])

# Library-level golden: validation of planted defects, geometry of all sets.
sys.path.insert(0, str(ORIG))
sys.modules.pop("afo", None)
import afo  # noqa: E402

M, S = afo.PRESETS["DEMO-M"], afo.PRESETS["DEMO-S"]


def drop(p, k):
    q = dict(p)
    del q[k]
    return q


VALIDATE = {
    "clean_demo_m": M,
    "clean_demo_s_with_options": dict(S, plate_end_wall=8, rim_round=2, strap_slot_offset=-8),
    "foot_length_out_of_range": dict(M, foot_length=500),
    "float_out_of_range": dict(M, wall_thickness=6.5),
    "missing_unknown_type": dict(drop(M, "heel_width"), colour=1, wall_thickness="3"),
    "bool_and_null": dict(M, rim_flare=True, edge_radius=None),
    "slot_count_not_whole": dict(M, strap_slot_count=1.5),
    "bad_choices": dict(M, side="up", foot_plate=2),
    "heel_wider_than_forefoot": dict(M, heel_width=90, forefoot_width=80),
    "calf_too_small": dict(M, calf_circumference=150, ankle_width=60),
    "trimline_above_ankle": dict(M, trimline_height=60, foot_length=150),
    "shell_too_short": dict(M, shell_height=120),
    "wall_too_thick_cannot_fire": dict(M, wall_thickness=6, heel_width=40, forefoot_width=60),
    "slots_do_not_fit": dict(M, shell_height=150, strap_slot_width=50),
    "slots_overlap": dict(M, shell_height=200, strap_slot_count=4, strap_slot_width=50),
    "edge_radius_too_big": dict(M, edge_radius=10, foot_length=130, trimline_height=25),
    "plate_too_short": dict(M, foot_plate="three_quarter", foot_length=120, heel_width=80,
                            forefoot_width=80, trimline_height=10, edge_radius=0),
    "lean_past_plate": dict(M, ankle_angle=15, shell_height=450, foot_length=150),
    "vents_do_not_fit": dict(M, shell_height=125, vent_diameter=12, strap_slot_count=0),
    "vent_rows_overlap": dict(M, vent_rows=4, vent_diameter=12, shell_height=170, strap_slot_count=1),
    "vent_pattern_too_wide": dict(M, vent_cols=4, vent_diameter=12),
    "toe_wall_too_high": dict(M, plate_end_wall=10, trimline_height=10),
    "rim_round_too_big": dict(M, rim_round=3, wall_thickness=3),
    "slot_offset_into_cut": dict(M, strap_slot_offset=10),
    "slot_offset_past_back": dict(M, strap_slot_offset=-10, ankle_width=40, foot_length=120,
                                  heel_width=40, forefoot_width=50, calf_circumference=150),
    "edge_values_at_limits": dict(M, ankle_angle=-15, rim_flare=0, edge_radius=0, vent_rows=0,
                                  strap_slot_count=0, plate_end_wall=0),
}
vcases = [{"name": n, "params": p, "errors": afo.validate(p)} for n, p in VALIDATE.items()]
(GOLDEN / "validate.json").write_text(json.dumps(vcases, indent=2) + "\n", encoding="utf-8", newline="\n")
print("validate cases:", sum(1 for c in vcases if c["errors"]), "with errors of", len(vcases))

geo = []
for n, p in afo.all_sets().items():
    lo, hi = afo.expected_bbox(p)
    geo.append({"name": n, "derived": afo.derived({**afo.OPTIONAL, **p}), "bbox_min": lo, "bbox_max": hi})
for n, extra in (("DEMO-L+rim_round", {"rim_round": 2}), ("DEMO-S+toe_wall", {"plate_end_wall": 8}),
                 ("DEMO-M+lean-15", {"ankle_angle": -15, "rim_round": 2.5})):
    p = dict(afo.PRESETS[n.split("+")[0]], **extra)
    lo, hi = afo.expected_bbox(p)
    geo.append({"name": n, "params": p, "derived": afo.derived({**afo.OPTIONAL, **p}),
                "bbox_min": lo, "bbox_max": hi})
cam = {"presets": afo.common_camera([afo.expected_bbox(p) for p in afo.PRESETS.values()]),
       "tiny_box": afo.common_camera([((0, 0, 0), (10, 10, 10))])}
(GOLDEN / "geometry.json").write_text(json.dumps({"sets": geo, "common_camera": cam}, indent=2) + "\n",
                                      encoding="utf-8", newline="\n")
print("geometry sets:", len(geo), cam)
