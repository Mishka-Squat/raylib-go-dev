package main

// sizes are the byte sizes of the memory behind pointer parameters, as Go
// expressions over the parameters of the C function. A pointer to a struct or a
// number that is not here is one element, a string ends with a zero. A void
// pointer has to be here, or the function is not available.
//
// "raw" passes the pointer value itself: an offset in a bound buffer.
var sizes = map[string]string{
	"SetWindowIcons.images":         "int(count) * c_sizeof_Image",
	"ImageKernelConvolution.kernel": "int(kernelSize) * 4",

	"SetShaderValue.value":              "uniformSize(uniformType, 1)",
	"SetShaderValueV.value":             "uniformSize(uniformType, count)",
	"rlSetUniform.value":                "uniformSize(uniformType, count)",
	"rlSetUniformMatrices.mat":          "int(count) * c_sizeof_Matrix",
	"rlSetVertexAttributeDefault.value": "int(attribType+1) * 4",

	"UpdateTexture.pixels":             "pixelsSize(texture.width, texture.height, texture.format)",
	"UpdateTextureRec.pixels":          "pixelsSize(int32(rec.width), int32(rec.height), texture.format)",
	"UpdateAudioStream.data":           "int(frameCount) * int(stream.channels*stream.sampleSize/8)",
	"UpdateSound.data":                 "int(frameCount) * int(sound.stream.channels*sound.stream.sampleSize/8)",
	"rlLoadShaderBuffer.data":          "int(size)",
	"rlReadShaderBuffer.dest":          "int(count)",
	"rlLoadVertexBuffer.buffer":        "int(size)",
	"rlLoadVertexBufferElement.buffer": "int(size)",

	"rlDrawVertexArrayElements.buffer":          "raw",
	"rlDrawVertexArrayElementsInstanced.buffer": "raw",

	"b2Body_SetUserData.userData": "raw", // C only keeps it

	"GuiListViewEx.text":   "strings:count",
	"GuiTabBarEx.text":     "strings:count",
	"GuiTextBox.text":      "int(textSize)",
	"GuiTextInputBox.text": "int(textSize)",
}

// counts name the parameter with the number of elements by the name of the
// array parameter, for the headers use the same names everywhere.
var counts = map[string]string{
	"points":      "pointCount",
	"codepoints":  "codepointCount",
	"shapeArray":  "capacity",
	"jointArray":  "capacity",
	"contactData": "capacity",
	"visitorIds":  "capacity",
	"planes":      "count",
	"fileData":    "dataSize",
	"data":        "dataSize",
}

// unavailable are C functions that are not called on wasm although their
// parameters could be passed.
var unavailable = map[string]string{
	"WindowShouldClose":         "needs Asyncify",
	"LoadAutomationEventList":   "the list stays in C memory",
	"UnloadAutomationEventList": "the list stays in C memory",
	"SetAutomationEventList":    "C keeps the pointer to the list",
	"ExportAutomationEventList": "the list stays in C memory",
	"LoadDroppedFiles":          "returns pointers",
	"UnloadDroppedFiles":        "returns pointers",
	"UnloadImageColors":         "frees C memory",
	"UnloadFontData":            "frees C memory",
	"UnloadWaveSamples":         "frees C memory",
	"SetMouseCursorImage":       "no platform implements it",
}

const noModels = "3D models are not available"

// noStructs are the structs that Go cannot share with C on wasm: they hold
// pointers, and the package has no hand-written conversion.
var noStructs = map[string]string{
	"Mesh":           noModels,
	"Material":       noModels,
	"Model":          noModels,
	"ModelAnimation": noModels,
	"rlRenderBatch":  noModels,

	"b2DynamicTree": "the tree stays in C memory",
	"b2DebugDraw":   "C calls its functions",
}
