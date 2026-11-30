package web

import (
	"regexp"
	"strings"
	"testing"
)

// Delete lives in the dialog's button row beside Cancel and Save, not as its
// own full-width button under them, and it still submits the delete form.
func TestEditDialogDeleteIsInTheButtonRow(t *testing.T) {
	e := newEnv(t)
	admin := e.signedInAdmin()
	e.localForm(admin, "/admin/library/local", "Home NAS", "", "", pngHeader+"A")

	_, body := e.get(admin, "/admin/library")
	row := regexp.MustCompile(`(?s)<div class="actions">.*?</div>`).FindAllString(body, -1)
	var edit string
	for _, r := range row {
		if strings.Contains(r, `form="del-home-nas"`) {
			edit = r
		}
	}
	if edit == "" {
		t.Fatalf("no Delete button in an actions row: %s", body)
	}
	for _, want := range []string{">Cancel</button>", ">Save</button>"} {
		if !strings.Contains(edit, want) {
			t.Errorf("button row is missing %s", want)
		}
	}
	if !strings.Contains(body, `<form id="del-home-nas" method="post" action="/admin/library/local/home-nas/delete"`) {
		t.Error("delete form missing")
	}
	if strings.Contains(body, "Delete icon") || strings.Contains(body, `class="lib-delete"`) {
		t.Error("old full-width Delete icon button is still there")
	}
	// The Add dialog has nothing to delete.
	if strings.Count(body, `form="del-`) != 1 {
		t.Errorf("want one Delete button, got %d", strings.Count(body, `form="del-`))
	}
}
