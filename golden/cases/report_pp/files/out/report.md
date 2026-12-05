# AFO parameter report

Demonstration only. Not a medical device. Not for patient use. All data is synthetic.

Mass material: PP (0.90 g/cm3). Volume and mass come from the rendered STL files; without OpenSCAD the cells say "not rendered".

## Parameters

| Parameter | DEMO-S | DEMO-M | DEMO-L |
|---|---|---|---|
| foot_length | 170 | 240 | 290 |
| forefoot_width | 66 | 90 | 108 |
| heel_width | 46 | 62 | 74 |
| ankle_width | 48 | 66 | 80 |
| calf_circumference | 220 | 340 | 410 |
| shell_height | 200 | 320 | 390 |
| wall_thickness | 3 | 3.5 | 4.5 |
| trimline_height | 20 | 30 | 40 |
| strap_slot_count | 1 | 2 | 3 |
| strap_slot_width | 25 | 30 | 38 |
| ankle_angle | 0 | 0 | 5 |
| rim_flare | 3 | 4 | 5 |
| edge_radius | 4 | 5 | 6 |
| vent_rows | 2 | 3 | 4 |
| vent_cols | 1 | 2 | 2 |
| vent_diameter | 6 | 8 | 10 |
| plate_end_wall | 0 | 0 | 0 |
| rim_round | 0 | 0 | 0 |
| strap_slot_offset | 0 | 0 | 0 |
| side | left | right | right |
| foot_plate | three_quarter | full | full |

## Derived values (mm; lean is tan of ankle_angle)

| Value | DEMO-S | DEMO-M | DEMO-L |
|---|---|---|---|
| ankle_z | 51.00 | 72.00 | 87.00 |
| heel_depth | 50.60 | 68.20 | 81.40 |
| ankle_depth | 40.80 | 56.10 | 68.00 |
| forefoot_depth | 39.60 | 54.00 | 64.80 |
| forefoot_y | 124.90 | 178.90 | 216.90 |
| forefoot_shift | 5.28 | 7.20 | 8.64 |
| calf_width | 75.58 | 116.81 | 140.86 |
| calf_depth | 64.24 | 99.29 | 119.73 |
| calf_z | 185.00 | 305.00 | 375.00 |
| lean | 0.00 | 0.00 | 0.09 |
| plate_end | 102.20 | 145.90 | 176.80 |
| slot_z_top | 172.50 | 290.00 | 356.00 |
| slot_z_bottom | 83.50 | 107.00 | 126.00 |
| vent_pitch_x | 12.00 | 14.00 | 16.00 |
| vent_z_lo | 79.00 | 101.00 | 117.00 |
| vent_z_hi | 162.00 | 281.00 | 350.00 |

## Bounding box, volume and mass

| Item | DEMO-S | DEMO-M | DEMO-L |
|---|---|---|---|
| bbox min x, y, z (mm) | -43.8, -38.1, -3.0 | -65.9, -57.1, -3.5 | -79.9, -45.2, -4.5 |
| bbox max x, y, z (mm) | 43.8, 102.2, 200.0 | 65.9, 209.4, 320.0 | 79.9, 253.8, 390.0 |
| envelope (mm) | 88 x 140 x 203 | 132 x 267 x 324 | 160 x 299 x 394 |
| volume | not rendered | not rendered | not rendered |
| mass (PP) | not rendered | not rendered | not rendered |
