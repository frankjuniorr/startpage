package dashboard

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/frankjuniorr/startpage/api/internal/homeassistant"
	"github.com/frankjuniorr/startpage/api/internal/homepage"
)

func fake(t *testing.T, answers map[string]string) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if body, ok := answers[r.URL.Path]; ok {
			w.Write([]byte(body))
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestData(t *testing.T) {
	page := fake(t, map[string]string{
		"/api/services": `[{"name":"Lab","services":[{"name":"Proxmox","widgets":[{"type":"proxmox","index":0}]}]}]`,
		"/api/services/proxy": `{"data":[{"type":"node","node":"pve","status":"online","cpu":0.25,"maxcpu":12,"mem":8,"maxmem":32,"disk":1,"maxdisk":4},
			{"type":"qemu","name":"b","status":"stopped"},{"type":"qemu","name":"a","status":"running","maxmem":4},
			{"type":"qemu","name":"tpl","template":1},{"type":"storage","storage":"local","disk":1,"maxdisk":2}]}`,
		"/api/widgets/kubernetes": `{"cluster":{"cpu":{"percent":2},"memory":{"free":6,"total":16}},"nodes":[]}`,
		"/api/widgets":            `[{"type":"glances","options":{"index":3,"label":"netuno","version":5}}]`,
		"/api/widgets/glances":    `{"cpu":{"total":18},"mem":{"available":1,"total":4}}`,
	})
	house := fake(t, map[string]string{"/api/states": `[
		{"entity_id":"person.ana","state":"home","attributes":{"friendly_name":"Ana"}},
		{"entity_id":"light.sala","state":"off","attributes":{"friendly_name":"Sala"}},
		{"entity_id":"light.morta","state":"unavailable","attributes":{}},
		{"entity_id":"media_player.som","state":"playing","attributes":{"friendly_name":"Som","media_title":"Faixa"}},
		{"entity_id":"sensor.x","state":"1","attributes":{}}]`})

	got := New(homepage.New(page, ""), homeassistant.New(house, "t", "")).Data(context.Background())

	if len(got.Hosts) != 1 || got.Hosts[0].CPU != 25 || !got.Hosts[0].Running || got.Hosts[0].Disk.Total != 4 {
		t.Errorf("hosts: %+v", got.Hosts)
	}
	if len(got.VMs) != 2 || got.VMs[0].Name != "a" || got.VMs[1].Running {
		t.Errorf("vms: %+v", got.VMs)
	}
	if len(got.Storages) != 1 || got.Storages[0].Total != 2 {
		t.Errorf("storages: %+v", got.Storages)
	}
	if len(got.Cluster) != 1 || got.Cluster[0].Memory.Used != 10 {
		t.Errorf("cluster: %+v", got.Cluster)
	}
	if len(got.Others) != 1 || got.Others[0].Memory.Used != 3 {
		t.Errorf("others: %+v", got.Others)
	}
	h := got.Home
	if h == nil || len(h.People) != 1 || !h.People[0].On || len(h.Lights) != 1 || len(h.Playing) != 1 || h.Playing[0].Detail != "Faixa" {
		t.Errorf("home: %+v", h)
	}
}

type agent struct {
	calls int
	err   error
}

func (a *agent) States(context.Context) ([]homeassistant.State, error) { return nil, nil }
func (a *agent) Ask(context.Context, string) (string, error) {
	a.calls++
	return "tudo calmo", a.err
}

// The agent costs money: check exactly when it is asked.
func TestSummaryIsRationed(t *testing.T) {
	a := &agent{}
	d := New(nil, a)
	now := time.Now()
	d.now = func() time.Time { return now }
	ask := func(after time.Duration, force bool, calls int) {
		t.Helper()
		now = now.Add(after)
		d.Summary(context.Background(), force)
		if a.calls != calls {
			t.Fatalf("after %v force=%v: %d calls, want %d", after, force, a.calls, calls)
		}
	}
	ask(0, false, 1)
	ask(30*time.Second, true, 1) // too soon even by hand
	ask(time.Minute, false, 1)   // still fresh
	ask(0, true, 2)
	ask(16*time.Minute, false, 3)
	a.err = errors.New("no credits")
	ask(16*time.Minute, false, 4)
	ask(10*time.Second, true, 4) // a failure is not retried at once
	ask(time.Minute, false, 5)
}

func TestSummaryWithoutHouse(t *testing.T) {
	if _, err := New(nil, nil).Summary(context.Background(), true); !errors.Is(err, ErrNoHouse) {
		t.Fatal(err)
	}
}
