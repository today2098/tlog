package testutils

import (
	"bytes"
	"io"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/assert"
)

type OutputTestFunc func(t *testing.T, w io.Writer)

type OutputTest struct {
	Name string
	F    OutputTestFunc
	Want string
}

func RunOutputTest(t *testing.T, test *OutputTest) {
	t.Run(test.Name, func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var buf bytes.Buffer
			test.F(t, &buf)

			t.Logf("Actual written:\n%s\n", buf.String())
			assert.Equal(t, test.Want, buf.String())
		})
	})
}

func RunOutputTests(t *testing.T, tests []*OutputTest) {
	for _, tt := range tests {
		RunOutputTest(t, tt)
	}
}
