package plugin

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/httpclient"
	"github.com/grafana/grafana-plugin-sdk-go/backend/instancemgmt"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"

	"prs-grafana-datasource-plugin/pkg/peresvet"
)

type Datasource struct {
	client *peresvet.Client
}

func NewDatasource(ctx context.Context, settings backend.DataSourceInstanceSettings) (instancemgmt.Instance, error) {
	opts, err := settings.HTTPClientOptions(ctx)
	if err != nil {
		return nil, err
	}
	httpClient, err := httpclient.New(opts)
	if err != nil {
		return nil, err
	}
	return &Datasource{client: peresvet.NewClient(settings.URL, httpClient)}, nil
}

func (d *Datasource) Dispose() {}

func (d *Datasource) QueryData(ctx context.Context, req *backend.QueryDataRequest) (*backend.QueryDataResponse, error) {
	response := backend.NewQueryDataResponse()
	for _, query := range req.Queries {
		response.Responses[query.RefID] = d.query(ctx, query)
	}
	return response, nil
}

func (d *Datasource) CheckHealth(ctx context.Context, _ *backend.CheckHealthRequest) (*backend.CheckHealthResult, error) {
	version, err := d.client.Ping(ctx)
	if err != nil {
		return &backend.CheckHealthResult{
			Status:  backend.HealthStatusError,
			Message: err.Error(),
		}, nil
	}
	message := "Соединение установлено"
	if version != "" {
		message += ": " + version
	}
	return &backend.CheckHealthResult{Status: backend.HealthStatusOk, Message: message}, nil
}

func (d *Datasource) CallResource(ctx context.Context, req *backend.CallResourceRequest, sender backend.CallResourceResponseSender) error {
	if req.Method != http.MethodGet {
		return sender.Send(resourceResponse(http.StatusMethodNotAllowed, map[string]string{"message": "ожидается GET"}))
	}
	values := resourceQuery(req)
	var (
		nodes []peresvet.Node
		err   error
	)
	switch strings.Trim(req.Path, "/") {
	case "tree":
		nodes, err = d.client.Children(ctx, values.Get("root"), values.Get("parent"))
	case "search":
		nodes, err = d.client.Search(ctx, values.Get("root"), values.Get("q"))
	default:
		return sender.Send(resourceResponse(http.StatusNotFound, map[string]string{"message": "неизвестный ресурс"}))
	}
	if err != nil {
		log.DefaultLogger.Error("peresvet resource", "path", req.Path, "error", err)
		return sender.Send(resourceResponse(http.StatusBadGateway, map[string]string{"message": err.Error()}))
	}
	return sender.Send(resourceResponse(http.StatusOK, map[string]any{"nodes": nodes}))
}

type queryModel struct {
	QueryType   string   `json:"queryType"`
	TagID       string   `json:"tagId"`
	TagName     string   `json:"tagName"`
	Step        bool     `json:"step"`
	Tags        []tagRef `json:"tags"`
	Actual      bool     `json:"actual"`
	ParentID    string   `json:"parentId"`
	GetChildren *bool    `json:"getChildren"`
	FiredOnly   bool     `json:"firedOnly"`
}

type tagRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Step bool   `json:"step"`
}

func (d *Datasource) query(ctx context.Context, query backend.DataQuery) backend.DataResponse {
	var model queryModel
	if err := json.Unmarshal(query.JSON, &model); err != nil {
		return backend.ErrDataResponse(backend.StatusBadRequest, err.Error())
	}
	switch model.QueryType {
	case "alarms":
		return d.queryAlarms(ctx, query, model)
	case "current":
		return d.queryHistory(ctx, query, model, true)
	default:
		return d.queryHistory(ctx, query, model, false)
	}
}

func (d *Datasource) queryHistory(ctx context.Context, query backend.DataQuery, model queryModel, current bool) backend.DataResponse {
	tags := selectedTags(model)
	if len(tags) == 0 {
		return backend.ErrDataResponse(backend.StatusBadRequest, peresvet.ErrNoTag.Error())
	}
	ids := make([]string, len(tags))
	names := make(map[string]string, len(tags))
	steps := make(map[string]bool, len(tags))
	for i, tag := range tags {
		ids[i] = tag.ID
		names[tag.ID] = tag.Name
		steps[tag.ID] = tag.Step
	}
	maxCount := int(query.MaxDataPoints)
	if maxCount <= 0 {
		maxCount = 800
	}
	if maxCount > 5000 {
		maxCount = 5000
	}
	series, err := d.client.History(ctx, peresvet.HistoryRequest{
		TagIDs:   ids,
		Names:    names,
		Steps:    steps,
		Start:    query.TimeRange.From,
		Finish:   query.TimeRange.To,
		Actual:   model.Actual,
		MaxCount: maxCount,
		Current:  current,
	})
	if err != nil {
		return backend.ErrDataResponse(backend.StatusBadGateway, err.Error())
	}
	return backend.DataResponse{Frames: seriesFrames(fillMissing(series, tags))}
}

func (d *Datasource) queryAlarms(ctx context.Context, query backend.DataQuery, model queryModel) backend.DataResponse {
	getChildren := true
	if model.GetChildren != nil {
		getChildren = *model.GetChildren
	}
	alarms, err := d.client.Alarms(ctx, peresvet.AlarmRequest{
		ParentID:    model.ParentID,
		GetChildren: getChildren,
		FiredOnly:   model.FiredOnly,
		Start:       query.TimeRange.From,
		Finish:      query.TimeRange.To,
		Count:       500,
	})
	if err != nil {
		return backend.ErrDataResponse(backend.StatusBadGateway, err.Error())
	}
	return backend.DataResponse{Frames: alarmFrames(alarms)}
}

func selectedTags(model queryModel) []tagRef {
	base := make([]tagRef, 0, len(model.Tags)+1)
	for _, tag := range model.Tags {
		tag.ID = strings.TrimSpace(tag.ID)
		if tag.ID == "" {
			continue
		}
		base = append(base, tag)
	}
	if len(base) == 0 && strings.TrimSpace(model.TagID) != "" {
		base = append(base, tagRef{ID: model.TagID, Name: model.TagName, Step: model.Step})
	}
	out := make([]tagRef, 0, len(base))
	for _, tag := range base {
		ids := peresvet.ExpandIDs([]string{tag.ID})
		for _, id := range ids {
			name := tag.Name
			if name == "" || name == tag.ID || len(ids) > 1 {
				name = id
			}
			if len(ids) == 1 && tag.Name != "" && tag.Name != tag.ID {
				name = tag.Name
			}
			out = append(out, tagRef{ID: id, Name: name, Step: tag.Step})
		}
	}
	return out
}

func fillMissing(series []peresvet.Series, tags []tagRef) []peresvet.Series {
	byID := make(map[string]peresvet.Series, len(series))
	for _, item := range series {
		byID[item.TagID] = item
	}
	out := make([]peresvet.Series, 0, len(tags))
	seen := map[string]struct{}{}
	for _, tag := range tags {
		seen[tag.ID] = struct{}{}
		item, ok := byID[tag.ID]
		if !ok {
			item = peresvet.Series{TagID: tag.ID, Name: tag.Name, Step: tag.Step, Numeric: true}
		}
		if item.Name == "" {
			item.Name = tag.Name
		}
		out = append(out, item)
	}
	for _, item := range series {
		if _, ok := seen[item.TagID]; ok {
			continue
		}
		out = append(out, item)
	}
	return out
}

func resourceQuery(req *backend.CallResourceRequest) url.Values {
	if parsed, err := url.Parse(req.URL); err == nil && parsed.RawQuery != "" {
		return parsed.Query()
	}
	if parsed, err := url.Parse(req.Path); err == nil {
		return parsed.Query()
	}
	return url.Values{}
}

func resourceResponse(status int, payload any) *backend.CallResourceResponse {
	body, err := json.Marshal(payload)
	if err != nil {
		body = []byte(`{"message":"не удалось собрать ответ"}`)
		status = http.StatusInternalServerError
	}
	return &backend.CallResourceResponse{
		Status:  status,
		Headers: map[string][]string{"Content-Type": {"application/json"}},
		Body:    body,
	}
}
