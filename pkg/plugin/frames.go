package plugin

import (
	"fmt"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data"

	"prs-grafana-datasource-plugin/pkg/peresvet"
)

func seriesFrames(series []peresvet.Series) data.Frames {
	frames := make(data.Frames, 0, len(series))
	for _, item := range series {
		frames = append(frames, seriesFrame(item))
	}
	return frames
}

func seriesFrame(item peresvet.Series) *data.Frame {
	times := make([]time.Time, len(item.Points))
	quality := make([]*int64, len(item.Points))
	var valueField *data.Field
	if item.Numeric {
		values := make([]*float64, len(item.Points))
		for i, point := range item.Points {
			times[i] = point.Time
			values[i] = point.Value
			quality[i] = point.Quality
		}
		valueField = data.NewField(item.Name, nil, values)
	} else {
		values := make([]*string, len(item.Points))
		for i, point := range item.Points {
			times[i] = point.Time
			values[i] = pointText(point)
			quality[i] = point.Quality
		}
		valueField = data.NewField(item.Name, nil, values)
	}
	valueField.Config = &data.FieldConfig{DisplayNameFromDS: item.Name}
	if item.Step {
		valueField.Config.Custom = stepStyle()
	}

	qualityField := data.NewField("quality", nil, quality)
	qualityField.Config = &data.FieldConfig{
		DisplayNameFromDS: "Качество",
		Custom:            hideFromViz(),
	}

	frame := data.NewFrame(item.Name, data.NewField("time", nil, times), valueField, qualityField)
	frame.Meta = &data.FrameMeta{PreferredVisualization: data.VisTypeGraph}
	if item.Exceed {
		frame.AppendNotices(data.Notice{
			Severity: data.NoticeSeverityWarning,
			Text:     "В архиве больше точек, чем помещается на панель. Значения усреднены.",
		})
	}
	return frame
}

func alarmFrame(alarms []peresvet.Alarm) *data.Frame {
	times := make([]time.Time, len(alarms))
	ends := make([]*time.Time, len(alarms))
	titles := make([]string, len(alarms))
	texts := make([]string, len(alarms))
	ids := make([]string, len(alarms))
	tagIDs := make([]string, len(alarms))
	acked := make([]*time.Time, len(alarms))
	for i, alarm := range alarms {
		times[i] = *alarm.Fired
		ends[i] = alarm.Finish
		titles[i] = alarm.Name
		texts[i] = alarmText(alarm)
		ids[i] = alarm.ID
		tagIDs[i] = alarm.TagID
		acked[i] = alarm.Acked
	}
	frame := data.NewFrame(
		"Тревоги",
		data.NewField("time", nil, times),
		data.NewField("timeEnd", nil, ends),
		data.NewField("title", nil, titles),
		data.NewField("text", nil, texts),
		data.NewField("id", nil, ids),
		data.NewField("tagId", nil, tagIDs),
		data.NewField("acked", nil, acked),
	)
	frame.Meta = &data.FrameMeta{PreferredVisualization: data.VisTypeTable}
	return frame
}

func alarmText(alarm peresvet.Alarm) string {
	state := "активна"
	if alarm.Finish != nil {
		state = "пропала"
	}
	if alarm.Acked != nil {
		state += ", квитирована"
	}
	if alarm.Description == "" {
		return state
	}
	return alarm.Description + " (" + state + ")"
}

func pointText(point peresvet.Point) *string {
	if point.Text != nil {
		return point.Text
	}
	if point.Value == nil {
		return nil
	}
	text := fmt.Sprint(*point.Value)
	return &text
}

func alarmFrames(alarms []peresvet.Alarm) data.Frames {
	return data.Frames{alarmFrame(alarms)}
}

func stepStyle() map[string]any {
	return map[string]any{
		"drawStyle":         "line",
		"lineInterpolation": "stepAfter",
		"spanNulls":         false,
	}
}

func hideFromViz() map[string]any {
	return map[string]any{
		"hideFrom": map[string]bool{"viz": true, "legend": true},
	}
}
