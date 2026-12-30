package model_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"heckel.io/ntfy/v2/model"
)

func TestParseMetrics(t *testing.T) {
	nozzle, bed := &model.Metric{Label: "Nozzle", Value: "215", Unit: "°C"}, &model.Metric{Label: "Bed", Value: "60", Unit: "°C"}
	for s, expected := range map[string][]*model.Metric{
		`Nozzle, 215, °C`:                              {nozzle},
		`'Nozzle', 215, '°C'; 'Bed', 60, '°C'`:         {nozzle, bed},
		`Nozzle, 215, °C;    Bed, 60, °C; `:            {nozzle, bed},
		`label=Nozzle, value=215, unit="°C"`:           {nozzle},
		`unit=°C, value=215, label='Nozzle'`:           {nozzle},
		`Status, Paused`:                               {{Label: "Status", Value: "Paused"}},
		`Temp, "21,5", °C`:                             {{Label: "Temp", Value: "21,5", Unit: "°C"}},
		`Pipe, "5\" wide; long", ""`:                   {{Label: "Pipe", Value: `5" wide; long`}},
		`Path, "C:\\temp"`:                             {{Label: "Path", Value: `C:\temp`}},
		`It's, 5'8, x`:                                 {{Label: "It's", Value: "5'8", Unit: "x"}},
		`Mode, a=b`:                                    {{Label: "Mode", Value: "a=b"}},
		`🌡️ Außen, −3, ℃`:                              {{Label: "🌡️ Außen", Value: "−3", Unit: "℃"}},
		`[{"label":"Nozzle","value":215,"unit":"°C"}]`: {nozzle},
		`[{"label":"Bed","value":"60","unit":"°C"}]`:   {bed},
		`[{"label":"Temp","value":21.50}]`:             {{Label: "Temp", Value: "21.50"}},
	} {
		actual, err := model.ParseMetrics(s)
		require.Nil(t, err, s)
		require.Equal(t, expected, actual, s)
	}
}

func TestParseMetrics_Invalid(t *testing.T) {
	for s, expected := range map[string]string{
		`Nozzle`:                         "metric 1: value is required",
		`, 215`:                          "metric 1: label is required",
		`a, 1; b`:                        "metric 2: value is required",
		`Temp, 21,5`:                     "metric 1: unit cannot be a number; use quotes for decimal commas, e.g. '21,5'",
		`Temp, 21,5, °C`:                 "metric 1: too many fields, expected 'label, value, unit'; use quotes if there is a comma in a field",
		`Temp, "21`:                      "closing quote is missing",
		`Temp, "21" 5`:                   "unexpected character '5' after closing quote",
		`a, 1; b, 2; c, 3; d, 4`:         "only 3 metrics allowed",
		strings.Repeat("x", 21) + ",1":   "metric 1: label must be 20 characters or less",
		"a," + strings.Repeat("x", 33):   "metric 1: value must be 32 characters or less",
		"a,1," + strings.Repeat("x", 11): "metric 1: unit must be 10 characters or less",
		`[{"label":"a","value":"1\n2"}]`: "metric 1: value must not contain line breaks or control characters",
		`[null]`:                         "metric 1 is empty",
	} {
		_, err := model.ParseMetrics(s)
		require.EqualError(t, err, expected, s)
	}
	_, err := model.ParseMetrics(`[{"label":"a","value":true}]`)
	require.ErrorContains(t, err, "metric value must be a string or a number")
	_, err = model.ParseMetrics(`[{"label"`)
	require.Error(t, err)
}
