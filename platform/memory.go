package platform

// OnMemoryWarning registers fn to run when the system is short of memory:
// let go of what can be made again, as caches. Phones end apps that keep
// too much; desktops do not report it. The host sets it when its platform
// reports the system's memory pressure, and the calls do nothing while it
// is nil. The returned function takes fn off.
var OnMemoryWarning func(fn func()) (off func())
