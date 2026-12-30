package provider_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MeshBench/meshbench/internal/world/provider"
)

func TestCoreScopeNodesCarryTheirNoiseFloor(t *testing.T) {
	observers := `{"observers":[{"id":"AB01","noise_floor":-97,"radio":"869.617981,62.5,8,8"},{"id":"AB02","noise_floor":0,"radio":"869.6,62.5,8,8"}]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/observers" && observers == "":
			http.NotFound(w, r)
		case r.URL.Path == "/api/observers":
			_, _ = io.WriteString(w, observers)
		default:
			_, _ = io.WriteString(w, `{"nodes":[{"name":"a","public_key":"ab01"},{"name":"b","public_key":"ab02"}]}`)
		}
	}))
	defer srv.Close()
	cs := &provider.CoreScope{BaseURL: srv.URL}
	got, err := cs.Nodes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got[0].NoiseFloorDBm != -97 || got[0].NoiseBandwidthHz != 62_500 || got[1].NoiseFloorDBm != 0 {
		t.Errorf("read %+v", got)
	}
	observers = ""
	if got, err = cs.Nodes(context.Background()); err != nil || len(got) != 2 {
		t.Errorf("a deployment without observers: %d nodes, %v", len(got), err)
	}
}
