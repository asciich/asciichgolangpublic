package logging

import "runtime"

type LogSettings struct {
	ColorDisabled bool
}

func NewLogSettings() (l *LogSettings) {
	return new(LogSettings)
}

// GetColorDisabled returns the raw configured value.
// It does not take the platform into account. Use IsColorDisabled to find out if color is really disabled.
func (l *LogSettings) GetColorDisabled() (colorDisabled bool) {

	return l.ColorDisabled
}

// IsColorDisabled returns true if no color codes must be emitted.
//
// On Windows this is always the case since color logging is not implemented there.
func (l *LogSettings) IsColorDisabled() (colorDisabled bool) {
	if runtime.GOOS == "windows" {
		// Color logging currently not implemented for Windows.
		return true
	}

	return l.ColorDisabled
}

// IsColorEnabled is always the inverse of IsColorDisabled.
func (l *LogSettings) IsColorEnabled() (colorEnabled bool) {
	return !l.IsColorDisabled()
}

func (l *LogSettings) SetColorDisabled(colorDisabled bool) {
	l.ColorDisabled = colorDisabled
}

func (l *LogSettings) SetColorEnabled(colorEnabled bool) {
	l.SetColorDisabled(!colorEnabled)
}
