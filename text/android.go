package text

import "errors"

// AndroidText is the bridge to the host's text services on Android: the
// system finds the fonts, falls back for what one lacks, lays words out
// and draws them, as for a TextView. The host sets it once its platform
// is up, and the calls of the Paint engine do nothing while it is nil.
var AndroidText AndroidTextBridge

// AndroidTextBridge is what the host offers the Paint engine of Android.
type AndroidTextBridge interface {
	// TextMetrics says a font's vertical measures, ok false when the
	// family has none.
	TextMetrics(family string, size float64, weight int, italic bool) (TextMetrics, bool)
	// MeasureText lays texts out and says the width of each.
	MeasureText(family string, size float64, weight int, italic, noKern bool, texts []string) []float64
	// TextAdvances says the advances of a text's UTF-16 units.
	TextAdvances(family string, size float64, weight int, italic, noKern bool, text string, rtl bool) []float64
	// MeasureTextRun says the width of a run of a laid-out text.
	MeasureTextRun(family string, size float64, weight int, italic, noKern bool, text string, start, end int, rtl bool) float64
	// DrawText draws a run of a laid-out text into a bitmap and says
	// where it drew it.
	DrawText(family string, size float64, weight int, italic bool, text string, scale, dx float64, start, end int, rtl bool) DrawTextResult
	// RegisterFont registers a font's data under a family and says the
	// name the system knows it by.
	RegisterFont(data []byte, family string) (string, error)
}

// TextMetrics are a font's vertical measures, of its line and its lines.
type TextMetrics struct {
	Ascent             float64
	Descent            float64
	XHeight            float64
	UnderlinePosition  float64
	UnderlineThickness float64
	StrikePosition     float64
}

// DrawTextResult is what DrawText drew: the bitmap's place and pixels,
// and whether it takes the color of what draws over it.
type DrawTextResult struct {
	Left   int
	Top    int
	Width  int
	Height int
	Color  bool
	Pixels []byte
}

// errNoTextHost is what registering a font ends with while the host's
// text services are missing.
var errNoTextHost = errors.New("guigo: the host's text services are missing on Android")
