package model

import (
	"errors"
	"strings"
	"time"

	"heckel.io/ntfy/v2/util"
)

const (
	expiryDurationMax = 30 * 24 * time.Hour
)

// ErrInvalidExpiry is returned by ParseExpiry
var ErrInvalidExpiry = errors.New("invalid expiry")

// expiryTimeLayouts are the supported ISO 8601 / RFC 3339 formats. Fractional seconds are always accepted, and
// the timezone is always required.
var expiryTimeLayouts = []string{
	time.RFC3339,               // 2026-12-30T14:27:00+01:00, 2026-12-30T13:27:00.000Z
	"2006-01-02T15:04:05Z0700", // 2026-12-30T14:27:00+0100
	"2006-01-02T15:04Z07:00",   // 2026-12-30T14:27+01:00
}

// ParseExpiry parses when a notification published at the given time is removed from the device: a duration, e.g.
// "1h", or an ISO 8601 / RFC 3339 timestamp with a timezone. It returns a Unix timestamp.
func ParseExpiry(s string, now time.Time) (int64, error) {
	t, err := parseExpiryTime(strings.TrimSpace(s), now)
	if err != nil || t.Unix() <= now.Unix() || t.After(now.Add(expiryDurationMax)) {
		return 0, ErrInvalidExpiry
	}
	return t.Unix(), nil
}

func parseExpiryTime(s string, now time.Time) (time.Time, error) {
	if d, err := util.ParseDuration(s); err == nil {
		return now.Add(d), nil
	}
	s = strings.ReplaceAll(s, " ", "+") // In query params, "+01:00" is decoded as " 01:00", unless it is escaped
	for _, layout := range expiryTimeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, ErrInvalidExpiry
}
