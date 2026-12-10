package peresvet

import (
	"strings"
	"time"
)

// DataQuery собирает query-параметры GET /v1/data/.
// Контракт платформы: точки [время, значение, качество], format включает ISO 8601.
func DataQuery(req HistoryRequest) (map[string]any, error) {
	ids := compactIDs(req.TagIDs)
	if len(ids) == 0 {
		return nil, ErrNoTag
	}
	q := map[string]any{
		"format": true,
		"tagId":  tagIDValue(ids),
	}
	if req.Actual {
		q["actual"] = true
	}
	if req.Current {
		if !req.Finish.IsZero() {
			q["finish"] = formatTime(req.Finish)
		}
		return q, nil
	}
	if !req.Start.IsZero() {
		q["start"] = formatTime(req.Start)
	}
	if !req.Finish.IsZero() {
		q["finish"] = formatTime(req.Finish)
	}
	if req.MaxCount > 0 {
		q["maxCount"] = req.MaxCount
	}
	return q, nil
}

// AlarmQuery собирает query-параметры GET /v1/alarms/.
// fired=false вместе со start возвращает список срабатываний за период.
// fired=true — эпизод, активный на метке finish.
func AlarmQuery(req AlarmRequest) map[string]any {
	q := map[string]any{
		"format":      true,
		"fired":       req.FiredOnly,
		"getChildren": req.GetChildren,
	}
	if id := strings.TrimSpace(req.ParentID); id != "" {
		q["parentId"] = splitIDs(id)
	}
	if !req.Finish.IsZero() {
		q["finish"] = formatTime(req.Finish)
	}
	if req.FiredOnly {
		if !req.Start.IsZero() {
			q["start"] = formatTime(req.Start)
		}
		return q
	}
	if !req.Start.IsZero() {
		q["start"] = formatTime(req.Start)
	}
	count := req.Count
	if count <= 0 {
		count = 500
	}
	if count > 500 {
		count = 500
	}
	q["count"] = count
	return q
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

// ExpandIDs разбирает одно значение, список через запятую и формат Grafana {a,b}.
func ExpandIDs(ids []string) []string {
	return compactIDs(ids)
}

func tagIDValue(ids []string) any {
	if len(ids) == 1 {
		return ids[0]
	}
	return ids
}

func compactIDs(ids []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		for _, part := range splitIDs(id) {
			if _, ok := seen[part]; ok {
				continue
			}
			seen[part] = struct{}{}
			out = append(out, part)
		}
	}
	return out
}

// splitIDs разбирает одно значение, список через запятую и формат Grafana {a,b}.
func splitIDs(raw string) []string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "{")
	raw = strings.TrimSuffix(raw, "}")
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		part = strings.Trim(part, `"'`)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
