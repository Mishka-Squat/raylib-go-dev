//go:build ios

package rl

/*
#include <stdbool.h>
*/
import "C"

// App is a program that the system calls: on iOS there is no loop of its own.
// All functions are called on the main thread, the one of UIKit and of raylib.
type App struct {
	// Ready is called once, when InitWindow can be called.
	Ready func()
	// Update makes one frame, up to EndDrawing. The display calls it, so no
	// target FPS is needed. After resized the window has a new size, and
	// IsWindowResized is true in this frame. The last call before the app goes
	// to the background has IsWindowFocused false.
	Update func(resized bool)
	// Destroy is called before the app is terminated, if the system does tell.
	Destroy func()
}

var app App

// SetApp sets the functions that the system calls. The main function of a
// c-archive does not run, so call SetApp from an init function.
func SetApp(a App) {
	app = a
}

//export ios_ready
func ios_ready() {
	if app.Ready != nil {
		app.Ready()
	}
}

//export ios_update
func ios_update(resized C.bool) {
	if app.Update != nil {
		app.Update(bool(resized))
	}
}

//export ios_destroy
func ios_destroy() {
	if app.Destroy != nil {
		app.Destroy()
	}
}
