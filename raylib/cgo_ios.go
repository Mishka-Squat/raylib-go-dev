//go:build ios

package rl

// On iOS raylib draws with Google's ANGLE, OpenGL ES 3.0 over Metal, and UIKit
// calls the program: see SetApp. The headers of ANGLE are in external/angle, the
// frameworks libEGL and libGLESv2 are linked and embedded by the Xcode project.
//
// Build the program with -buildmode=c-archive: main is that of rcore_ios.c.

/*
#cgo CFLAGS: -x objective-c -fobjc-arc -I${SRCDIR}/../external/angle/include
#cgo CFLAGS: -DPLATFORM_IOS -DGRAPHICS_API_OPENGL_ES3 -Wno-deprecated-declarations -Wno-implicit-const-int-float-conversion -Wno-typedef-redefinition
#cgo LDFLAGS: -framework Foundation -framework UIKit -framework QuartzCore -framework CoreGraphics
#cgo !noaudio LDFLAGS: -framework AVFoundation -framework AudioToolbox -framework CoreAudio
*/
import "C"
