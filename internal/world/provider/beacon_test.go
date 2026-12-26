package provider

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type pages map[string]string

func (p pages) Do(r *http.Request) (*http.Response, error) {
	body, ok := p[r.URL.Query().Get("pageCursor")]
	if !ok || r.URL.Path != "/api/v1/nodes" {
		return &http.Response{StatusCode: 404, Status: "404 Not Found", Body: io.NopCloser(strings.NewReader("")), Request: r}, nil
	}
	return &http.Response{StatusCode: 200, Status: "200 OK", Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

func TestBeaconReadsEveryPageOfNodes(t *testing.T) {
	b := &Beacon{BaseURL: "http://b", HTTP: pages{
		"":     `{"items":[{"name":"Hill","publicKey":"AA","nodeTypeName":"repeater","lat":56.25,"lng":-3.5,"defaultScope":"#sco","lastSeen":1798308967556}],"hasMore":true,"nextPageCursor":"v1:2"}`,
		"v1:2": `{"items":[{"name":"Phone","publicKey":"BB","nodeTypeName":"companion","lastSeen":1}],"hasMore":false}`,
	}}
	got, err := b.Nodes(context.Background())
	if err != nil || len(got) != 2 {
		t.Fatalf("%+v, %v", got, err)
	}
	if h := got[0]; !h.HasPosition || h.Lat != 56.25 || h.Kind != "repeater" || h.DefaultScope != "sco" || h.UncertaintyKm == 0 || h.LastSeen.Year() != 2026 {
		t.Errorf("%+v", h)
	}
	if got[1].HasPosition {
		t.Error("a node that gave no position was put somewhere")
	}
}
