package model_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"heckel.io/ntfy/v2/model"
)

func TestParseExpiry(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	at := time.Date(2026, 12, 30, 13, 27, 0, 0, time.UTC).Unix()
	for s, expected := range map[string]int64{
		"2026-12-30T14:27:00+01:00": at,
		"2026-12-30T14:27:00 01:00": at, // Unescaped query param
		"2026-12-30T14:27:00+0100":  at,
		"2026-12-30T14:27+01:00":    at,
		"2026-12-30T08:27:00-05:00": at,
		"2026-12-30T13:27:00Z":      at,
		"2026-12-30T13:27Z":         at,
		"2026-12-30T13:27:00.000Z":  at,
		" 2026-12-30T13:27:00.9Z ":  at,
		"1h":                        now.Unix() + 3600,
		"1h30m":                     now.Unix() + 5400,
		"10 minutes":                now.Unix() + 600,
		"30s":                       now.Unix() + 30,
		"30d":                       now.Unix() + 30*24*3600,
	} {
		actual, err := model.ParseExpiry(s, now)
		require.Nil(t, err, s)
		require.Equal(t, expected, actual, s)
	}
}

func TestParseExpiry_Invalid(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	for _, s := range []string{
		"", "0", "-1", "yes", "10", "-1h", "0s", "100ms", "31d", "tomorrow", "18:30", "1798637220",
		"2026-12-30T13:27:00",           // No timezone
		"2026-12-30 13:27:00",           // No timezone
		"2026-12-30",                    // No time
		"12/30/2026 13:27",              //
		"Wed, 30 Dec 2026 13:27:00 GMT", // HTTP date
		"2026-12-30T11:59:59Z",          // In the past
		"2026-12-30T12:00:00Z",          // Now
		"2027-12-30T13:27:00Z",          // Too far in the future
	} {
		_, err := model.ParseExpiry(s, now)
		require.ErrorIs(t, err, model.ErrInvalidExpiry, s)
	}
}
