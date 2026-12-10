package peresvet

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClientHistoryAndPing(t *testing.T) {
	var gotPath string
	var gotQuery map[string][]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/data/"):
			gotPath = r.URL.Path
			gotQuery = r.URL.Query()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[{"tagId":"t1","data":[["2026-11-20T10:00:00Z", 4, 0]]}]}`))
		case r.URL.Path == "/v1/" || r.URL.Path == "/v1":
			_, _ = w.Write([]byte(`"1.2.3"`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := NewClient(srv.URL+"/v1", srv.Client())
	version, err := client.Ping(context.Background())
	if err != nil || version != `"1.2.3"` {
		t.Fatalf("ping = %q, %v", version, err)
	}
	series, err := client.History(context.Background(), HistoryRequest{
		TagIDs:   []string{"t1"},
		Names:    map[string]string{"t1": "Уровень"},
		Start:    time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC),
		Finish:   time.Date(2026, 11, 20, 11, 0, 0, 0, time.UTC),
		MaxCount: 100,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(gotPath, "/v1/data/") {
		t.Fatalf("path = %s", gotPath)
	}
	if _, ok := gotQuery["q"]; ok {
		t.Fatalf("запрос не должен собирать параметр q: %#v", gotQuery)
	}
	if len(gotQuery["tagId"]) != 1 || gotQuery["tagId"][0] != "t1" || gotQuery["maxCount"][0] != "100" || gotQuery["format"][0] != "true" {
		t.Fatalf("query = %#v", gotQuery)
	}
	if len(series) != 1 || series[0].Name != "Уровень" || series[0].Points[0].Value == nil || *series[0].Points[0].Value != 4 {
		t.Fatalf("series = %+v", series)
	}
}

func TestClientChildrenMergesTags(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		filter := r.URL.Query().Get("filter")
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(r.URL.Path, "/objects/") {
			_, _ = w.Write([]byte(`{"data":[{"id":"obj","dn":"cn=Насос,cn=objects,cn=prs","attributes":{"cn":["Насос"],"objectClass":["prsObject"]}}]}`))
			return
		}
		if strings.Contains(filter, "prsTag") {
			_, _ = w.Write([]byte(`{"data":[{"id":"tag","dn":"cn=Давление,cn=Насос,cn=objects,cn=prs","attributes":{"cn":["Давление"],"objectClass":["prsTag"],"prsStep":["FALSE"]}}]}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	nodes, err := NewClient(srv.URL+"/v1/", srv.Client()).Children(context.Background(), "objects", "parent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 2 || nodes[0].Kind != KindObject || nodes[1].Kind != KindTag {
		t.Fatalf("nodes = %+v", nodes)
	}
}

func TestClientHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"detail":"нет такого узла"}`))
	}))
	defer srv.Close()

	_, err := NewClient(srv.URL+"/v1", srv.Client()).Ping(context.Background())
	if err == nil || !strings.Contains(err.Error(), "нет такого узла") {
		t.Fatalf("err = %v", err)
	}
}
