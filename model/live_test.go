package model_test

import (
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"heckel.io/ntfy/v2/model"
)

func TestParseLive(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	for s, expected := range map[string]time.Duration{
		"yes": 30 * time.Minute, "True": 30 * time.Minute, "1": 30 * time.Minute, "10m": 10 * time.Minute, "24h": 24 * time.Hour,
		strconv.FormatInt(now.Unix()+60, 10): time.Minute,
	} {
		actual, err := model.ParseLive(s, now, 0)
		require.Nil(t, err, s)
		require.Equal(t, now.Add(expected).Unix(), actual, s)
	}
	for _, s := range []string{"no", "FALSE", "0"} {
		actual, err := model.ParseLive(s, now, 0)
		require.Nil(t, err, s)
		require.Zero(t, actual, s)
	}
	for _, s := range []string{"", "gibberish", "25h", "0s", "1000"} {
		_, err := model.ParseLive(s, now, 0)
		require.ErrorIs(t, err, model.ErrInvalidLive, s)
	}
}

func TestParseLive_WithCountdown(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		live                string
		countdown, expected time.Duration
	}{
		{"yes", 45 * time.Minute, 75 * time.Minute},
		{"10m", 45 * time.Minute, 75 * time.Minute},
		{"24h", 45 * time.Minute, 75 * time.Minute},
		{"yes", 48 * time.Hour, 48*time.Hour + 30*time.Minute},
	} {
		actual, err := model.ParseLive(tc.live, now, now.Add(tc.countdown).Unix())
		require.Nil(t, err)
		require.Equal(t, now.Add(tc.expected).Unix(), actual)
	}
	actual, err := model.ParseLive("no", now, now.Add(time.Hour).Unix())
	require.Nil(t, err)
	require.Zero(t, actual)
	_, err = model.ParseLive("25h", now, now.Add(time.Hour).Unix())
	require.ErrorIs(t, err, model.ErrInvalidLive)
}

func TestParseCountdown(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	for s, expected := range map[string]time.Duration{"45m": 45 * time.Minute, "90s": 90 * time.Second, "5pm": 5 * time.Hour, "2 days": 48 * time.Hour} {
		actual, err := model.ParseCountdown(s, now)
		require.Nil(t, err, s)
		require.Equal(t, now.Add(expected).Unix(), actual, s)
	}
	for _, s := range []string{"", "yes", "gibberish", "8 days", "1000"} {
		_, err := model.ParseCountdown(s, now)
		require.ErrorIs(t, err, model.ErrInvalidCountdown, s)
	}
}
