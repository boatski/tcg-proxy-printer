// Package model holds the data types shared across the tool.
package model

// Card is a single missing card to be proxied.
type Card struct {
	Name   string `json:"name"`
	Number string `json:"number"`
}

// ProxySet is a named set of cards ready for rendering.
type ProxySet struct {
	SetName    string `json:"setName"`
	TotalCount int    `json:"totalCount,omitempty"`
	Cards      []Card `json:"cards"`
}

// Slug returns a filesystem-friendly identifier for the set name.
func (s ProxySet) Slug() string {
	return slugify(s.SetName)
}

func slugify(name string) string {
	if name == "" {
		return "proxies"
	}
	out := make([]rune, 0, len(name))
	lastDash := true
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			out = append(out, r)
			lastDash = false
		case r >= 'A' && r <= 'Z':
			out = append(out, r-'A'+'a')
			lastDash = false
		default:
			if !lastDash {
				out = append(out, '-')
				lastDash = true
			}
		}
	}
	for len(out) > 0 && out[len(out)-1] == '-' {
		out = out[:len(out)-1]
	}
	if len(out) == 0 {
		return "proxies"
	}
	return string(out)
}
