package tlog

import (
	"os"
	"testing"
	"time"

	"github.com/fatih/color"
)

func TestMain(m *testing.M) {
	time.Local = time.UTC
	color.NoColor = true

	os.Exit(m.Run())
}
