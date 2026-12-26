// Package live turns what Homepage knows into the small snapshot the page draws.
// Only these fields leave the server: the raw widget payloads stay here.
package live

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/frankjuniorr/startpage/api/internal/homepage"
	"github.com/frankjuniorr/startpage/api/internal/links"
)

// Source is what the collector needs from Homepage.
type Source interface {
	Services(context.Context) ([]homepage.Service, error)
	Up(context.Context, homepage.Service) (up, known bool, err error)
	Proxy(ctx context.Context, s homepage.Service, index int, endpoint string, out any) error
	Kubernetes(context.Context) ([]homepage.Usage, error)
	Widgets(context.Context) ([]homepage.Widget, error)
	Glances(context.Context, homepage.Widget) (homepage.Host, error)
	Temperature(context.Context, homepage.Widget) (float64, error)
}

// Status of one link.
type Status struct {
	State       string `json:"state"` // "up", "down" or "" when unknown
	DownMinutes int    `json:"downMinutes,omitempty"`
	Text        string `json:"text,omitempty"`
}

// Node is the load of a machine.
type Node struct {
	Name string `json:"name"`
	CPU  int    `json:"cpu"`
	RAM  string `json:"ram"`
}

// Snapshot is the answer of GET /api/live.
type Snapshot struct {
	Ready     bool              `json:"ready"`     // false until the first collection ends
	Available bool              `json:"available"` // false when Homepage does not answer
	Weather   string            `json:"weather"`
	Nodes     []Node            `json:"nodes"`
	Links     map[string]Status `json:"links"`
}

// Collector refreshes the snapshot in the background.
type Collector struct {
	src  Source
	repo links.Repository
	now  func() time.Time

	refresh sync.Mutex // one collection at a time
	mu      sync.RWMutex
	snap    Snapshot
	down    map[string]time.Time // link id -> first time seen down
}

// New returns a collector with an empty, not ready snapshot.
func New(src Source, repo links.Repository) *Collector {
	return &Collector{src: src, repo: repo, now: time.Now, down: map[string]time.Time{},
		snap: Snapshot{Nodes: []Node{}, Links: map[string]Status{}}}
}

// Run collects now and then on every tick until ctx ends.
func (c *Collector) Run(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		c.Refresh(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Snapshot returns the last collection. The maps and slices are never mutated.
func (c *Collector) Snapshot() Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.snap
}

// Refresh collects everything once. A failing part is left out, never fatal.
func (c *Collector) Refresh(ctx context.Context) {
	c.refresh.Lock()
	defer c.refresh.Unlock()

	list, err := c.repo.Get(ctx)
	if err != nil {
		slog.Warn("live: read links", "error", err)
		return
	}
	snap := Snapshot{Ready: true, Nodes: []Node{}, Links: map[string]Status{}}
	services, err := c.src.Services(ctx)
	if err != nil {
		slog.Warn("live: homepage unavailable", "error", err)
		c.store(snap)
		return
	}
	snap.Available = true

	texts := c.texts(ctx, list.Links, services)
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, l := range list.Links {
		wg.Go(func() {
			st := Status{Text: texts[l.Source]}
			if s, ok := match(l, services); ok && l.Monitor {
				if up, known, err := c.src.Up(ctx, s); known {
					st.State = "down"
					if up {
						st.State = "up"
					}
				} else if err != nil {
					slog.Debug("live: check failed", "link", l.Name, "error", err)
				}
			}
			// A widget that just answered proves the service is up.
			if st.State == "" && l.Monitor && st.Text != "" {
				st.State = "up"
			}
			mu.Lock()
			defer mu.Unlock()
			snap.Links[l.ID] = st
		})
	}
	wg.Wait()
	c.trackDown(snap.Links)
	c.machines(ctx, &snap)
	c.store(snap)
}

func (c *Collector) store(s Snapshot) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.snap = s
}

// trackDown fills DownMinutes and forgets links that recovered or vanished.
func (c *Collector) trackDown(statuses map[string]Status) {
	for id := range c.down {
		if statuses[id].State != "down" {
			delete(c.down, id)
		}
	}
	for id, st := range statuses {
		if st.State != "down" {
			continue
		}
		since, ok := c.down[id]
		if !ok {
			since = c.now()
			c.down[id] = since
		}
		st.DownMinutes = int(c.now().Sub(since).Minutes())
		statuses[id] = st
	}
}

// match finds the Homepage card of a link: same address first, then same name.
func match(l links.Link, services []homepage.Service) (homepage.Service, bool) {
	norm := func(u string) string { return strings.ToLower(strings.TrimRight(u, "/")) }
	for _, s := range services {
		if l.URL != "" && norm(s.Href) == norm(l.URL) {
			return s, true
		}
	}
	for _, s := range services {
		if strings.EqualFold(s.Name, l.Name) {
			return s, true
		}
	}
	return homepage.Service{}, false
}

// texts builds the live line of every source used by the links.
func (c *Collector) texts(ctx context.Context, list []links.Link, services []homepage.Service) map[string]string {
	builders := map[string]func(context.Context, homepage.Service, int) (string, error){
		"proxmox": c.proxmox, "homeassistant": c.homeAssistant, "adguard": c.adguard,
		"glances": c.glancesText, "argocd": c.argocd, "freshrss": c.freshRSS,
	}
	used := map[string]bool{}
	for _, l := range list {
		used[l.Source] = true
	}
	out := map[string]string{}
	for source, build := range builders {
		if !used[source] {
			continue
		}
	search:
		for _, s := range services {
			for _, w := range s.Widgets {
				if w.Type != source {
					continue
				}
				text, err := build(ctx, s, w.Index)
				if err != nil {
					slog.Debug("live: widget failed", "widget", source, "error", err)
				}
				out[source] = text
				break search
			}
		}
	}
	return out
}

func (c *Collector) proxmox(ctx context.Context, s homepage.Service, i int) (string, error) {
	var r struct {
		Data []struct {
			Type     string `json:"type"`
			Status   string `json:"status"`
			Template int    `json:"template"`
		} `json:"data"`
	}
	if err := c.src.Proxy(ctx, s, i, "cluster/resources", &r); err != nil {
		return "", err
	}
	total, running := 0, 0
	for _, d := range r.Data {
		if d.Type == "qemu" && d.Template == 0 {
			total++
			if d.Status == "running" {
				running++
			}
		}
	}
	return fmt.Sprintf("%d de %d VMs ligadas", running, total), nil
}

func (c *Collector) homeAssistant(ctx context.Context, s homepage.Service, i int) (string, error) {
	var r []struct{ Label, Value string }
	if err := c.src.Proxy(ctx, s, i, "", &r); err != nil {
		return "", err
	}
	for _, f := range r {
		on, total, ok := strings.Cut(f.Value, "/")
		if f.Label == "homeassistant.lights_on" && ok {
			return strings.TrimSpace(on) + " de " + strings.TrimSpace(total) + " luzes acesas", nil
		}
	}
	return "", nil
}

func (c *Collector) adguard(ctx context.Context, s homepage.Service, i int) (string, error) {
	var r struct {
		Blocked int `json:"num_blocked_filtering"`
	}
	if err := c.src.Proxy(ctx, s, i, "stats", &r); err != nil {
		return "", err
	}
	return strconv.Itoa(r.Blocked) + " bloqueios", nil
}

func (c *Collector) freshRSS(ctx context.Context, s homepage.Service, i int) (string, error) {
	var r struct {
		Unread *int `json:"unread"`
	}
	if err := c.src.Proxy(ctx, s, i, "info", &r); err != nil || r.Unread == nil {
		return "", err
	}
	if *r.Unread == 1 {
		return "1 não lida", nil
	}
	return strconv.Itoa(*r.Unread) + " não lidas", nil
}

// glancesText uses the information widget: the card proxy of Glances is not mapped.
func (c *Collector) glancesText(ctx context.Context, _ homepage.Service, _ int) (string, error) {
	widgets, err := c.src.Widgets(ctx)
	if err != nil {
		return "", err
	}
	for _, w := range widgets {
		if w.Type == "glances" {
			h, err := c.src.Glances(ctx, w)
			if err != nil || h.Mem == nil {
				return "", err
			}
			return fmt.Sprintf("CPU %.0f%%, memória %.0f%%", h.CPU, h.Mem.Percent), nil
		}
	}
	return "", nil
}

func (c *Collector) argocd(ctx context.Context, s homepage.Service, i int) (string, error) {
	var r struct {
		Items []struct {
			Status struct {
				Sync struct {
					Status string `json:"status"`
				} `json:"sync"`
			} `json:"status"`
		} `json:"items"`
	}
	if err := c.src.Proxy(ctx, s, i, "applications", &r); err != nil {
		return "", err
	}
	synced := 0
	for _, a := range r.Items {
		if a.Status.Sync.Status == "Synced" {
			synced++
		}
	}
	if synced == len(r.Items) {
		return fmt.Sprintf("%d apps em sincronia", synced), nil
	}
	return fmt.Sprintf("%d de %d apps em sincronia", synced, len(r.Items)), nil
}

// machines fills the nodes and the weather.
func (c *Collector) machines(ctx context.Context, snap *Snapshot) {
	node := func(name string, cpu, free, total float64) {
		snap.Nodes = append(snap.Nodes, Node{Name: name, CPU: int(math.Round(cpu)), RAM: fmt.Sprintf("RAM livre: %.0f de %.0f GiB", gib(free), gib(total))})
	}
	usage, err := c.src.Kubernetes(ctx)
	if err != nil {
		slog.Debug("live: kubernetes widget failed", "error", err)
	}
	for _, u := range usage {
		node(u.Name, u.CPUPercent, u.FreeBytes, u.TotalBytes)
	}
	widgets, err := c.src.Widgets(ctx)
	if err != nil {
		slog.Debug("live: widgets failed", "error", err)
		return
	}
	for _, w := range widgets {
		switch w.Type {
		case "glances":
			if h, err := c.src.Glances(ctx, w); err == nil && h.Mem != nil {
				node(w.Options.Label, h.CPU, h.Mem.Available, h.Mem.Total)
			}
		case "openmeteo":
			if t, err := c.src.Temperature(ctx, w); err == nil {
				snap.Weather = fmt.Sprintf("%.0f °C em %s", t, w.Options.Label)
			}
		}
	}
}

func gib(b float64) float64 { return b / (1 << 30) }
