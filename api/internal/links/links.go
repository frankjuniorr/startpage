// Package links is the domain of the shortcuts shown on the page.
package links

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

// Link is one shortcut. The order of a list is the order on screen.
type Link struct {
	ID      string `json:"id"`
	Group   string `json:"group"`
	Name    string `json:"name"`
	URL     string `json:"url"` // may be empty: the page then offers to add it
	Desc    string `json:"desc"`
	Source  string `json:"source"` // live data shown under the name, see Sources
	Monitor bool   `json:"monitor"`
	Icon    string `json:"icon"` // bundled icon name or https address; empty draws the initial
}

// List is the whole set of links plus a revision used to detect concurrent edits.
type List struct {
	Revision int64  `json:"revision"`
	Links    []Link `json:"links"`
}

// Groups are the columns of the page, in order.
var Groups = []string{"Casa", "Cluster", "VPS", "Nuvem"}

// Sources are the live data kinds a link may show.
var Sources = []string{"", "proxmox", "homeassistant", "adguard", "glances", "argocd", "freshrss"}

// MaxLinks bounds the size of a list.
const MaxLinks = 200

var (
	// ErrConflict means the list changed since it was read.
	ErrConflict = errors.New("os links mudaram em outro lugar; recarregue a página")
	// ErrInvalid wraps every validation failure.
	ErrInvalid = errors.New("link inválido")
)

// Repository persists the list.
type Repository interface {
	Get(ctx context.Context) (List, error)
	// Replace stores the list if revision is still current, returning the new one.
	Replace(ctx context.Context, revision int64, links []Link) (List, error)
}

// Normalize validates the links, trims their texts and gives an id to new ones.
func Normalize(in []Link) ([]Link, error) {
	if len(in) > MaxLinks {
		return nil, fmt.Errorf("%w: no máximo %d links", ErrInvalid, MaxLinks)
	}
	out := make([]Link, len(in))
	seen := make(map[string]bool, len(in))
	for i, l := range in {
		l.Name, l.URL, l.Desc = strings.TrimSpace(l.Name), strings.TrimSpace(l.URL), strings.TrimSpace(l.Desc)
		if l.ID == "" {
			l.ID = strings.ToLower(rand.Text()[:12])
		}
		switch {
		case l.Name == "" || utf8.RuneCountInString(l.Name) > 60:
			return nil, fmt.Errorf("%w: o nome é obrigatório e tem até 60 caracteres", ErrInvalid)
		case utf8.RuneCountInString(l.Desc) > 120 || len(l.URL) > 2048 || len(l.ID) > 64 || len(l.Icon) > 64:
			return nil, fmt.Errorf("%w: %s tem um campo longo demais", ErrInvalid, l.Name)
		case !contains(Groups, l.Group):
			return nil, fmt.Errorf("%w: grupo desconhecido em %s", ErrInvalid, l.Name)
		case !contains(Sources, l.Source):
			return nil, fmt.Errorf("%w: fonte desconhecida em %s", ErrInvalid, l.Name)
		case l.URL != "" && !isWebURL(l.URL):
			return nil, fmt.Errorf("%w: o endereço de %s precisa começar com http:// ou https://", ErrInvalid, l.Name)
		case seen[l.ID]:
			return nil, fmt.Errorf("%w: identificador repetido", ErrInvalid)
		}
		seen[l.ID] = true
		out[i] = l
	}
	return out, nil
}

func isWebURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
