package plugin

import (
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"

	"prs-grafana-datasource-plugin/pkg/peresvet"
)

func TestSelectedTagsExpandsGrafanaMultiValue(t *testing.T) {
	tags := selectedTags(queryModel{
		Tags: []tagRef{{ID: "{tag-1,tag-2}", Name: "переменная", Step: true}},
	})
	if len(tags) != 2 || tags[0].ID != "tag-1" || tags[1].ID != "tag-2" {
		t.Fatalf("tags = %+v", tags)
	}
	if tags[0].Name != "tag-1" || !tags[0].Step {
		t.Fatalf("name/step = %+v", tags[0])
	}
}

func TestSelectedTagsKeepsSingleName(t *testing.T) {
	tags := selectedTags(queryModel{TagID: "tag-1", TagName: "Давление", Step: true})
	if len(tags) != 1 || tags[0].Name != "Давление" || !tags[0].Step {
		t.Fatalf("tags = %+v", tags)
	}
}

func TestSeriesFrame(t *testing.T) {
	value := 4.0
	quality := int64(100)
	frames := seriesFrames([]peresvet.Series{{
		TagID:   "tag-1",
		Name:    "Уровень",
		Step:    true,
		Exceed:  true,
		Numeric: true,
		Points: []peresvet.Point{{
			Time:    time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC),
			Value:   &value,
			Quality: &quality,
		}},
	}})
	if len(frames) != 1 {
		t.Fatalf("frames = %d", len(frames))
	}
	frame := frames[0]
	if frame.Name != "Уровень" || len(frame.Fields) != 3 {
		t.Fatalf("frame = %s fields %d", frame.Name, len(frame.Fields))
	}
	if frame.Fields[1].Config == nil || frame.Fields[1].Config.DisplayNameFromDS != "Уровень" {
		t.Fatalf("value config = %+v", frame.Fields[1].Config)
	}
	if frame.Fields[1].Config.Custom["lineInterpolation"] != "stepAfter" {
		t.Fatalf("custom = %#v", frame.Fields[1].Config.Custom)
	}
	if frame.Fields[2].Name != "quality" {
		t.Fatalf("quality field = %s", frame.Fields[2].Name)
	}
	if frame.Meta == nil || len(frame.Meta.Notices) != 1 {
		t.Fatalf("notices = %+v", frame.Meta)
	}
}

func TestResourceQueryReadsURL(t *testing.T) {
	values := resourceQuery(&backend.CallResourceRequest{
		Path: "tree",
		URL:  "/tree?root=objects&parent=abc",
	})
	if values.Get("root") != "objects" || values.Get("parent") != "abc" {
		t.Fatalf("query = %v", values)
	}
}

func TestAlarmFrameFieldNames(t *testing.T) {
	fired := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	frame := alarmFrame([]peresvet.Alarm{{
		ID:    "a1",
		Name:  "Высокий уровень",
		Fired: &fired,
		TagID: "tag-1",
	}})
	want := []string{"time", "timeEnd", "title", "text", "id", "tagId", "acked"}
	if len(frame.Fields) != len(want) {
		t.Fatalf("fields = %d", len(frame.Fields))
	}
	for i, name := range want {
		if frame.Fields[i].Name != name {
			t.Fatalf("field %d = %s", i, frame.Fields[i].Name)
		}
	}
	if frame.Fields[2].At(0) != "Высокий уровень" {
		t.Fatalf("title = %#v", frame.Fields[2].At(0))
	}
}
