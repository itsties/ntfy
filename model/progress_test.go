package model_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"heckel.io/ntfy/v2/model"
)

func TestParseProgress(t *testing.T) {
	valid := map[string]*model.Progress{
		"0":             {Value: 0, Max: 100},
		"45":            {Value: 45, Max: 100},
		"45%":           {Value: 45, Max: 100},
		" 100 % ":       {Value: 100, Max: 100},
		"0/4":           {Value: 0, Max: 4},
		"2/4":           {Value: 2, Max: 4},
		"4 / 4":         {Value: 4, Max: 4},
		"1200/5000":     {Value: 1200, Max: 5000},
		"indeterminate": {Indeterminate: true},
		"Indeterminate": {Indeterminate: true},
	}
	for s, expected := range valid {
		t.Run(s, func(t *testing.T) {
			actual, err := model.ParseProgress(s)
			require.Nil(t, err)
			require.Equal(t, expected, actual)
		})
	}
	for _, s := range []string{"", "-1", "101", "45.5", "abc", "%", "5/4", "0/0", "1/-4", "-1/4", "/4", "2/", "1/2/3", "50%/100", "1/1000000001"} {
		t.Run("invalid "+s, func(t *testing.T) {
			_, err := model.ParseProgress(s)
			require.ErrorIs(t, err, model.ErrInvalidProgress)
		})
	}
}
