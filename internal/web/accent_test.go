package web

import (
	"net/url"
	"strings"
	"testing"

	"github.com/lethek/tesla-homepage/internal/store"
)

func TestAccentHelpers(t *testing.T) {
	if (store.Homepage{}).AccentID() != "blue" || (store.Homepage{Accent: "nope"}).AccentID() != "blue" {
		t.Error("missing or unknown accent is not the default")
	}
	if (store.Homepage{Accent: "teal"}).AccentID() != "teal" {
		t.Error("known accent not used")
	}
	// The default is stored as nothing, so choosing it never makes a Draft
	// differ from a Homepage that never chose a colour.
	for id, want := range map[string]string{"blue": "", "": "", "nope": "", "pink": "pink"} {
		if got := store.StoredAccent(id); got != want {
			t.Errorf("StoredAccent(%q) = %q, want %q", id, got, want)
		}
	}
}

func TestAccentDefaultsToBlueEverywhere(t *testing.T) {
	e := newEnv(t)
	c := e.signedInAdmin()
	e.get(c, "/edit")
	e.post(c, "/edit/done", nil)
	for _, path := range []string{"/", "/account", "/admin/users", "/login"} {
		_, body := e.get(c, path)
		if !strings.Contains(body, `<html lang="en" data-accent="blue">`) {
			t.Errorf("%s: not blue by default", path)
		}
	}
}

func TestAccentIsChosenInEditModeAndPublishedWithDone(t *testing.T) {
	e := newEnv(t)
	c := e.signedInAdmin()
	e.get(c, "/edit")

	_, body := e.get(c, "/edit")
	for _, id := range []string{"blue", "pink", "teal", "amber", "violet"} {
		if !strings.Contains(body, `name="accent" value="`+id+`"`) {
			t.Errorf("no %s option in Edit mode", id)
		}
	}
	if !strings.Contains(body, `name="accent" value="blue" checked`) {
		t.Error("blue is not preselected")
	}

	resp, frag := e.hxPost(c, "/edit/settings", url.Values{"title": {"Car"}, "overflow": {"wrap"}, "accent": {"teal"}})
	if resp.StatusCode != 200 || !strings.Contains(frag, `name="accent" value="teal" checked`) {
		t.Fatalf("settings: %d %s", resp.StatusCode, frag)
	}
	// Edit mode shows the Draft's colour, but the published page is unchanged.
	if _, body := e.get(c, "/edit"); !strings.Contains(body, `data-accent="teal"`) {
		t.Error("Edit mode does not show the chosen colour")
	}
	if _, body := e.get(c, "/"); !strings.Contains(body, `data-accent="blue"`) {
		t.Error("an unpublished colour leaked onto the published page")
	}

	e.post(c, "/edit/done", nil)
	// Published, so it follows the user to every page and survives a new session.
	for _, path := range []string{"/", "/account", "/admin/users"} {
		if _, body := e.get(c, path); !strings.Contains(body, `<html lang="en" data-accent="teal">`) {
			t.Errorf("%s: not teal after Done", path)
		}
	}
	other := e.login("admin", "password1")
	if _, body := e.get(other, "/"); !strings.Contains(body, `data-accent="teal"`) {
		t.Error("the colour was not persisted")
	}
}

func TestAccentCancelDiscardsChoice(t *testing.T) {
	e := newEnv(t)
	c := e.signedInAdmin()
	e.get(c, "/edit")
	e.hxPost(c, "/edit/settings", url.Values{"title": {"Homepage"}, "overflow": {"wrap"}, "accent": {"amber"}})
	e.post(c, "/edit/cancel", url.Values{"confirm_rev": {revOf(e)}})
	if _, body := e.get(c, "/"); !strings.Contains(body, `data-accent="blue"`) {
		t.Error("cancelled colour was kept")
	}
}

func revOf(e *env) string {
	d, _, _ := e.store.Draft(e.adminID())
	return store.Revision(d)
}

func TestAccentSettingValidation(t *testing.T) {
	e := newEnv(t)
	c := e.signedInAdmin()
	e.get(c, "/edit")
	e.hxPost(c, "/edit/settings", url.Values{"title": {"Homepage"}, "overflow": {"wrap"}, "accent": {"pink"}})

	if resp, _ := e.hxPost(c, "/edit/settings", url.Values{"title": {"Homepage"}, "overflow": {"wrap"}, "accent": {"red; background:url(x)"}}); resp.StatusCode != 400 {
		t.Fatalf("unknown accent: %d", resp.StatusCode)
	}
	// A request that doesn't mention the accent leaves it as it was.
	e.hxPost(c, "/edit/settings", url.Values{"title": {"Renamed"}, "overflow": {"scroll"}})
	d, _, _ := e.store.Draft(e.adminID())
	if d.Accent != "pink" || d.Title != "Renamed" {
		t.Fatalf("draft: %+v", d)
	}
	// Choosing the default stores nothing.
	e.hxPost(c, "/edit/settings", url.Values{"title": {"Renamed"}, "overflow": {"scroll"}, "accent": {"blue"}})
	d, _, _ = e.store.Draft(e.adminID())
	if d.Accent != "" {
		t.Fatalf("default stored as %q", d.Accent)
	}
}

func TestAccentIsExportedAndImported(t *testing.T) {
	e := newEnv(t)
	c := e.signedInAdmin()
	hp := store.EmptyHomepage()
	hp.Accent = "violet"
	e.store.SaveHomepage(e.adminID(), hp)

	_, exported := e.get(c, "/account/export")
	if !strings.Contains(exported, `"accent": "violet"`) {
		t.Fatalf("export has no accent: %s", exported)
	}
	e.store.ResetHomepage(e.adminID())
	if resp, body := e.importFile(c, exported); resp.StatusCode != 200 {
		t.Fatalf("import: %d %s", resp.StatusCode, body)
	}
	if got, _, _ := e.store.Homepage(e.adminID()); got.Accent != "violet" {
		t.Fatalf("imported accent %q", got.Accent)
	}

	// The default colour is written to the file too, though it is stored as nothing.
	e.store.SaveHomepage(e.adminID(), store.EmptyHomepage())
	if _, exported := e.get(c, "/account/export"); !strings.Contains(exported, `"accent": "blue"`) {
		t.Fatalf("export has no default accent: %s", exported)
	}

	// Files from before accents existed, and files with a bad accent, import as the default.
	for name, accent := range map[string]string{"missing": ``, "unknown": `,"accent":"hotpink"`, "default": `,"accent":"blue"`} {
		file := `{"format":"tesla-homepage","version":1,"homepage":{"title":"X","overflow":"wrap","sections":[]` + accent + `}}`
		if resp, body := e.importFile(c, file); resp.StatusCode != 200 {
			t.Fatalf("%s: %d %s", name, resp.StatusCode, body)
		}
		if got, _, _ := e.store.Homepage(e.adminID()); got.Accent != "" {
			t.Errorf("%s: imported accent %q, want the default", name, got.Accent)
		}
	}
}

// A Homepage file written before accents existed still opens, as blue.
func TestOldHomepageFileHasDefaultAccent(t *testing.T) {
	e := newEnv(t)
	c := e.signedInAdmin()
	e.store.SaveHomepage(e.adminID(), store.Homepage{Title: "Old", Overflow: store.OverflowWrap, Sections: []store.Section{}})
	if _, body := e.get(c, "/"); !strings.Contains(body, `data-accent="blue"`) {
		t.Error("homepage without an accent is not blue")
	}
}

func TestCustomTitleShowsOnEveryPage(t *testing.T) {
	e := newEnv(t)
	c := e.signedInAdmin()
	hp := store.EmptyHomepage()
	hp.Title = "Zed's Car"
	e.store.SaveHomepage(e.adminID(), hp)
	for _, path := range []string{"/", "/account", "/admin/users"} {
		_, body := e.get(c, path)
		if !strings.Contains(body, "<span>Zed&#39;s Car</span>") || !strings.Contains(body, "<title>Zed&#39;s Car</title>") {
			t.Errorf("%s: custom title missing", path)
		}
	}
}
