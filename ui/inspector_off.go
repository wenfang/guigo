//go:build guigo_noinspector

package ui

// Builds with guigo_noinspector (production builds of guigo build) have no
// inspector: the engine's calls of it (engine.insp) are left out whole.
const inspectorBuilt = false
