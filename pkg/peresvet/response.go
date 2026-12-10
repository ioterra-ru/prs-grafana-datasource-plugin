package peresvet

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ParseDataResponse читает ответ GET /v1/data/.
// Имена и признак ступенчатого тега подставляются из запроса: в ответе их нет.
func ParseDataResponse(body []byte, names map[string]string, steps map[string]bool) ([]Series, error) {
	if err := apiError(body); err != nil {
		return nil, err
	}
	var payload struct {
		Data []dataItem `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("%w: %v", errBadPayload, err)
	}
	out := make([]Series, 0, len(payload.Data))
	for _, item := range payload.Data {
		series := Series{
			TagID:  item.TagID,
			Name:   names[item.TagID],
			Step:   steps[item.TagID],
			Exceed: item.Exceed || item.Excess,
		}
		if series.Name == "" {
			series.Name = item.TagID
		}
		numeric := true
		for _, raw := range item.Data {
			point, isNumeric, ok := parsePoint(raw)
			if !ok {
				continue
			}
			if !isNumeric && point.Text != nil {
				numeric = false
			}
			series.Points = append(series.Points, point)
		}
		series.Numeric = numeric
		out = append(out, series)
	}
	return out, nil
}

// ParseAlarmResponse читает ответ GET /v1/alarms/.
func ParseAlarmResponse(body []byte) ([]Alarm, error) {
	if err := apiError(body); err != nil {
		return nil, err
	}
	var payload struct {
		Data []alarmItem `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("%w: %v", errBadPayload, err)
	}
	out := make([]Alarm, 0, len(payload.Data))
	for _, item := range payload.Data {
		fired := parseTimeValue(item.Fired)
		if fired == nil {
			continue
		}
		name := item.CN
		if name == "" {
			name = item.ID
		}
		out = append(out, Alarm{
			ID:          item.ID,
			Name:        name,
			Description: item.Description,
			TagID:       item.TagID,
			Fired:       fired,
			Finish:      parseTimeValue(item.Finish),
			Acked:       parseTimeValue(item.Acked),
		})
	}
	return out, nil
}

type dataItem struct {
	TagID  string `json:"tagId"`
	Exceed bool   `json:"exceed"`
	Excess bool   `json:"excess"`
	Data   []any  `json:"data"`
}

type alarmItem struct {
	ID          string `json:"id"`
	CN          string `json:"cn"`
	Description string `json:"description"`
	TagID       string `json:"tagId"`
	Fired       any    `json:"fired"`
	Finish      any    `json:"finish"`
	Acked       any    `json:"acked"`
}

func parsePoint(raw any) (Point, bool, bool) {
	row, ok := raw.([]any)
	if !ok || len(row) < 2 {
		return Point{}, false, false
	}
	ts := parseTimeValue(row[0])
	if ts == nil {
		return Point{}, false, false
	}
	point := Point{Time: *ts}
	if len(row) > 2 {
		point.Quality = parseQuality(row[2])
	}
	if row[1] == nil {
		return point, true, true
	}
	if value, ok := asFloat(row[1]); ok {
		point.Value = &value
		return point, true, true
	}
	text := stringify(row[1])
	point.Text = &text
	return point, false, true
}

func parseQuality(raw any) *int64 {
	if raw == nil {
		return nil
	}
	value, ok := asFloat(raw)
	if !ok {
		return nil
	}
	q := int64(value)
	return &q
}

func parseTimeValue(raw any) *time.Time {
	switch v := raw.(type) {
	case nil:
		return nil
	case string:
		if strings.TrimSpace(v) == "" {
			return nil
		}
		parsed, err := parseTimeString(v)
		if err != nil {
			return nil
		}
		return &parsed
	case float64:
		return microsToTime(int64(v))
	case json.Number:
		n, err := v.Int64()
		if err != nil {
			f, ferr := v.Float64()
			if ferr != nil {
				return nil
			}
			n = int64(f)
		}
		return microsToTime(n)
	default:
		value, ok := asFloat(v)
		if !ok {
			return nil
		}
		return microsToTime(int64(value))
	}
}

func parseTimeString(value string) (time.Time, error) {
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05.999999999Z07:00",
		"2006-01-02 15:04:05Z07:00",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
	}
	var last error
	for _, layout := range layouts {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed, nil
		}
		last = err
	}
	if n, err := strconv.ParseInt(value, 10, 64); err == nil {
		return *microsToTime(n), nil
	}
	return time.Time{}, last
}

func microsToTime(micros int64) *time.Time {
	if micros == 0 {
		return nil
	}
	sec := micros / 1_000_000
	nsec := (micros % 1_000_000) * 1000
	ts := time.Unix(sec, nsec).UTC()
	return &ts
}

func asFloat(raw any) (float64, bool) {
	switch v := raw.(type) {
	case float64:
		return v, true
	case json.Number:
		f, err := v.Float64()
		return f, err == nil
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func stringify(raw any) string {
	switch v := raw.(type) {
	case string:
		return v
	default:
		data, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprint(v)
		}
		return string(data)
	}
}

func apiError(body []byte) error {
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" || trimmed[0] != '{' {
		return nil
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil
	}
	if _, ok := payload["data"]; ok {
		return nil
	}
	if message := errorMessage(payload["error"]); message != "" {
		return fmt.Errorf("%w: %s", errBadStatus, message)
	}
	if message := errorMessage(payload["detail"]); message != "" {
		return fmt.Errorf("%w: %s", errBadStatus, message)
	}
	return nil
}

func errorMessage(raw any) string {
	switch v := raw.(type) {
	case nil:
		return ""
	case string:
		return v
	case map[string]any:
		if message, ok := v["message"].(string); ok && message != "" {
			return message
		}
		if message, ok := v["msg"].(string); ok && message != "" {
			return message
		}
		if detail, ok := v["detail"]; ok {
			return errorMessage(detail)
		}
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			if message := errorMessage(item); message != "" {
				parts = append(parts, message)
			}
		}
		return strings.Join(parts, "; ")
	}
	return ""
}
