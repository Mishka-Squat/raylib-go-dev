package raygui

import (
	"strings"
	"unsafe"

	"gamemath/rect2"
)

// textAlloc is a C string for the arguments of one call.
func textAlloc(text string) *c_char {
	return c_CString(text)
}

// CStringArray represents an array of pointers to NULL terminated C strings, in
// Go memory: a call that takes it copies it to C memory.
type CStringArray struct {
	Pointer unsafe.Pointer
	Length  int
}

// NewCStringArrayFromSlice makes an instance of CStringArray then copy the
// input slice to it.
func NewCStringArrayFromSlice(ss []string) CStringArray {
	p := make([]*c_char, len(ss)+1)
	for i, s := range ss {
		p[i] = c_CString(s)
	}
	return CStringArray{Pointer: unsafe.Pointer(&p[0]), Length: len(p)}
}

func (arr *CStringArray) IsNil() bool {
	return arr.Pointer == nil
}

func (arr *CStringArray) Free() {
	arr.Pointer = nil
}

// textBuffer is text with room for textSize bytes, that C edits.
func textBuffer(text string, textSize int) []byte {
	b := make([]byte, max(textSize, len(text)+1))
	copy(b, text)
	return b
}

func bufferText(b []byte) string {
	s, _, _ := strings.Cut(string(b), "\x00")
	return strings.TrimSpace(s)
}

// TextBox control, updates input text
func TextBox(bounds rect2.Float32, text *string, textSize int, editMode bool) bool {
	b := textBuffer(*text, textSize)
	pressed := c_GuiTextBox(*crect2ptr(&bounds), (*c_char)(unsafe.Pointer(&b[0])), c_int(len(b)), editMode) != 0
	*text = bufferText(b)
	return pressed
}

// TextInputBox control, ask for text
func TextInputBox(bounds rect2.Float32, title, message, buttons string, text *string, textMaxSize int32, secretViewActive *bool) int32 {
	b := textBuffer(*text, int(textMaxSize))
	button := c_int(0)
	c_GuiTextInputBox(*crect2ptr(&bounds), textAlloc(title), textAlloc(message), (*c_char)(unsafe.Pointer(&b[0])), c_int(len(b)), textAlloc(buttons), &button, secretViewActive)
	*text = bufferText(b)
	return button
}
