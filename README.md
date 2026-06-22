# Skydiving Simulation (MTH202) - SI Units

This project is a Go implementation of a skydiving physics problem using the Raylib library for visualization.

## Problem Statement (Converted to SI)

- **Total Weight ($W_{imp}$)**: 160 lbs
- **Total Mass ($m$)**: $\approx 72.52$ kg
- **Gravity ($g$)**: 9.80665 m/s²
- **Initial Conditions**: $v(0) = 0$, Altitude $\approx$ 4,572 m (15,000 ft)
- **Drag Coefficient ($k$)**:
  - $k_{SI} \approx 7.30$ kg/s for $0 \le t < 15$ (Free Fall)
  - $k_{SI} \approx 145.94$ kg/s for $t \ge 15$ (Parachute Open)
- **Governing Equation**: $m \frac{dv}{dt} = mg - kv$

## Questions Answered by Simulation

1. **Velocity and Distance at $t = 20$s**:
   - The simulation captures and displays these values in meters and m/s.
2. **Terminal Velocity Comparison**:
   - Terminal Velocity $v_T = \frac{mg}{k}$.
   - For the parachute phase, $v_T \approx 4.88$ m/s (equivalent to 16 ft/s).

## Controls

- **'U'**: Toggle between SI (meters, kg) and Imperial (feet, slugs) units.
- Close the window to exit.

## How to Run

1. Ensure you have Go installed.
2. Ensure Raylib dependencies are installed.
3. Run:
   ```bash
   go run main.go
   ```
