package tlog

import "github.com/fatih/color"

var (
	colorFGRed     = color.RGB(0xd0, 0x65, 0x69)
	colorFGAmber   = color.RGB(0xc4, 0x91, 0x26)
	colorFGBlue    = color.RGB(0x49, 0x89, 0xd0)
	colorFGCyan    = color.New(color.FgCyan)
	colorFGHiBlack = color.New(color.FgHiBlack)
)

// Log level colors meet the WCAG AA minimum contrast ratio of 4.5:1
// for normal text against a #1E1E1E terminal background.
//   - INFO:  Blue #4989D0 at 4.56:1.
//   - WARN:  Amber #C49126 at 5.89:1.
//   - ERROR: Red #D06569 at 4.59:1.
var (
	colorDebug = colorFGHiBlack
	colorInfo  = colorFGBlue
	colorWarn  = colorFGAmber
	colorError = colorFGRed
)

var (
	colorTimestamp   = colorFGHiBlack
	colorSource      = colorFGHiBlack
	colorKey         = colorFGCyan
	colorVerticalBar = colorFGHiBlack
)
