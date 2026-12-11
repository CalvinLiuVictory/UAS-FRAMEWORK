package community

import (
	"reflect"
	"testing"

	"belio/internal/errs"
)

func want(t *testing.T, err error, code errs.Code) {
	t.Helper()
	if errs.CodeOf(err) != code {
		t.Fatalf("galat = %v, ingin kode %q", err, code)
	}
}

func setup(t *testing.T) (*Store, string) {
	s := New(nil)
	id, err := s.Create("Kampus", "Jakarta")
	want(t, err, "")
	want(t, s.AddDomain(id, "Kampus.AC.id"), "")
	return s, id
}

func TestCreate(t *testing.T) {
	s := New(nil)
	t.Run("requires_name_and_location_not_blank", func(t *testing.T) {
		_, err := s.Create(" ", "Jakarta")
		want(t, err, errs.Invalid)
		_, err = s.Create("Kampus", " ")
		want(t, err, errs.Invalid)
	})
	t.Run("requires_name_unique", func(t *testing.T) {
		_, err := s.Create("Kampus", "Jakarta")
		want(t, err, "")
		_, err = s.Create("Kampus", "Bandung")
		want(t, err, errs.Conflict)
	})
}

func TestAddDomain(t *testing.T) {
	s, id := setup(t)
	t.Run("requires_community_exists", func(t *testing.T) { want(t, s.AddDomain("zz", "a.id"), errs.NotFound) })
	t.Run("requires_domain_not_blank", func(t *testing.T) { want(t, s.AddDomain(id, "  "), errs.Invalid) })
	t.Run("requires_domain_unique_case_insensitive", func(t *testing.T) {
		want(t, s.AddDomain(id, "kampus.ac.id"), errs.Conflict)
		if !s.MatchesDomain("KAMPUS.ac.id") || s.MatchesDomain("gmail.com") {
			t.Fatal("MatchesDomain salah")
		}
	})
}

func TestJoinAndLeave(t *testing.T) {
	s, id := setup(t)
	t.Run("join_requires_known_domain", func(t *testing.T) { want(t, s.JoinByDomain("u1", "gmail.com"), errs.NotFound) })
	t.Run("join_requires_not_already_member", func(t *testing.T) {
		want(t, s.JoinByDomain("u1", "kampus.ac.id"), "")
		want(t, s.JoinByDomain("u1", "kampus.ac.id"), errs.Conflict)
	})
	t.Run("leave_requires_membership", func(t *testing.T) { want(t, s.Leave("u9", id), errs.NotFound) })
	t.Run("leave_effects_removes_member", func(t *testing.T) {
		want(t, s.Leave("u1", id), "")
		m, _ := s.Members(id)
		if len(m) != 0 {
			t.Fatalf("anggota = %v", m)
		}
	})
}

func TestMembersAndFellows(t *testing.T) {
	s, id := setup(t)
	b, _ := s.Create("B", "Bandung")
	_ = s.AddDomain(b, "b.id")
	for u, d := range map[string]string{"u1": "kampus.ac.id", "u2": "kampus.ac.id", "u3": "b.id"} {
		want(t, s.JoinByDomain(u, d), "")
	}
	t.Run("members_requires_community_exists", func(t *testing.T) {
		_, err := s.Members("zz")
		want(t, err, errs.NotFound)
	})
	t.Run("fellowMembers_only_same_community", func(t *testing.T) {
		if got := s.FellowMembers("u1"); !reflect.DeepEqual(got, []string{"u1", "u2"}) {
			t.Fatalf("got %v", got)
		}
		if got := s.FellowMembers("u3"); !reflect.DeepEqual(got, []string{"u3"}) {
			t.Fatalf("got %v", got)
		}
	})
	t.Run("communityOf_and_removeUser", func(t *testing.T) {
		if c := s.CommunityOf("u1"); len(c) != 1 || c[0].ID != id {
			t.Fatalf("communityOf = %v", c)
		}
		s.RemoveUser("u1")
		if len(s.CommunityOf("u1")) != 0 {
			t.Fatal("RemoveUser tidak menghapus keanggotaan")
		}
	})
}
