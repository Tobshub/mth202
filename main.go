package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	screenWidth  = 800
	screenHeight = 600

	// SI Conversion factors
	ftToM      = 0.3048
	mToFt      = 1.0 / ftToM
	slugToKg   = 14.5939
	kgToSlug   = 1.0 / slugToKg
	lbToN      = 4.44822
	nToLb      = 1.0 / lbToN

	// Original Imperial Parameters
	weightSkydiverImp = 125.0
	weightEquipImp    = 35.0
	totalWeightImp    = weightSkydiverImp + weightEquipImp // 160 lbs
	gravityImp        = 32.2
	massImp           = totalWeightImp / gravityImp // slugs

	// Internal simulation uses SI
	gravity  = 9.80665 // m/s^2
	mass     = massImp * slugToKg
	weightSI = mass * gravity

	kFreefall  = 0.5 * slugToKg
	kParachute = 10.0 * slugToKg

	parachuteTime = 15.0
	targetTime    = 20.0

	initialAltitudeSI = 15000.0 * ftToM // meters
)

type SimulationState struct {
	time           float64
	velocity       float64 // m/s
	distanceFallen float64 // m
	capturedV20    float64 // m/s
	capturedD20    float64 // m
	captured       bool
	useImperial    bool
}

type Cloud struct {
	pos  rl.Vector2
	size float32
}

func main() {
	rl.InitWindow(screenWidth, screenHeight, "Skydiving Simulation - MTH202")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	state := SimulationState{
		useImperial: false, // Default to SI as requested previously
	}

	clouds := make([]Cloud, 10)
	for i := range clouds {
		clouds[i] = Cloud{
			pos:  rl.NewVector2(float32(rl.GetRandomValue(0, screenWidth)), float32(rl.GetRandomValue(0, screenHeight))),
			size: float32(rl.GetRandomValue(40, 100)),
		}
	}

	for !rl.WindowShouldClose() {
		// Update
		dt := float64(rl.GetFrameTime())

		if rl.IsKeyPressed(rl.KeyU) {
			state.useImperial = !state.useImperial
		}

		k := kFreefall
		if state.time >= parachuteTime {
			k = kParachute
		}

		dv := (gravity - (k/mass)*state.velocity) * dt
		state.velocity += dv
		state.distanceFallen += state.velocity * dt
		state.time += dt

		if state.time >= targetTime && !state.captured {
			state.capturedV20 = state.velocity
			state.capturedD20 = state.distanceFallen
			state.captured = true
		}

		for i := range clouds {
			clouds[i].pos.Y -= float32(state.velocity * dt * 5)
			if clouds[i].pos.Y < -100 {
				clouds[i].pos.Y = screenHeight + 100
				clouds[i].pos.X = float32(rl.GetRandomValue(0, screenWidth))
			}
		}

		// Draw
		rl.BeginDrawing()
		rl.ClearBackground(rl.SkyBlue)

		for _, cloud := range clouds {
			rl.DrawCircleV(cloud.pos, cloud.size, rl.Fade(rl.White, 0.8))
			rl.DrawCircle(int32(cloud.pos.X)+20, int32(cloud.pos.Y)+10, cloud.size*0.8, rl.Fade(rl.White, 0.8))
			rl.DrawCircle(int32(cloud.pos.X)-20, int32(cloud.pos.Y)+10, cloud.size*0.8, rl.Fade(rl.White, 0.8))
		}

		skydiverX := int32(screenWidth / 2)
		skydiverY := int32(screenHeight / 3)

		if state.time < parachuteTime {
			rl.DrawRectangle(skydiverX-10, skydiverY-5, 20, 10, rl.Maroon)
			rl.DrawCircle(skydiverX+12, skydiverY, 5, rl.Pink)
		} else {
			rl.DrawCircleSector(rl.NewVector2(float32(skydiverX), float32(skydiverY-40)), 40, 180, 360, 20, rl.Yellow)
			rl.DrawLine(skydiverX, skydiverY, skydiverX-35, skydiverY-40, rl.Black)
			rl.DrawLine(skydiverX, skydiverY, skydiverX+35, skydiverY-40, rl.Black)
			rl.DrawRectangle(skydiverX-5, skydiverY, 10, 20, rl.Maroon)
			rl.DrawCircle(skydiverX, skydiverY-5, 5, rl.Pink)
		}

		// Unit-aware formatting
		distLabel := "m"
		velLabel := "m/s"
		massLabel := "kg"
		altVal := math.Max(0, initialAltitudeSI-state.distanceFallen)
		velVal := state.velocity
		distVal := state.distanceFallen
		massVal := mass
		termV := weightSI / k

		if state.useImperial {
			distLabel = "ft"
			velLabel = "ft/s"
			massLabel = "slugs"
			altVal *= mToFt
			velVal *= mToFt
			distVal *= mToFt
			massVal *= kgToSlug
			termV *= mToFt
		}

		// HUD
		rl.DrawRectangle(10, 10, 300, 260, rl.Fade(rl.Black, 0.5))
		rl.DrawText(fmt.Sprintf("Time: %.2f s", state.time), 20, 20, 20, rl.White)
		rl.DrawText(fmt.Sprintf("Velocity: %.2f %s", velVal, velLabel), 20, 50, 20, rl.White)
		rl.DrawText(fmt.Sprintf("Dist Fallen: %.2f %s", distVal, distLabel), 20, 80, 20, rl.White)
		rl.DrawText(fmt.Sprintf("Altitude: %.2f %s", altVal, distLabel), 20, 110, 20, rl.White)
		rl.DrawText(fmt.Sprintf("Mass: %.2f %s", massVal, massLabel), 20, 140, 18, rl.LightGray)
		rl.DrawText(fmt.Sprintf("Terminal V: %.2f %s", termV, velLabel), 20, 170, 18, rl.Yellow)

		if state.time < parachuteTime {
			rl.DrawText("PHASE: FREE FALL", 20, 200, 18, rl.Orange)
		} else {
			rl.DrawText("PHASE: PARACHUTE OPEN", 20, 200, 18, rl.Green)
		}
		rl.DrawText("Press 'U' to toggle units", 20, 230, 16, rl.RayWhite)

		// Results at t=20
		if state.captured {
			resV := state.capturedV20
			resD := state.capturedD20
			resTerm := (weightSI / kParachute)
			if state.useImperial {
				resV *= mToFt
				resD *= mToFt
				resTerm *= mToFt
			}

			rl.DrawRectangle(screenWidth-320, 10, 310, 140, rl.Fade(rl.RayWhite, 0.9))
			header := "Results at t = 20s (SI):"
			if state.useImperial {
				header = "Results at t = 20s (Imp):"
			}
			rl.DrawText(header, screenWidth-310, 20, 20, rl.Black)
			rl.DrawText(fmt.Sprintf("Velocity: %.2f %s", resV, velLabel), screenWidth-310, 50, 20, rl.DarkBlue)
			rl.DrawText(fmt.Sprintf("Dist Fallen: %.2f %s", resD, distLabel), screenWidth-310, 80, 20, rl.DarkBlue)
			rl.DrawText(fmt.Sprintf("Terminal V: %.2f %s", resTerm, velLabel), screenWidth-310, 110, 16, rl.DarkGray)
			
			if math.Abs(resV - resTerm) < 0.1 {
				rl.DrawText("Velocity reached terminal!", screenWidth-310, 130, 16, rl.DarkGreen)
			}
		}

		rl.EndDrawing()
	}
}
