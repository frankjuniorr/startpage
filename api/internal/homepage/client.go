// Package homepage reads the internal HTTP API of a Homepage instance.
// That API is not documented: keep every assumption about it in this package.
package homepage

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// maxBody bounds a response (AdGuard and Argo CD payloads are large).
const maxBody = 8 << 20

// Client talks to Homepage.
type Client struct {
	base, host string
	http       *http.Client
}

// New returns a client; host overrides the Host header when not empty.
func New(base, host string) *Client {
	return &Client{base: strings.TrimRight(base, "/"), host: host, http: &http.Client{Timeout: 8 * time.Second}}
}

// Service is a card configured in Homepage.
type Service struct {
	Group       string `json:"-"`
	Name        string `json:"name"`
	Href        string `json:"href"`
	Ping        string `json:"ping"`
	SiteMonitor string `json:"siteMonitor"`
	Namespace   string `json:"namespace"`
	App         string `json:"app"`
	PodSelector string `json:"podSelector"`
	Widgets     []struct {
		Type  string `json:"type"`
		Index int    `json:"index"`
	} `json:"widgets"`
}

// Services lists every configured service.
func (c *Client) Services(ctx context.Context) ([]Service, error) {
	var groups []struct {
		Name     string    `json:"name"`
		Services []Service `json:"services"`
	}
	if err := c.get(ctx, "/api/services", nil, &groups); err != nil {
		return nil, err
	}
	var out []Service
	for _, g := range groups {
		for _, s := range g.Services {
			s.Group = g.Name
			out = append(out, s)
		}
	}
	return out, nil
}

// Up reports whether a service answers. known is false when Homepage has no check for it.
func (c *Client) Up(ctx context.Context, s Service) (up, known bool, err error) {
	q := url.Values{"groupName": {s.Group}, "serviceName": {s.Name}}
	switch {
	case s.SiteMonitor != "":
		var r struct {
			Status int `json:"status"`
		}
		err = c.get(ctx, "/api/siteMonitor", q, &r)
		return r.Status > 0 && r.Status < 500, err == nil, err
	case s.Ping != "":
		var r struct {
			Alive bool `json:"alive"`
		}
		err = c.get(ctx, "/api/ping", q, &r)
		return r.Alive, err == nil, err
	case s.Namespace != "" && s.App != "":
		var r struct {
			Status string `json:"status"`
		}
		path := "/api/kubernetes/status/" + url.PathEscape(s.Namespace) + "/" + url.PathEscape(s.App)
		sel := url.Values{}
		if s.PodSelector != "" {
			sel.Set("podSelector", s.PodSelector)
		}
		err = c.get(ctx, path, sel, &r)
		return r.Status == "running" || r.Status == "partial", err == nil, err
	}
	return false, false, nil
}

// Proxy calls the widget proxy of a service and decodes the answer into out.
func (c *Client) Proxy(ctx context.Context, s Service, index int, endpoint string, out any) error {
	q := url.Values{"group": {s.Group}, "service": {s.Name}, "index": {strconv.Itoa(index)}}
	if endpoint != "" {
		q.Set("endpoint", endpoint)
	}
	return c.get(ctx, "/api/services/proxy", q, out)
}

// Usage is the load of a machine or of the whole cluster.
type Usage struct {
	Name       string
	CPUPercent float64
	FreeBytes  float64
	TotalBytes float64
}

// Kubernetes returns the cluster totals followed by each node.
func (c *Client) Kubernetes(ctx context.Context) ([]Usage, error) {
	type res struct {
		CPU struct {
			Percent float64 `json:"percent"`
		} `json:"cpu"`
		Memory struct {
			Free  float64 `json:"free"`
			Total float64 `json:"total"`
		} `json:"memory"`
	}
	var r struct {
		Cluster *res `json:"cluster"`
		Nodes   []struct {
			Name string `json:"name"`
			res
		} `json:"nodes"`
	}
	if err := c.get(ctx, "/api/widgets/kubernetes", nil, &r); err != nil {
		return nil, err
	}
	var out []Usage
	if r.Cluster != nil {
		out = append(out, Usage{"cluster", r.Cluster.CPU.Percent, r.Cluster.Memory.Free, r.Cluster.Memory.Total})
	}
	for _, n := range r.Nodes {
		out = append(out, Usage{n.Name, n.CPU.Percent, n.Memory.Free, n.Memory.Total})
	}
	return out, nil
}

// Widget is an information widget from the top of the Homepage.
type Widget struct {
	Type    string `json:"type"`
	Options struct {
		Index     int     `json:"index"`
		Label     string  `json:"label"`
		Version   int     `json:"version"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"options"`
}

// Widgets lists the information widgets.
func (c *Client) Widgets(ctx context.Context) ([]Widget, error) {
	var out []Widget
	return out, c.get(ctx, "/api/widgets", nil, &out)
}

// Host is the CPU and memory of a machine watched by a Glances information widget.
type Host struct {
	CPU float64 `json:"cpu"`
	Mem *struct {
		Available float64 `json:"available"`
		Percent   float64 `json:"percent"`
		Total     float64 `json:"total"`
	} `json:"mem"`
}

// Glances reads the information widget at index.
func (c *Client) Glances(ctx context.Context, w Widget) (Host, error) {
	var r struct {
		CPU struct {
			Total float64 `json:"total"`
		} `json:"cpu"`
		Mem *struct {
			Available float64 `json:"available"`
			Percent   float64 `json:"percent"`
			Total     float64 `json:"total"`
		} `json:"mem"`
	}
	q := url.Values{"index": {strconv.Itoa(w.Options.Index)}}
	if w.Options.Version > 0 {
		q.Set("version", strconv.Itoa(w.Options.Version))
	}
	err := c.get(ctx, "/api/widgets/glances", q, &r)
	return Host{CPU: r.CPU.Total, Mem: r.Mem}, err
}

// Temperature reads the current weather of an Open-Meteo widget, in Celsius.
func (c *Client) Temperature(ctx context.Context, w Widget) (float64, error) {
	var r struct {
		Current *struct {
			Temperature float64 `json:"temperature"`
		} `json:"current_weather"`
	}
	f := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	q := url.Values{"latitude": {f(w.Options.Latitude)}, "longitude": {f(w.Options.Longitude)}, "units": {"metric"}, "cache": {"5"}}
	if err := c.get(ctx, "/api/widgets/openmeteo", q, &r); err != nil {
		return 0, err
	}
	if r.Current == nil {
		return 0, fmt.Errorf("openmeteo: no current weather")
	}
	return r.Current.Temperature, nil
}

func (c *Client) get(ctx context.Context, path string, q url.Values, out any) error {
	u := c.base + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	if c.host != "" {
		req.Host = c.host
	}
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("homepage %s: %w", path, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("homepage %s: status %d", path, res.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxBody)).Decode(out); err != nil {
		return fmt.Errorf("homepage %s: %w", path, err)
	}
	return nil
}
