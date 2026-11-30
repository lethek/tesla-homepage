package store

import (
	"errors"
	"sync"
	"testing"
)

func TestSetAdminKeepsAtLeastOneAdmin(t *testing.T) {
	s := open(t)
	a, _ := s.CreateUser("alice", "h", true, true)
	b, _ := s.CreateUser("bob", "h", false, false)

	if _, err := s.SetAdmin(a.ID, false); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("demoting the only Admin: got %v", err)
	}
	if u, err := s.SetAdmin(b.ID, true); err != nil || !u.Admin {
		t.Fatalf("promoting: %+v %v", u, err)
	}
	if u, err := s.SetAdmin(a.ID, false); err != nil || u.Admin {
		t.Fatalf("demoting with another Admin present: %+v %v", u, err)
	}
	if _, err := s.SetAdmin(b.ID, false); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("demoting the new only Admin: got %v", err)
	}
	if _, err := s.SetAdmin("nobody", true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown user: got %v", err)
	}
	if got, _ := s.UserByID(b.ID); !got.Admin {
		t.Fatal("the role was not kept")
	}
}

func TestDeleteUserKeepsAtLeastOneAdmin(t *testing.T) {
	s := open(t)
	a, _ := s.CreateUser("alice", "h", true, true)
	b, _ := s.CreateUser("bob", "h", false, false)

	if err := s.DeleteUser(a.ID); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("deleting the only Admin: got %v", err)
	}
	if err := s.DeleteUser(b.ID); err != nil {
		t.Fatalf("deleting an ordinary User: %v", err)
	}
}

// Two Admins removing each other at the same moment must not leave nobody.
func TestAdminsCannotRemoveEachOtherAtOnce(t *testing.T) {
	for range 50 {
		s := open(t)
		a, _ := s.CreateUser("alice", "h", true, true)
		b, _ := s.CreateUser("bob", "h", true, false)
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); s.SetAdmin(a.ID, false) }()
		go func() { defer wg.Done(); s.SetAdmin(b.ID, false) }()
		wg.Wait()
		users, _ := s.Users()
		admins := 0
		for _, u := range users {
			if u.Admin {
				admins++
			}
		}
		if admins != 1 {
			t.Fatalf("%d Admins left, want 1", admins)
		}
	}
}
