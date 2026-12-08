package auth_test

import "time"

var fixedNow = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

func fixedClock() time.Time { return fixedNow }
