package peresvet

import (
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// ChildrenQuery — query-параметры одного уровня иерархии.
// Папки prsFolder запрашиваются явно: без этого сервис оставляет только свой класс.
func ChildrenQuery(root, parent string) (string, map[string]any, error) {
	base := strings.TrimSpace(parent)
	if base == "" {
		base = root
	}
	if root != "objects" && root != "tags" {
		return "", nil, fmt.Errorf("неизвестный корень иерархии %q", root)
	}
	attrs := []string{"cn", "description", "objectClass", "prsStep"}
	body := map[string]any{
		"base":       base,
		"scope":      1,
		"deref":      true,
		"attributes": attrs,
	}
	if root == "tags" {
		// Папки в ветке «Теги» отдаёт сервис тегов, объекты их не видят.
		body["filter"] = map[string]any{"objectClass": []string{"prsTag", "prsFolder"}}
		return "tags/", body, nil
	}
	body["filter"] = map[string]any{"objectClass": []string{"prsObject", "prsFolder"}}
	return "objects/", body, nil
}

// TagChildrenQuery — теги, висящие на объекте или папке. Корень «Теги» ими уже покрыт.
func TagChildrenQuery(parent string) map[string]any {
	return map[string]any{
		"base":       parent,
		"scope":      1,
		"deref":      true,
		"attributes": []string{"cn", "description", "objectClass", "prsStep"},
		"filter":     map[string]any{"objectClass": []string{"prsTag"}},
	}
}

// SearchQueries — подстрочный поиск cn. Звёздочки пользователя экранируются.
func SearchQueries(root, text string) ([]searchCall, error) {
	pattern := ldapContains(text)
	if pattern == "" {
		return nil, fmt.Errorf("пустой поиск")
	}
	attrs := []string{"cn", "description", "objectClass", "prsStep"}
	tagFilter := map[string]any{
		"cn":          []string{pattern},
		"objectClass": []string{"prsTag"},
	}
	objectFilter := map[string]any{
		"cn":          []string{pattern},
		"objectClass": []string{"prsObject", "prsFolder"},
	}
	tagBody := func(base string) map[string]any {
		return map[string]any{
			"base": base, "scope": 2, "deref": true,
			"attributes": attrs, "filter": tagFilter,
		}
	}
	switch root {
	case "tags":
		return []searchCall{{Path: "tags/", Query: tagBody("tags")}}, nil
	case "objects":
		return []searchCall{
			{Path: "objects/", Query: map[string]any{
				"base": "objects", "scope": 2, "deref": true,
				"attributes": attrs, "filter": objectFilter,
			}},
			{Path: "tags/", Query: tagBody("objects")},
		}, nil
	case "", "any":
		return []searchCall{
			{Path: "objects/", Query: map[string]any{
				"base": "objects", "scope": 2, "deref": true,
				"attributes": attrs, "filter": objectFilter,
			}},
			{Path: "tags/", Query: tagBody("objects")},
			{Path: "tags/", Query: tagBody("tags")},
		}, nil
	default:
		return nil, fmt.Errorf("неизвестный корень иерархии %q", root)
	}
}

type searchCall struct {
	Path  string
	Query map[string]any
}

// ParseNodes читает ответ чтения иерархии.
func ParseNodes(body []byte) ([]Node, error) {
	if err := apiError(body); err != nil {
		return nil, err
	}
	var payload struct {
		Data []nodeItem `json:"data"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("%w: %v", errBadPayload, err)
	}
	out := make([]Node, 0, len(payload.Data))
	seen := map[string]struct{}{}
	for _, item := range payload.Data {
		if item.ID == "" {
			continue
		}
		if _, ok := seen[item.ID]; ok {
			continue
		}
		seen[item.ID] = struct{}{}
		out = append(out, Node{
			ID:          item.ID,
			Name:        firstString(item.Attributes["cn"], item.ID),
			Description: firstString(item.Attributes["description"], ""),
			Kind:        kindOf(firstString(item.Attributes["objectClass"], "")),
			Step:        ldapBool(item.Attributes["prsStep"]),
			Path:        pathFromDN(item.DN),
		})
	}
	return out, nil
}

type nodeItem struct {
	ID         string         `json:"id"`
	DN         string         `json:"dn"`
	Attributes map[string]any `json:"attributes"`
}

func kindOf(class string) string {
	switch class {
	case "prsObject":
		return KindObject
	case "prsFolder":
		return KindFolder
	case "prsTag":
		return KindTag
	case "prsAlert":
		return KindAlert
	default:
		return KindNode
	}
}

func firstString(raw any, fallback string) string {
	switch v := raw.(type) {
	case nil:
		return fallback
	case string:
		if v == "" {
			return fallback
		}
		return v
	case []any:
		for _, item := range v {
			if text, ok := item.(string); ok && text != "" {
				return text
			}
		}
	}
	return fallback
}

func ldapBool(raw any) bool {
	text := strings.ToUpper(firstString(raw, ""))
	return text == "TRUE" || text == "1"
}

// ldapContains экранирует скобки и звёзды, затем оборачивает образец звёздами.
func ldapContains(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	var b strings.Builder
	b.WriteByte('*')
	for _, r := range text {
		switch r {
		case '\\', '*', '(', ')', '\x00':
			fmt.Fprintf(&b, "\\%02x", r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('*')
	return b.String()
}

func pathFromDN(dn string) string {
	if dn == "" {
		return ""
	}
	parts := splitDN(dn)
	names := make([]string, 0, len(parts))
	for _, part := range parts {
		key, value, ok := strings.Cut(part, "=")
		if !ok || !strings.EqualFold(key, "cn") {
			continue
		}
		value = unescapeDN(strings.TrimSpace(value))
		if value == "" || strings.EqualFold(value, "prs") {
			continue
		}
		names = append(names, value)
	}
	// DN идёт от листа к корню.
	for i, j := 0, len(names)-1; i < j; i, j = i+1, j-1 {
		names[i], names[j] = names[j], names[i]
	}
	return strings.Join(names, " / ")
}

func unescapeDN(value string) string {
	var b strings.Builder
	escaped := false
	for _, r := range value {
		if escaped {
			b.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' {
			escaped = true
			continue
		}
		b.WriteRune(r)
	}
	if escaped {
		b.WriteByte('\\')
	}
	return b.String()
}

func splitDN(dn string) []string {
	var parts []string
	var b strings.Builder
	escaped := false
	for _, r := range dn {
		if escaped {
			b.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' {
			escaped = true
			b.WriteRune(r)
			continue
		}
		if r == ',' {
			parts = append(parts, strings.TrimSpace(b.String()))
			b.Reset()
			continue
		}
		b.WriteRune(r)
	}
	if tail := strings.TrimSpace(b.String()); tail != "" {
		parts = append(parts, tail)
	}
	return parts
}

// queryURL ставит поля запроса отдельными ключами: tagId, format, start, filter.
// filter остаётся JSON-строкой: так его принимает чтение иерархии.
// Список повторяется ключом, как ждёт FastAPI: tagId=a&tagId=b.
func queryURL(base, path string, params map[string]any) (string, error) {
	u, err := url.Parse(strings.TrimRight(base, "/") + "/" + strings.TrimLeft(path, "/"))
	if err != nil {
		return "", err
	}
	values := url.Values{}
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if err := appendQuery(values, key, params[key]); err != nil {
			return "", err
		}
	}
	u.RawQuery = values.Encode()
	return u.String(), nil
}

func appendQuery(values url.Values, key string, raw any) error {
	switch v := raw.(type) {
	case nil:
		return nil
	case string:
		values.Set(key, v)
	case bool:
		values.Set(key, strconv.FormatBool(v))
	case int:
		values.Set(key, strconv.Itoa(v))
	case []string:
		for _, item := range v {
			values.Add(key, item)
		}
	case map[string]any:
		encoded, err := json.Marshal(v)
		if err != nil {
			return err
		}
		values.Set(key, string(encoded))
	default:
		return fmt.Errorf("неизвестный тип параметра %s", key)
	}
	return nil
}
