// Package dashboard gathers the resources of the machines and the state of the
// house for the dashboard page. Data is collected when the page asks for it.
package dashboard

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/frankjuniorr/startpage/api/internal/homeassistant"
	"github.com/frankjuniorr/startpage/api/internal/homepage"
)

const (
	cacheFor = 10 * time.Second
	// Each question to the agent costs money: an answer is reused for summaryFor,
	// and asking again by hand waits at least retryAfter.
	summaryFor = 15 * time.Minute
	retryAfter = time.Minute

	question = "Descreva em no máximo quatro frases curtas o estado atual da casa: luzes, ventilador, " +
		"ar-condicionado, som e quem está em casa, usando só o que você consegue consultar. Apenas informe: " +
		"não ligue, não desligue e não altere nada. Responda em texto simples, sem listas."
)

// Machines is what Homepage knows about the hardware.
type Machines interface {
	Services(context.Context) ([]homepage.Service, error)
	Proxy(ctx context.Context, s homepage.Service, index int, endpoint string, out any) error
	Kubernetes(context.Context) ([]homepage.Usage, error)
	Widgets(context.Context) ([]homepage.Widget, error)
	Glances(context.Context, homepage.Widget) (homepage.Host, error)
}

// House is the Home Assistant.
type House interface {
	States(context.Context) ([]homeassistant.State, error)
	Ask(context.Context, string) (string, error)
}

// Usage is an amount in bytes out of a total.
type Usage struct {
	Used  float64 `json:"used"`
	Total float64 `json:"total"`
}

// Machine is a host, a VM, a node or a whole cluster.
type Machine struct {
	Name    string  `json:"name"`
	Running bool    `json:"running"`
	CPU     float64 `json:"cpu"` // percent
	Cores   int     `json:"cores,omitempty"`
	Memory  Usage   `json:"memory"`
	Disk    *Usage  `json:"disk,omitempty"`
	Uptime  int64   `json:"uptime,omitempty"` // seconds
}

// Storage is a disk pool of the hypervisor.
type Storage struct {
	Name string `json:"name"`
	Usage
}

// Item is one thing of the house.
type Item struct {
	Name   string `json:"name"`
	On     bool   `json:"on"`
	Detail string `json:"detail,omitempty"`
}

// Home is the state of the house.
type Home struct {
	People  []Item `json:"people"`
	Lights  []Item `json:"lights"`
	Playing []Item `json:"playing"`
}

// Data is the answer of GET /api/dashboard. A part that could not be read is empty.
type Data struct {
	Hosts    []Machine `json:"hosts"`
	VMs      []Machine `json:"vms"`
	Storages []Storage `json:"storages"`
	Cluster  []Machine `json:"cluster"` // the totals first, then each node
	Others   []Machine `json:"others"`  // machines watched by Glances
	Home     *Home     `json:"home"`    // null when not configured or unreachable
}

// Summary is the last answer of the agent.
type Summary struct {
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}

// ErrNoHouse means that Home Assistant is not configured.
var ErrNoHouse = errors.New("home assistant is not configured")

// Dashboard builds the page data.
type Dashboard struct {
	machines Machines
	house    House // nil when not configured
	now      func() time.Time

	mu   sync.Mutex
	data Data
	at   time.Time

	ask     sync.Mutex // one question at a time
	summary Summary
	tried   time.Time
}

// New returns a dashboard; house may be nil.
func New(m Machines, h House) *Dashboard {
	return &Dashboard{machines: m, house: h, now: time.Now}
}

// Data returns the current numbers, reusing a very recent collection.
func (d *Dashboard) Data(ctx context.Context) Data {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.at.IsZero() && d.now().Sub(d.at) < cacheFor {
		return d.data
	}
	data := Data{Hosts: []Machine{}, VMs: []Machine{}, Storages: []Storage{}, Cluster: []Machine{}, Others: []Machine{}}
	// The collection must not die with the request: other tabs reuse it.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	wg.Go(func() { d.proxmox(ctx, &data) })
	wg.Go(func() { d.kubernetes(ctx, &data) })
	wg.Go(func() { d.glances(ctx, &data) })
	wg.Go(func() { data.Home = d.home(ctx) })
	wg.Wait()
	d.data, d.at = data, d.now()
	return data
}

// Summary returns what the agent says about the house, asking it only when the
// last answer is old (or, with force, at least retryAfter old).
func (d *Dashboard) Summary(ctx context.Context, force bool) (Summary, error) {
	if d.house == nil {
		return Summary{}, ErrNoHouse
	}
	d.ask.Lock()
	defer d.ask.Unlock()
	age := d.now().Sub(d.summary.At)
	if d.summary.Text != "" && (age < retryAfter || (!force && age < summaryFor)) {
		return d.summary, nil
	}
	if d.now().Sub(d.tried) < retryAfter {
		return d.summary, errors.New("the agent failed a moment ago")
	}
	d.tried = d.now()
	text, err := d.house.Ask(context.WithoutCancel(ctx), question)
	if err != nil {
		return d.summary, err
	}
	d.tried = time.Time{}
	d.summary = Summary{Text: text, At: d.now()}
	return d.summary, nil
}

func (d *Dashboard) proxmox(ctx context.Context, data *Data) {
	services, err := d.machines.Services(ctx)
	if err != nil {
		slog.Debug("dashboard: services failed", "error", err)
		return
	}
	for _, s := range services {
		for _, w := range s.Widgets {
			if w.Type != "proxmox" {
				continue
			}
			var r struct {
				Data []struct {
					Type, Name, Node, Storage, Status string
					Template, MaxCPU                  int
					CPU, Mem, MaxMem, Disk, MaxDisk   float64
					Uptime                            int64
				} `json:"data"`
			}
			if err := d.machines.Proxy(ctx, s, w.Index, "cluster/resources", &r); err != nil {
				slog.Debug("dashboard: proxmox failed", "error", err)
				return
			}
			for _, x := range r.Data {
				m := Machine{Name: x.Name, CPU: x.CPU * 100, Cores: x.MaxCPU, Memory: Usage{x.Mem, x.MaxMem}, Uptime: x.Uptime}
				switch {
				case x.Type == "node":
					m.Name, m.Running = x.Node, x.Status == "online"
					m.Disk = &Usage{x.Disk, x.MaxDisk}
					data.Hosts = append(data.Hosts, m)
				case x.Type == "qemu" && x.Template == 0:
					m.Running = x.Status == "running"
					data.VMs = append(data.VMs, m)
				case x.Type == "storage" && x.MaxDisk > 0:
					data.Storages = append(data.Storages, Storage{x.Storage, Usage{x.Disk, x.MaxDisk}})
				}
			}
			slices.SortFunc(data.VMs, func(a, b Machine) int { return strings.Compare(a.Name, b.Name) })
			slices.SortFunc(data.Storages, func(a, b Storage) int { return strings.Compare(a.Name, b.Name) })
			return
		}
	}
}

func (d *Dashboard) kubernetes(ctx context.Context, data *Data) {
	usage, err := d.machines.Kubernetes(ctx)
	if err != nil {
		slog.Debug("dashboard: kubernetes failed", "error", err)
		return
	}
	for _, u := range usage {
		data.Cluster = append(data.Cluster, Machine{Name: u.Name, Running: true, CPU: u.CPUPercent,
			Memory: Usage{u.TotalBytes - u.FreeBytes, u.TotalBytes}})
	}
}

func (d *Dashboard) glances(ctx context.Context, data *Data) {
	widgets, err := d.machines.Widgets(ctx)
	if err != nil {
		slog.Debug("dashboard: widgets failed", "error", err)
		return
	}
	for _, w := range widgets {
		if w.Type != "glances" {
			continue
		}
		if h, err := d.machines.Glances(ctx, w); err == nil && h.Mem != nil {
			data.Others = append(data.Others, Machine{Name: w.Options.Label, Running: true, CPU: h.CPU,
				Memory: Usage{h.Mem.Total - h.Mem.Available, h.Mem.Total}})
		}
	}
}

func (d *Dashboard) home(ctx context.Context) *Home {
	if d.house == nil {
		return nil
	}
	states, err := d.house.States(ctx)
	if err != nil {
		slog.Debug("dashboard: home assistant failed", "error", err)
		return nil
	}
	home := &Home{People: []Item{}, Lights: []Item{}, Playing: []Item{}}
	for _, s := range states {
		if s.State == "unavailable" || s.State == "unknown" {
			continue
		}
		item := Item{Name: s.Attributes.Name}
		switch domain, _, _ := strings.Cut(s.ID, "."); domain {
		case "person":
			item.On = s.State == "home"
			home.People = append(home.People, item)
		case "light":
			item.On = s.State == "on"
			home.Lights = append(home.Lights, item)
		case "media_player":
			if s.State == "playing" {
				item.On, item.Detail = true, s.Attributes.Title
				home.Playing = append(home.Playing, item)
			}
		}
	}
	return home
}
