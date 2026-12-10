package peresvet

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

const maxBody = 32 << 20

// Client ходит в API платформы. HTTP-клиент снаружи: Grafana подставляет
// TLS, basic auth и таймауты источника данных.
type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 30 * time.Second}
	}
	return &Client{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/") + "/",
		http:    httpClient,
	}
}

// Ping запрашивает корень API. Платформа отвечает 200 и номером версии.
func (c *Client) Ping(ctx context.Context) (string, error) {
	body, err := c.get(ctx, "")
	if err != nil {
		return "", err
	}
	text := strings.TrimSpace(string(body))
	if len(text) > 300 {
		text = text[:300]
	}
	return text, nil
}

// Children возвращает один уровень дерева. Под объектом теги запрашиваются отдельно.
func (c *Client) Children(ctx context.Context, root, parent string) ([]Node, error) {
	path, query, err := ChildrenQuery(root, parent)
	if err != nil {
		return nil, err
	}
	nodes, err := c.nodes(ctx, path, query)
	if err != nil {
		return nil, err
	}
	if root == "objects" && strings.TrimSpace(parent) != "" {
		tags, err := c.nodes(ctx, "tags/", TagChildrenQuery(parent))
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, tags...)
	}
	return dedupeNodes(nodes), nil
}

// Search ищет узлы по подстроке cn.
func (c *Client) Search(ctx context.Context, root, text string) ([]Node, error) {
	calls, err := SearchQueries(root, text)
	if err != nil {
		return nil, err
	}
	var nodes []Node
	for _, call := range calls {
		found, err := c.nodes(ctx, call.Path, call.Query)
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, found...)
	}
	nodes = dedupeNodes(nodes)
	sort.Slice(nodes, func(i, j int) bool {
		return strings.ToLower(nodes[i].Name) < strings.ToLower(nodes[j].Name)
	})
	if len(nodes) > 50 {
		nodes = nodes[:50]
	}
	return nodes, nil
}

// History читает GET /v1/data/.
func (c *Client) History(ctx context.Context, req HistoryRequest) ([]Series, error) {
	q, err := DataQuery(req)
	if err != nil {
		return nil, err
	}
	body, err := c.getQuery(ctx, "data/", q)
	if err != nil {
		return nil, err
	}
	return ParseDataResponse(body, req.Names, req.Steps)
}

// Alarms читает GET /v1/alarms/.
func (c *Client) Alarms(ctx context.Context, req AlarmRequest) ([]Alarm, error) {
	body, err := c.getQuery(ctx, "alarms/", AlarmQuery(req))
	if err != nil {
		return nil, err
	}
	return ParseAlarmResponse(body)
}

func (c *Client) nodes(ctx context.Context, path string, query map[string]any) ([]Node, error) {
	body, err := c.getQuery(ctx, path, query)
	if err != nil {
		return nil, err
	}
	return ParseNodes(body)
}

func (c *Client) getQuery(ctx context.Context, path string, query map[string]any) ([]byte, error) {
	endpoint, err := queryURL(c.baseURL, path, query)
	if err != nil {
		return nil, err
	}
	return c.getURL(ctx, endpoint)
}

func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	return c.getURL(ctx, c.baseURL+strings.TrimLeft(path, "/"))
}

func (c *Client) getURL(ctx context.Context, endpoint string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message := strings.TrimSpace(string(body))
		if decoded := apiError(body); decoded != nil {
			return nil, decoded
		}
		if message == "" {
			message = resp.Status
		}
		return nil, fmt.Errorf("%w: %s", errBadStatus, message)
	}
	return body, nil
}

func dedupeNodes(nodes []Node) []Node {
	seen := map[string]struct{}{}
	out := make([]Node, 0, len(nodes))
	for _, node := range nodes {
		if node.ID == "" {
			continue
		}
		if _, ok := seen[node.ID]; ok {
			continue
		}
		seen[node.ID] = struct{}{}
		out = append(out, node)
	}
	return out
}
