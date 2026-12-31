# ANGLE headers for iOS

`include` holds the EGL and OpenGL ES headers of the iOS frameworks of Google's
ANGLE, version 2.1.29096 (7bf673433dd1). They are copied from `deps/ANGLE` of
https://github.com/ghera/raylib-iOS (b0273b00). The headers of a framework
include each other with its name, so its name is a directory here.

The frameworks themselves, `libEGL.xcframework` and `libGLESv2.xcframework`, are
not here: an Xcode project links and embeds them. Take them from the same
commit, or build them with https://github.com/ghera/ANGLE-iOS.

The headers are Khronos's (MIT) and ANGLE's (BSD, the LICENSE file of
https://chromium.googlesource.com/angle/angle). An app that ships the frameworks
must include the license of ANGLE.
