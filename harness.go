// Copyright (C) 2026 Christophe Pallier
//
// SPDX-License-Identifier: Apache-2.0

package main

// Glue between the game and the pgzgo harness: the embedded assets (the
// //go:embed directives must live in this package) and the input helpers the
// game code calls, adapted onto the harness keyboard snapshot.

import (
	"embed"

	"github.com/Zyko0/go-sdl3/sdl"
	"github.com/chrplr/pgzgo"
)

// Assets and Audio are the game's names for the harness drawing surface and mixer.
type Assets = pgzgo.Screen
type Audio = pgzgo.Audio

//go:embed images
var imagesFS embed.FS

//go:embed sounds music
var audioFS embed.FS

// app is the running harness; the input wrappers read from its keyboard snapshot.
var app *pgzgo.App

// padDeadZone is how far the left stick must be pushed to count as a
// direction (the same value as the Volume 2 ports' joystick dead-zone).
const padDeadZone = 0.6

// Held-input helpers mirroring Pygame Zero's keyboard.left / .right / .up /
// .space, each also reading the gamepad: the d-pad or the left stick past the
// dead-zone for directions, A (South) to jump, B (East) to blow an orb.
func keyLeft() bool {
	return app.Keyboard.Held(sdl.SCANCODE_LEFT) || app.Gamepad.Left() || app.Gamepad.AxisX() <= -padDeadZone
}
func keyRight() bool {
	return app.Keyboard.Held(sdl.SCANCODE_RIGHT) || app.Gamepad.Right() || app.Gamepad.AxisX() >= padDeadZone
}
func keyUp() bool {
	return app.Keyboard.Held(sdl.SCANCODE_UP) || app.Gamepad.Up() || app.Gamepad.AxisY() <= -padDeadZone ||
		app.Gamepad.Button0()
}
func keySpace() bool { return app.Keyboard.Held(sdl.SCANCODE_SPACE) || app.Gamepad.Button1() }

// spacePressed reports whether a fire key — Space, Enter or gamepad B — was
// just pressed this frame (rising edge).
func spacePressed() bool {
	return app.Keyboard.Pressed(sdl.SCANCODE_SPACE) ||
		app.Keyboard.Pressed(sdl.SCANCODE_RETURN) ||
		app.Keyboard.Pressed(sdl.SCANCODE_KP_ENTER) ||
		app.Gamepad.Button1Pressed()
}

// startPressed reports a fresh press of a start key on the title and game-over
// screens: the fire keys, or either gamepad face button.
func startPressed() bool { return spacePressed() || app.Gamepad.Button0Pressed() }
