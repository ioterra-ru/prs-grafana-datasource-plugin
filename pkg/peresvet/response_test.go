package peresvet

import (
	"strings"
	"testing"
	"time"
)

func TestParseDataResponse(t *testing.T) {
	body := []byte(`{
		"data": [{
			"exceed": true,
			"tagId": "tag-1",
			"data": [
				["2026-11-20T10:00:00+03:00", 1.5, null],
				[1763632800000000, null, 100],
				["2026-11-20T10:02:00Z", "открыт", 0]
			]
		}]
	}`)
	series, err := ParseDataResponse(body, map[string]string{"tag-1": "Давление"}, map[string]bool{"tag-1": true})
	if err != nil {
		t.Fatal(err)
	}
	if len(series) != 1 {
		t.Fatalf("series = %d", len(series))
	}
	got := series[0]
	if got.Name != "Давление" || !got.Step || !got.Exceed || got.Numeric {
		t.Fatalf("series meta = %+v", got)
	}
	if len(got.Points) != 3 {
		t.Fatalf("points = %d", len(got.Points))
	}
	if got.Points[0].Value == nil || *got.Points[0].Value != 1.5 || got.Points[0].Quality != nil {
		t.Fatalf("point0 = %+v", got.Points[0])
	}
	if got.Points[0].Time.UTC().Hour() != 7 {
		t.Fatalf("time = %s", got.Points[0].Time)
	}
	if got.Points[1].Value != nil || got.Points[1].Quality == nil || *got.Points[1].Quality != 100 {
		t.Fatalf("point1 = %+v", got.Points[1])
	}
	if got.Points[1].Time.UnixMicro() != 1763632800000000 {
		t.Fatalf("micros = %d", got.Points[1].Time.UnixMicro())
	}
	if got.Points[2].Text == nil || *got.Points[2].Text != "открыт" {
		t.Fatalf("point2 = %+v", got.Points[2])
	}
}

func TestParseDataResponsePlatformError(t *testing.T) {
	_, err := ParseDataResponse([]byte(`{"error":{"code":422,"message":"тег не найден"}}`), nil, nil)
	if err == nil || !strings.Contains(err.Error(), "тег не найден") {
		t.Fatalf("err = %v", err)
	}
}

func TestParseAlarmResponse(t *testing.T) {
	body := []byte(`{"data":[
		{"id":"a1","cn":"Высокий уровень","description":"бак","tagId":"t1","fired":"2026-11-17T19:10:58.571809+03:00","finish":null,"acked":null},
		{"id":"a2","cn":"","fired":null}
	]}`)
	alarms, err := ParseAlarmResponse(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(alarms) != 1 {
		t.Fatalf("alarms = %+v", alarms)
	}
	if alarms[0].Name != "Высокий уровень" || alarms[0].Description != "бак" || alarms[0].Fired == nil {
		t.Fatalf("alarm = %+v", alarms[0])
	}
	if alarms[0].Fired.UTC().Format(time.RFC3339Nano) != "2026-11-17T16:10:58.571809Z" {
		t.Fatalf("fired = %s", alarms[0].Fired.UTC())
	}
}

func TestParseNodes(t *testing.T) {
	body := []byte(`{"data":[{
		"id":"id-1",
		"dn":"cn=Давление,cn=Насос,cn=objects,cn=prs",
		"attributes":{
			"cn":["Давление"],
			"description":["бар"],
			"objectClass":["prsTag"],
			"prsStep":["TRUE"]
		}
	}]}`)
	nodes, err := ParseNodes(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 1 {
		t.Fatalf("nodes = %+v", nodes)
	}
	node := nodes[0]
	if node.Kind != KindTag || !node.Step || node.Name != "Давление" || node.Description != "бар" {
		t.Fatalf("node = %+v", node)
	}
	if node.Path != "objects / Насос / Давление" {
		t.Fatalf("path = %q", node.Path)
	}
}
