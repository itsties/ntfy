package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	metricsMax           = 3 // This is all that Android shows
	metricLabelMaxLength = 20
	metricValueMaxLength = 32
	metricUnitMaxLength  = 10
)

// Metric is a labelled value that is shown in a notification, e.g. a temperature
type Metric struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Unit  string `json:"unit,omitempty"`
}

// UnmarshalJSON accepts the value as a string or as a number
func (m *Metric) UnmarshalJSON(b []byte) error {
	var raw struct {
		Label string          `json:"label"`
		Value json.RawMessage `json:"value"`
		Unit  string          `json:"unit"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	*m = Metric{Label: raw.Label, Unit: raw.Unit}
	if len(raw.Value) == 0 || json.Unmarshal(raw.Value, &m.Value) == nil {
		return nil
	}
	var number json.Number
	if err := json.Unmarshal(raw.Value, &number); err != nil {
		return errors.New("metric value must be a string or a number")
	}
	m.Value = number.String()
	return nil
}

// ParseMetrics parses a list of metrics, either as a JSON array, or in a simple format that is similar to that of
// the actions: "label, value, unit; label, value, unit". The unit is optional. Quotes are only required if there is
// a comma, semicolon or quote in a field, and fields can be named, e.g. "label=Nozzle, value=215, unit=°C".
func ParseMetrics(s string) (metrics []*Metric, err error) {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "[") {
		if err := json.Unmarshal([]byte(s), &metrics); err != nil {
			return nil, fmt.Errorf("JSON error: %w", err)
		}
	} else if metrics, err = parseSimpleMetrics(s); err != nil {
		return nil, err
	}
	if len(metrics) > metricsMax {
		return nil, fmt.Errorf("only %d metrics allowed", metricsMax)
	}
	for i, m := range metrics {
		if m == nil {
			return nil, fmt.Errorf("metric %d is empty", i+1)
		}
		m.Label, m.Value, m.Unit = strings.TrimSpace(m.Label), strings.TrimSpace(m.Value), strings.TrimSpace(m.Unit)
		if err := m.validate(); err != nil {
			return nil, fmt.Errorf("metric %d: %w", i+1, err)
		}
	}
	return metrics, nil
}

func (m *Metric) validate() error {
	if m.Label == "" {
		return errors.New("label is required")
	} else if m.Value == "" {
		return errors.New("value is required")
	}
	for _, field := range []struct {
		name, value string
		max         int
	}{{"label", m.Label, metricLabelMaxLength}, {"value", m.Value, metricValueMaxLength}, {"unit", m.Unit, metricUnitMaxLength}} {
		if utf8.RuneCountInString(field.value) > field.max {
			return fmt.Errorf("%s must be %d characters or less", field.name, field.max)
		} else if strings.ContainsFunc(field.value, unicode.IsControl) {
			return fmt.Errorf("%s must not contain line breaks or control characters", field.name)
		}
	}
	return nil
}

func parseSimpleMetrics(s string) ([]*Metric, error) {
	metrics := make([]*Metric, 0)
	for s != "" {
		var fields []string
		for more := true; more; {
			field, separator, rest, err := nextMetricField(s)
			if err != nil {
				return nil, err
			}
			fields, s, more = append(fields, field), rest, separator == ','
		}
		if len(fields) == 1 && fields[0] == "" {
			continue // Empty section, e.g. after a trailing semicolon
		}
		metric, err := newMetricFromFields(fields)
		if err != nil {
			return nil, fmt.Errorf("metric %d: %w", len(metrics)+1, err)
		}
		metrics = append(metrics, metric)
	}
	return metrics, nil
}

// nextMetricField reads until the next unquoted comma or semicolon, or the end, for which the separator is 0. A
// quoted value may follow a name, e.g. unit="x". Within quotes, the quote character is escaped with a backslash.
func nextMetricField(s string) (field string, separator rune, rest string, err error) {
	var b strings.Builder
	var quote rune
	quoted, escaped := false, false
	for i, r := range s {
		switch {
		case quote != 0 && escaped:
			if r != quote && r != '\\' {
				b.WriteRune('\\')
			}
			b.WriteRune(r)
			escaped = false
		case quote != 0 && r == '\\':
			escaped = true
		case quote != 0 && r == quote:
			quote, quoted = 0, true
		case quote != 0:
			b.WriteRune(r)
		case r == ',' || r == ';':
			return strings.TrimSpace(b.String()), r, s[i+1:], nil
		case quoted && !unicode.IsSpace(r):
			return "", 0, "", fmt.Errorf("unexpected character '%c' after closing quote", r)
		case (r == '"' || r == '\'') && (strings.TrimSpace(b.String()) == "" || isMetricFieldName(b.String())):
			quote = r
		default:
			b.WriteRune(r)
		}
	}
	if quote != 0 {
		return "", 0, "", errors.New("closing quote is missing")
	}
	return strings.TrimSpace(b.String()), 0, "", nil
}

// isMetricFieldName returns true for "label=", "value=" and "unit="
func isMetricFieldName(s string) bool {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "label=", "value=", "unit=":
		return true
	}
	return false
}

func newMetricFromFields(fields []string) (*Metric, error) {
	if len(fields) > 3 {
		return nil, errors.New("too many fields, expected 'label, value, unit'; use quotes if there is a comma in a field")
	}
	m := &Metric{}
	targets := []*string{&m.Label, &m.Value, &m.Unit}
	for i, field := range fields {
		if name, value, ok := strings.Cut(field, "="); ok && isMetricFieldName(name+"=") {
			switch strings.ToLower(strings.TrimSpace(name)) {
			case "label":
				m.Label = value
			case "value":
				m.Value = value
			case "unit":
				m.Unit = value
			}
			continue
		}
		*targets[i] = field
	}
	if m.Unit != "" && strings.Trim(m.Unit, "0123456789") == "" {
		return nil, fmt.Errorf("unit cannot be a number; use quotes for decimal commas, e.g. '%s,%s'", m.Value, m.Unit)
	}
	return m, nil
}
