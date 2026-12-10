package peresvet

import (
	"errors"
	"net/url"
	"testing"
	"time"
)

func TestDataQueryHistory(t *testing.T) {
	start := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	finish := start.Add(time.Hour)
	q, err := DataQuery(HistoryRequest{
		TagIDs:   []string{"id-1", "id-1", "{id-2,id-3}"},
		Start:    start,
		Finish:   finish,
		Actual:   true,
		MaxCount: 800,
	})
	if err != nil {
		t.Fatal(err)
	}
	ids := q["tagId"].([]string)
	if len(ids) != 3 || ids[0] != "id-1" || ids[2] != "id-3" {
		t.Fatalf("tagId = %#v", q["tagId"])
	}
	if q["start"] != "2026-11-20T10:00:00Z" {
		t.Fatalf("start = %#v", q["start"])
	}
	if q["actual"] != true || q["maxCount"] != 800 || q["format"] != true {
		t.Fatalf("query = %#v", q)
	}
	if _, ok := q["count"]; ok {
		t.Fatal("count не нужен: объём ограничивает maxCount")
	}
}

func TestDataQuerySingleAndCurrent(t *testing.T) {
	finish := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	q, err := DataQuery(HistoryRequest{TagIDs: []string{"only"}, Finish: finish, Current: true, MaxCount: 10})
	if err != nil {
		t.Fatal(err)
	}
	if q["tagId"] != "only" {
		t.Fatalf("tagId = %#v", q["tagId"])
	}
	if _, ok := q["start"]; ok {
		t.Fatal("текущее значение не задаёт start")
	}
	if _, ok := q["maxCount"]; ok {
		t.Fatal("текущее значение не задаёт maxCount")
	}
	if q["finish"] != "2026-11-20T12:00:00Z" {
		t.Fatalf("finish = %#v", q["finish"])
	}
}

func TestDataQueryRequiresTag(t *testing.T) {
	_, err := DataQuery(HistoryRequest{})
	if !errors.Is(err, ErrNoTag) {
		t.Fatalf("err = %v", err)
	}
}

func TestAlarmQueryEpisodeList(t *testing.T) {
	start := time.Date(2026, 11, 20, 8, 0, 0, 0, time.UTC)
	finish := start.Add(2 * time.Hour)
	q := AlarmQuery(AlarmRequest{
		ParentID:    "obj-1",
		GetChildren: true,
		Start:       start,
		Finish:      finish,
	})
	if q["fired"] != false || q["getChildren"] != true || q["count"] != 500 {
		t.Fatalf("query = %#v", q)
	}
	if q["parentId"].([]string)[0] != "obj-1" {
		t.Fatalf("parentId = %#v", q["parentId"])
	}
	if q["start"] == "" || q["finish"] == "" {
		t.Fatalf("период не задан: %#v", q)
	}
}

func TestAlarmQueryURLKeepsFiredExplicit(t *testing.T) {
	endpoint, err := queryURL("https://host/v1/", "alarms/", AlarmQuery(AlarmRequest{GetChildren: true}))
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	if _, ok := query["q"]; ok || query.Get("fired") != "false" || query.Get("format") != "true" || query.Get("count") != "500" {
		t.Fatalf("query = %s", parsed.RawQuery)
	}
}

func TestAlarmQueryActiveOnlyOmitsCount(t *testing.T) {
	q := AlarmQuery(AlarmRequest{FiredOnly: true, Count: 10})
	if _, ok := q["count"]; ok {
		t.Fatal("при fired=true платформа игнорирует count, плагин его не шлёт")
	}
	if q["fired"] != true {
		t.Fatalf("fired = %#v", q["fired"])
	}
}
