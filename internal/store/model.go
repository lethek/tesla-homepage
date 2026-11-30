package store

import (
	"crypto/rand"
	"encoding/hex"
	"net/url"
)

// Overflow controls how rows of Tiles wider than the screen are laid out.
type Overflow string

const (
	OverflowWrap   Overflow = "wrap"
	OverflowScroll Overflow = "scroll"
)

// MaxPadding is the largest Tile padding percentage.
const MaxPadding = 30

type Tile struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	URL   string `json:"url"`
	// Icon is a file name in the icon store, or empty for the placeholder.
	Icon string `json:"icon,omitempty"`
	// Plate is the "#rrggbb" colour shown behind the icon, or empty for none.
	Plate string `json:"plate,omitempty"`
	// Padding is the space around the icon as a percentage of the tile, 0 to MaxPadding.
	Padding int `json:"padding,omitempty"`
	// Library names the Icon library entry the icon came from, if any.
	Library string `json:"library,omitempty"`
	// Fullscreen opens the URL through YouTube's redirect page, which the
	// Tesla browser shows fullscreen.
	Fullscreen bool `json:"fullscreen,omitempty"`
}

// Href is the address the Tile links to.
func (t Tile) Href() string {
	if t.Fullscreen {
		return "https://www.youtube.com/redirect?q=" + url.QueryEscape(t.URL)
	}
	return t.URL
}

type Section struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Tiles []Tile `json:"tiles"`
}

type Homepage struct {
	Title    string    `json:"title"`
	Overflow Overflow  `json:"overflow"`
	Sections []Section `json:"sections"`
	// Accent is the ID of the chosen accent colour, or empty for the default.
	// Use AccentID to read it.
	Accent string `json:"accent,omitempty"`
}

// Accent is a colour a User can choose as their Homepage's primary colour.
// The colours themselves are defined in the stylesheet, by ID.
type Accent struct {
	ID, Name string
}

// DefaultAccent is the accent a Homepage uses until its User picks another.
const DefaultAccent = "blue"

// Accents lists the colours a User can choose from, in display order.
var Accents = []Accent{
	{"blue", "Blue"},
	{"pink", "Pink"},
	{"teal", "Teal"},
	{"amber", "Amber"},
	{"violet", "Violet"},
}

// IsAccent reports whether id names one of Accents.
func IsAccent(id string) bool {
	for _, a := range Accents {
		if a.ID == id {
			return true
		}
	}
	return false
}

// StoredAccent returns what to keep in Homepage.Accent for id: empty for the
// default or anything unknown, so that a Homepage that hasn't changed colour
// is never different from one that chose the default.
func StoredAccent(id string) string {
	if id == DefaultAccent || !IsAccent(id) {
		return ""
	}
	return id
}

// AccentID returns the Homepage's accent, falling back to DefaultAccent.
func (h Homepage) AccentID() string {
	if IsAccent(h.Accent) {
		return h.Accent
	}
	return DefaultAccent
}

type User struct {
	ID             string `json:"id"`
	Username       string `json:"username"`
	PasswordHash   string `json:"passwordHash"`
	Admin          bool   `json:"admin"`
	SessionVersion int    `json:"sessionVersion"`
}

// NewID returns a random identifier for Users, Sections and Tiles.
func NewID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// EmptyHomepage is the Homepage a User gets when they choose to start empty.
func EmptyHomepage() Homepage {
	return Homepage{Title: "Homepage", Overflow: OverflowWrap, Sections: []Section{}}
}

// StarterHomepage is the starter template. Icons are left empty for the
// caller to resolve.
func StarterHomepage() Homepage {
	section := func(title string, tiles ...Tile) Section {
		for i := range tiles {
			tiles[i].ID = NewID()
		}
		return Section{ID: NewID(), Title: title, Tiles: tiles}
	}
	hp := EmptyHomepage()
	hp.Sections = []Section{
		section("Video",
			// Library names the icon file to use where the base icon is
			// dark and would be hard to see on a dark tile.
			Tile{Title: "Prime Video", URL: "https://www.primevideo.com", Library: "prime-video-light"},
			Tile{Title: "Crunchyroll", URL: "https://www.crunchyroll.com", Fullscreen: true},
			Tile{Title: "Plex", URL: "https://app.plex.tv"},
			Tile{Title: "YouTube Kids", URL: "https://www.youtubekids.com/"},
			Tile{Title: "Viki", URL: "https://www.viki.com", Fullscreen: true},
			Tile{Title: "ABC iView", URL: "https://iview.abc.net.au/", Library: "lc:abc-iview", Fullscreen: true},
			Tile{Title: "SBS On Demand", URL: "https://www.sbs.com.au/ondemand", Library: "lc:sbs-on-demand", Fullscreen: true},
			Tile{Title: "10", URL: "https://10.com.au", Library: "lc:10", Fullscreen: true},
			Tile{Title: "7plus", URL: "https://7plus.com.au", Library: "lc:7plus", Fullscreen: true},
			Tile{Title: "9Now", URL: "https://www.9now.com.au", Library: "lc:9now", Fullscreen: true},
		),
		section("Audio",
			Tile{Title: "Spotify", URL: "https://open.spotify.com"},
			Tile{Title: "SoundCloud", URL: "https://soundcloud.com", Library: "si:soundcloud"},
		),
		section("Everyday",
			Tile{Title: "Google", URL: "https://www.google.com"},
			Tile{Title: "Wikipedia", URL: "https://www.wikipedia.org"},
			Tile{Title: "Reddit", URL: "https://www.reddit.com"},
		),
		section("Artificial Intelligence",
			Tile{Title: "Claude", URL: "https://claude.ai"},
			Tile{Title: "ChatGPT", URL: "https://chatgpt.com"},
			Tile{Title: "Gemini", URL: "https://gemini.google.com"},
		),
	}
	return hp
}

// FindSection returns a pointer to the Section with the given ID, or nil.
func (h *Homepage) FindSection(id string) *Section {
	for i := range h.Sections {
		if h.Sections[i].ID == id {
			return &h.Sections[i]
		}
	}
	return nil
}

// FindTile returns a pointer to the Tile with the given ID, or nil.
func (h *Homepage) FindTile(id string) *Tile {
	for i := range h.Sections {
		for j := range h.Sections[i].Tiles {
			if h.Sections[i].Tiles[j].ID == id {
				return &h.Sections[i].Tiles[j]
			}
		}
	}
	return nil
}

// DeleteSection removes the Section with the given ID. It reports whether one was removed.
func (h *Homepage) DeleteSection(id string) bool {
	for i := range h.Sections {
		if h.Sections[i].ID == id {
			h.Sections = append(h.Sections[:i], h.Sections[i+1:]...)
			return true
		}
	}
	return false
}

// DeleteTile removes the Tile with the given ID. It reports whether one was removed.
func (h *Homepage) DeleteTile(id string) bool {
	for i := range h.Sections {
		tiles := h.Sections[i].Tiles
		for j := range tiles {
			if tiles[j].ID == id {
				h.Sections[i].Tiles = append(tiles[:j], tiles[j+1:]...)
				return true
			}
		}
	}
	return false
}

// SectionOrder is the desired order of Sections and of the Tiles within each.
type SectionOrder struct {
	ID    string   `json:"id"`
	Tiles []string `json:"tiles"`
}

// Reorder rearranges Sections and Tiles to match order. Tiles may move
// between Sections. The order must name every existing Section and Tile
// exactly once, otherwise it returns false and leaves h unchanged.
func (h *Homepage) Reorder(order []SectionOrder) bool {
	sections := map[string]Section{}
	tiles := map[string]Tile{}
	for _, s := range h.Sections {
		sections[s.ID] = s
		for _, t := range s.Tiles {
			tiles[t.ID] = t
		}
	}
	if len(order) != len(sections) {
		return false
	}
	seenS := map[string]bool{}
	seenT := map[string]bool{}
	result := make([]Section, 0, len(order))
	for _, o := range order {
		s, ok := sections[o.ID]
		if !ok || seenS[o.ID] {
			return false
		}
		seenS[o.ID] = true
		s.Tiles = make([]Tile, 0, len(o.Tiles))
		for _, tid := range o.Tiles {
			t, ok := tiles[tid]
			if !ok || seenT[tid] {
				return false
			}
			seenT[tid] = true
			s.Tiles = append(s.Tiles, t)
		}
		result = append(result, s)
	}
	if len(seenT) != len(tiles) {
		return false
	}
	h.Sections = result
	return true
}

func (h Homepage) icons(into map[string]bool) {
	for _, s := range h.Sections {
		for _, t := range s.Tiles {
			if t.Icon != "" {
				into[t.Icon] = true
			}
		}
	}
}
