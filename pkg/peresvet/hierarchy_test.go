package peresvet

import (
	"net/url"
	"strings"
	"testing"
)

func TestLdapContainsEscapesFilterChars(t *testing.T) {
	got := ldapContains(`a*(b)\`)
	if got != `*a\2a\28b\29\5c*` {
		t.Fatalf("pattern = %q", got)
	}
}

func TestChildrenQuerySeparatesFolders(t *testing.T) {
	path, query, err := ChildrenQuery("objects", "")
	if err != nil {
		t.Fatal(err)
	}
	if path != "objects/" || query["base"] != "objects" || query["deref"] != true {
		t.Fatalf("path=%s query=%#v", path, query)
	}
	classes := query["filter"].(map[string]any)["objectClass"].([]string)
	if len(classes) != 2 || classes[1] != "prsFolder" {
		t.Fatalf("classes = %#v", classes)
	}

	path, query, err = ChildrenQuery("tags", "folder-1")
	if err != nil {
		t.Fatal(err)
	}
	if path != "tags/" || query["base"] != "folder-1" {
		t.Fatalf("path=%s query=%#v", path, query)
	}
}

func TestSearchQueriesAnyRoot(t *testing.T) {
	calls, err := SearchQueries("any", "насос")
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 3 {
		t.Fatalf("calls = %d", len(calls))
	}
	if calls[0].Path != "objects/" || calls[1].Query["base"] != "objects" || calls[2].Query["base"] != "tags" {
		t.Fatalf("calls = %#v", calls)
	}
}

func TestQueryURLUsesSeparateKeys(t *testing.T) {
	endpoint, err := queryURL("https://host/v1/", "data/", map[string]any{
		"tagId":    []string{"a", "b"},
		"format":   true,
		"actual":   false,
		"maxCount": 10,
		"start":    "2026-11-20T09:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	query := parsed.Query()
	if _, ok := query["q"]; ok {
		t.Fatalf("q = %s", parsed.RawQuery)
	}
	if len(query["tagId"]) != 2 || query["tagId"][0] != "a" || query["tagId"][1] != "b" {
		t.Fatalf("tagId = %#v", query["tagId"])
	}
	if query.Get("format") != "true" || query.Get("actual") != "false" || query.Get("maxCount") != "10" {
		t.Fatalf("query = %s", parsed.RawQuery)
	}

	_, tree, err := ChildrenQuery("objects", "")
	if err != nil {
		t.Fatal(err)
	}
	endpoint, err = queryURL("https://host/v1", "objects/", tree)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err = url.Parse(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	query = parsed.Query()
	if query.Get("base") != "objects" || query.Get("scope") != "1" || query.Get("deref") != "true" {
		t.Fatalf("tree query = %s", parsed.RawQuery)
	}
	if !strings.Contains(query.Get("filter"), "prsFolder") || len(query["attributes"]) != 4 {
		t.Fatalf("filter = %s attributes = %#v", query.Get("filter"), query["attributes"])
	}
}

func TestPathFromDN(t *testing.T) {
	got := pathFromDN(`cn=Давление,cn=Насос\,1,cn=objects,cn=prs`)
	if got != "objects / Насос,1 / Давление" {
		t.Fatalf("path = %q", got)
	}
}
