package web

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestAdminRoles(t *testing.T) {
	e := newEnv(t)
	admin := e.signedInAdmin()

	// A new user can be created as an Admin.
	resp, _ := e.post(admin, "/admin/users", url.Values{"username": {"bob"}, "password": {"bobpassword"}, "role": {"admin"}})
	wantRedirect(t, resp, "/admin/users?done=created")
	bob := e.login("bob", "bobpassword")
	if resp, _ := e.get(bob, "/admin/users"); resp.StatusCode != http.StatusOK {
		t.Fatalf("new Admin got %d", resp.StatusCode)
	}

	// Without a role, a new user is an ordinary User.
	e.post(admin, "/admin/users", url.Values{"username": {"cat"}, "password": {"catpassword"}})
	cat, _ := e.store.UserByUsername("cat")
	if cat.Admin {
		t.Fatal("a user created without a role is an Admin")
	}
	catClient := e.login("cat", "catpassword")
	if resp, _ := e.get(catClient, "/admin/users"); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("ordinary User got %d", resp.StatusCode)
	}

	// Promoting takes effect on the next request, with no new sign-in.
	resp, _ = e.post(admin, "/admin/users/"+cat.ID+"/role", url.Values{"role": {"admin"}})
	wantRedirect(t, resp, "/admin/users?done=role")
	if resp, _ := e.get(catClient, "/admin/users"); resp.StatusCode != http.StatusOK {
		t.Fatalf("promoted User got %d", resp.StatusCode)
	}

	// An Admin can demote another Admin, who loses access at once.
	bobUser, _ := e.store.UserByUsername("bob")
	resp, _ = e.post(admin, "/admin/users/"+bobUser.ID+"/role", url.Values{"role": {"user"}})
	wantRedirect(t, resp, "/admin/users?done=role")
	if resp, _ := e.get(bob, "/admin/users"); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("demoted Admin got %d", resp.StatusCode)
	}

	// Your own role is locked, and a bad role is refused.
	adminUser, _ := e.store.UserByUsername("admin")
	if resp, _ := e.post(admin, "/admin/users/"+adminUser.ID+"/role", url.Values{"role": {"user"}}); resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("changing your own role: %d", resp.StatusCode)
	}
	if resp, _ := e.post(admin, "/admin/users/"+cat.ID+"/role", url.Values{"role": {"root"}}); resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("bad role: %d", resp.StatusCode)
	}
	if resp, _ := e.post(admin, "/admin/users/nobody/role", url.Values{"role": {"user"}}); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown user: %d", resp.StatusCode)
	}

	// Only Admins can change roles.
	if resp, _ := e.post(bob, "/admin/users/"+cat.ID+"/role", url.Values{"role": {"user"}}); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("ordinary User changing a role: %d", resp.StatusCode)
	}
	if got, _ := e.store.UserByID(cat.ID); !got.Admin {
		t.Fatal("an ordinary User changed a role")
	}
}

func TestUsersPageShowsRolesAndIconButtons(t *testing.T) {
	e := newEnv(t)
	admin := e.signedInAdmin()
	e.post(admin, "/admin/users", url.Values{"username": {"bob"}, "password": {"bobpassword"}})
	bob, _ := e.store.UserByUsername("bob")

	_, body := e.get(admin, "/admin/users")
	for _, want := range []string{
		`action="/admin/users/` + bob.ID + `/role"`,
		`aria-label="Delete bob"`,
		`aria-label="New password for bob"`,
		`<option value="user" selected>User</option>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page is missing %s", want)
		}
	}
	// The signed-in Admin has no role control and no delete button.
	adminUser, _ := e.store.UserByUsername("admin")
	if strings.Contains(body, "/admin/users/"+adminUser.ID+"/role") || strings.Contains(body, "/admin/users/"+adminUser.ID+"/delete") {
		t.Error("own row has role or delete controls")
	}
	if strings.Contains(body, ">Delete</button>") {
		t.Error("text Delete button still present")
	}
}
