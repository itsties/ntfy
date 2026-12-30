package model

import (
	"errors"
	"strconv"
	"strings"
)

const (
	progressIndeterminate = "indeterminate"
	progressPercentMax    = 100
	progressMaxLimit      = 1_000_000_000 // Fits in a 32-bit integer, which is what the Android progress bar takes
)

// ErrInvalidProgress is returned by ParseProgress if the progress cannot be parsed, or is out of range
var ErrInvalidProgress = errors.New("invalid progress")

// Progress represents the progress of an ongoing task, e.g. 45 of 100 (percent), or step 2 of 4
type Progress struct {
	Value         int  `json:"value"`
	Max           int  `json:"max"`                     // Always > 0, unless indeterminate
	Indeterminate bool `json:"indeterminate,omitempty"` // Ongoing, but it is not known how far along; Value and Max are zero
}

// ParseProgress parses a user-supplied progress: a percentage ("45" or "45%"), a fraction or
// step ("2/4"), or "indeterminate"
func ParseProgress(s string) (*Progress, error) {
	s = strings.TrimSpace(s)
	if strings.EqualFold(s, progressIndeterminate) {
		return &Progress{Indeterminate: true}, nil
	}
	valueStr, maxStr, isFraction := strings.Cut(s, "/")
	limit := progressPercentMax
	if isFraction {
		var err error
		limit, err = strconv.Atoi(strings.TrimSpace(maxStr))
		if err != nil || limit < 1 || limit > progressMaxLimit {
			return nil, ErrInvalidProgress
		}
	} else {
		valueStr = strings.TrimSuffix(valueStr, "%")
	}
	value, err := strconv.Atoi(strings.TrimSpace(valueStr))
	if err != nil || value < 0 || value > limit {
		return nil, ErrInvalidProgress
	}
	return &Progress{Value: value, Max: limit}, nil
}
