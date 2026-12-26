package live

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/frankjuniorr/startpage/api/internal/homepage"
	"github.com/frankjuniorr/startpage/api/internal/links"
)

type memory struct{ list []links.Link }

func (m memory) Get(context.Context) (links.List, error) { return links.List{Links: m.list}, nil }
func (m memory) Replace(context.Context, int64, []links.Link) (links.List, error) {
	return links.List{}, nil
}

// fakeHomepage answers with the payload shapes observed on Homepage v2.11.0.
func fakeHomepage(t *testing.T) *httptest.Server {
	answers := map[string]string{
		"/api/services": `[{"name":"Homelab","services":[
			{"name":"Proxmox","href":"https://proxmox.example","ping":"10.0.0.1","widgets":[{"type":"proxmox","index":0}]},
			{"name":"Wiki.js","href":"https://wiki.example","siteMonitor":"https://wiki.example/_live"},
			{"name":"FreshRSS","widgets":[{"type":"freshrss","index":0}]}]}]`,
		"/api/ping":        `{"alive":true}`,
		"/api/siteMonitor": `{"status":503}`,
		"/api/services/proxy": `{"data":[{"type":"qemu","status":"running","template":0},
			{"type":"qemu","status":"stopped","template":0},{"type":"qemu","status":"stopped","template":1},{"type":"node"}],"unread":2}`,
		"/api/widgets/kubernetes": `{"cluster":{"cpu":{"percent":2.4},"memory":{"free":10868692000,"total":16145944000}},"nodes":[{"name":"indra","cpu":{"percent":2},"memory":{"free":1222764000,"total":4009816000}}]}`,
		"/api/widgets": `[{"type":"glances","options":{"index":3,"label":"netuno","version":5}},
			{"type":"openmeteo","options":{"index":4,"label":"Recife","latitude":-8,"longitude":-34}}]`,
		"/api/widgets/glances":   `{"cpu":{"total":18},"mem":{"available":3130515456,"total":4106055680,"percent":23.8}}`,
		"/api/widgets/openmeteo": `{"current_weather":{"temperature":27.2}}`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if body, ok := answers[r.URL.Path]; ok && r.Host == "homepage.example" {
			w.Write([]byte(body))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestRefresh(t *testing.T) {
	repo := memory{[]links.Link{
		{ID: "p", Name: "Proxmox", Source: "proxmox", Monitor: true},
		{ID: "w", Name: "Documentação", URL: "https://wiki.example/", Monitor: true}, // matched by address
		{ID: "x", Name: "Unknown", Monitor: true},
		{ID: "f", Name: "FreshRSS", Source: "freshrss", Monitor: true},
	}}
	srv := fakeHomepage(t)
	c := New(homepage.New(srv.URL, "homepage.example"), repo)
	start := time.Now()
	c.now = func() time.Time { return start }
	c.Refresh(context.Background())
	c.now = func() time.Time { return start.Add(12 * time.Minute) }
	c.Refresh(context.Background())

	s := c.Snapshot()
	if !s.Ready || !s.Available {
		t.Fatalf("snapshot: %+v", s)
	}
	if got := s.Links["p"]; got.State != "up" || got.Text != "1 de 2 VMs ligadas" {
		t.Errorf("proxmox: %+v", got)
	}
	if got := s.Links["w"]; got.State != "down" || got.DownMinutes != 12 {
		t.Errorf("wiki: %+v", got)
	}
	if got := s.Links["f"]; got.State != "up" || got.Text != "2 não lidas" {
		t.Errorf("freshrss: %+v", got)
	}
	if got := s.Links["x"]; got.State != "" {
		t.Errorf("unknown: %+v", got)
	}
	if len(s.Nodes) != 3 || s.Nodes[0] != (Node{"cluster", 2, "RAM livre: 10 de 15 GiB"}) || s.Nodes[2] != (Node{"netuno", 18, "RAM livre: 3 de 4 GiB"}) {
		t.Errorf("nodes: %+v", s.Nodes)
	}
	if s.Weather != "27 °C em Recife" {
		t.Errorf("weather: %q", s.Weather)
	}
}

func TestRefreshWithoutHomepage(t *testing.T) {
	c := New(homepage.New("http://127.0.0.1:1", ""), memory{})
	c.Refresh(context.Background())
	if s := c.Snapshot(); !s.Ready || s.Available {
		t.Fatalf("snapshot: %+v", s)
	}
}
