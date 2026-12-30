package tlog

import "github.com/fatih/color"

var (
	colorFGRed     = color.New(color.FgRed)
	colorFGYellow  = color.New(color.FgYellow)
	colorFGBlue    = color.New(color.FgBlue)
	colorFGCyan    = color.New(color.FgCyan)
	colorFGHiBlack = color.New(color.FgHiBlack)
)

var (
	colorDebug = colorFGHiBlack
	colorInfo  = colorFGBlue
	colorWarn  = colorFGYellow
	colorError = colorFGRed
)

var (
	colorTimestamp   = colorFGHiBlack
	colorSource      = colorFGHiBlack
	colorKey         = colorFGCyan
	colorVerticalBar = colorFGHiBlack
)
