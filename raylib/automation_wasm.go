package rl

import (
	"unsafe"

	"github.com/Mishka-Squat/raylib-go/raylib/cmem"
)

// C keeps the pointer to the list that it records to or plays from, so such a
// list is a copy in C memory; ReleaseAutomationEventList gives its events back.
var automationEvents uint32

const maxAutomationEvents = 16384 // MAX_AUTOMATION_EVENTS

// makeCAutomationEventList is a copy of a list in C memory.
func makeCAutomationEventList(l []AutomationEvent) c_AutomationEventList {
	if cap(l) == 0 {
		return c_AutomationEventList{}
	}
	all := l[:cap(l)]
	return c_AutomationEventList{
		capacity: uint32(cap(l)),
		count:    uint32(len(l)),
		events:   cmem.Malloc(unsafe.Slice((*byte)(unsafe.Pointer(&all[0])), len(all)*c_sizeof_AutomationEvent)),
	}
}

func newAutomationEventSliceFromPointer(l *c_AutomationEventList) []AutomationEvent {
	return cmem.Slice(cmem.Ptr[AutomationEvent](l.events), int(l.capacity))[:l.count]
}

func keepAutomationEvents(l c_AutomationEventList) c_AutomationEventList {
	if automationEvents != 0 {
		cmem.Free(automationEvents)
	}
	automationEvents = l.events
	return l
}

// NewAutomationEventList - Create default automation events list
func NewAutomationEventList() []AutomationEvent {
	return make([]AutomationEvent, 0, maxAutomationEvents)
}

// LoadAutomationEventList - Load automation events list from file
func LoadAutomationEventList(fileName string) []AutomationEvent {
	l := c_LoadAutomationEventList(textAlloc(fileName))
	defer cmem.Free(l.events)
	return newAutomationEventSliceFromPointer(&l)
}

// UnloadAutomationEventList - Unload automation events list from file
func UnloadAutomationEventList(list []AutomationEvent) []AutomationEvent {
	return nil
}

// ExportAutomationEventList - Export automation events list as text file
func ExportAutomationEventList(list []AutomationEvent, fileName string) bool {
	l := makeCAutomationEventList(list)
	defer cmem.Free(l.events)
	return c_ExportAutomationEventList(l, textAlloc(fileName))
}

// CurrentAutomationEventList - Get a copy of the current list
func CurrentAutomationEventList() []AutomationEvent {
	l := c_CurrentAutomationEventList()
	return newAutomationEventSliceFromPointer(&l)
}

// SetAutomationEventList - Set automation event list to record to
func SetAutomationEventList(list []AutomationEvent) {
	c_SetAutomationEventList(keepAutomationEvents(makeCAutomationEventList(list)))
}

// ReleaseAutomationEventList - releases current automation event list
func ReleaseAutomationEventList() []AutomationEvent {
	l := CurrentAutomationEventList()
	SetAutomationEventList(nil)
	return l
}

func PlayAutomationEventList(list []AutomationEvent) {
	c_PlayAutomationEventList(keepAutomationEvents(makeCAutomationEventList(list)))
}
