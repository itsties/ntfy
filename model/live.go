package model

import (
	"errors"
	"strings"
	"time"

	"heckel.io/ntfy/v2/util"
)

const (
	liveDurationDefault  = 30 * time.Minute
	liveDurationMax      = 24 * time.Hour
	countdownDurationMax = 7 * 24 * time.Hour
)

// Errors returned by ParseLive and ParseCountdown
var (
	ErrInvalidLive      = errors.New("invalid live duration")
	ErrInvalidCountdown = errors.New("invalid countdown")
)

// ParseLive parses until when a notification published at the given time is live, i.e. within which time the
// next update is expected: "yes" (the default duration), "no", or a duration or time as in util.ParseFutureTime.
// A countdown (a Unix timestamp, or 0 if there is none) overrides the duration: the notification is then live
// until the default duration after the countdown ends. It returns a Unix timestamp, or 0 for "no".
func ParseLive(s string, now time.Time, countdown int64) (int64, error) {
	var until time.Time
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "yes", "true", "1":
		until = now.Add(liveDurationDefault)
	case "no", "false", "0":
		return 0, nil
	default:
		var err error
		until, err = util.ParseFutureTime(s, now)
		if err != nil || !until.After(now) || until.After(now.Add(liveDurationMax)) {
			return 0, ErrInvalidLive
		}
	}
	if countdown > 0 {
		return countdown + int64(liveDurationDefault.Seconds()), nil
	}
	return until.Unix(), nil
}

// ParseCountdown parses the duration or time that a notification published at the given time counts
// down to, see util.ParseFutureTime. It returns a Unix timestamp.
func ParseCountdown(s string, now time.Time) (int64, error) {
	t, err := util.ParseFutureTime(s, now)
	if err != nil || !t.After(now) || t.After(now.Add(countdownDurationMax)) {
		return 0, ErrInvalidCountdown
	}
	return t.Unix(), nil
}
