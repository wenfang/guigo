package platform

// PlayHaptic plays the feel of what happens on a phone's screen: UIKit's
// feedback generators on iOS, and on Android the system's haptic constants,
// as the user's settings allow. Desktops have none. The host sets it once
// its device is up, and the calls of Haptics do nothing while it is nil.
var PlayHaptic func(kind string)

// HapticsModule plays the feel of what happens on a phone's screen. Use the
// Haptics singleton.
type HapticsModule struct{}

// Haptics plays the feel of what happens on a phone's screen: UIKit's
// feedback generators on iOS, and on Android the system's haptic constants,
// as the user's settings allow. Desktops have none.
var Haptics = &HapticsModule{}

func (*HapticsModule) play(kind string) {
	if PlayHaptic != nil {
		PlayHaptic(kind)
	}
}

// Selection plays the tick of a choice changing, as a picker's wheel.
func (h *HapticsModule) Selection() { h.play("selection") }

// Light, Medium and Heavy play the impact of a thing of that weight, as a
// button or something that lands.
func (h *HapticsModule) Light()  { h.play("light") }
func (h *HapticsModule) Medium() { h.play("medium") }
func (h *HapticsModule) Heavy()  { h.play("heavy") }

// Success, Warning and Error play how a task ended.
func (h *HapticsModule) Success() { h.play("success") }
func (h *HapticsModule) Warning() { h.play("warning") }
func (h *HapticsModule) Error()   { h.play("error") }
