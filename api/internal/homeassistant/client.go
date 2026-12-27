// Package homeassistant reads the state of a Home Assistant and asks its
// conversation agent about the house.
package homeassistant

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const maxBody = 8 << 20

// Client talks to the REST API of Home Assistant with a long-lived token.
type Client struct {
	base, token, agent string
	http               *http.Client
}

// New returns a client; agent is the conversation entity (empty: the default one).
func New(base, token, agent string) *Client {
	// The agent is a language model: it takes much longer than a state read.
	return &Client{base: strings.TrimRight(base, "/"), token: token, agent: agent, http: &http.Client{Timeout: 25 * time.Second}}
}

// State is one entity.
type State struct {
	ID         string `json:"entity_id"`
	State      string `json:"state"`
	Attributes struct {
		Name  string `json:"friendly_name"`
		Title string `json:"media_title"`
	} `json:"attributes"`
}

// States lists every entity.
func (c *Client) States(ctx context.Context) ([]State, error) {
	var out []State
	return out, c.do(ctx, http.MethodGet, "/api/states", nil, &out)
}

// Ask sends a sentence to the conversation agent and returns what it says.
func (c *Client) Ask(ctx context.Context, text string) (string, error) {
	in := map[string]string{"text": text, "language": "pt-BR"}
	if c.agent != "" {
		in["agent_id"] = c.agent
	}
	var r struct {
		Response struct {
			Type   string `json:"response_type"`
			Speech struct {
				Plain struct {
					Speech string `json:"speech"`
				} `json:"plain"`
			} `json:"speech"`
		} `json:"response"`
	}
	if err := c.do(ctx, http.MethodPost, "/api/conversation/process", in, &r); err != nil {
		return "", err
	}
	speech := strings.TrimSpace(r.Response.Speech.Plain.Speech)
	// The API answers 200 even when the agent fails.
	if r.Response.Type == "error" || speech == "" {
		return "", errors.New("home assistant: the agent did not answer: " + speech)
	}
	return speech, nil
}

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("home assistant %s: %w", path, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("home assistant %s: status %d", path, res.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxBody)).Decode(out); err != nil {
		return fmt.Errorf("home assistant %s: %w", path, err)
	}
	return nil
}
