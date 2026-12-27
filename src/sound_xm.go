package main

// Tracker music (.xm/.mod/.it/.s3m) removed: same function, no libxmp.

import (
	"fmt"
	"io"

	"github.com/ikemen-engine/beep/v2"
)

func xmpDecode(f io.ReadSeekCloser) (beep.StreamSeekCloser, beep.Format, error) {
	return nil, beep.Format{}, fmt.Errorf("tracker music is not supported")
}
