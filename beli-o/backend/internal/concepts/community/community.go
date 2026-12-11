// Package community: concept Community. Tidak boleh mengimpor concept lain.
package community

import (
	"sort"
	"strings"
	"sync"
	"time"

	"belio/internal/errs"
	"belio/internal/id"
)

type Community struct {
	ID, Name, Location string
	CreatedAt          time.Time
}

type domainRow struct{ community, domain string }
type member struct{ user, community string }

type Store struct {
	mu      sync.Mutex
	now     func() time.Time
	comms   []Community
	domains []domainRow
	members []member
}

func New(now func() time.Time) *Store {
	if now == nil {
		now = time.Now
	}
	return &Store{now: now}
}

func (s *Store) domain(d string) *domainRow {
	d = strings.ToLower(d)
	for i := range s.domains {
		if s.domains[i].domain == d {
			return &s.domains[i]
		}
	}
	return nil
}

func (s *Store) has(id string) bool {
	for _, c := range s.comms {
		if c.ID == id {
			return true
		}
	}
	return false
}

// Create: requires name dan location tidak kosong, name unik.
func (s *Store) Create(name, location string) (string, error) {
	if strings.TrimSpace(name) == "" || strings.TrimSpace(location) == "" {
		return "", errs.New(errs.Invalid, "name dan location wajib")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.comms {
		if c.Name == name {
			return "", errs.New(errs.Conflict, "Nama komunitas sudah ada")
		}
	}
	c := Community{ID: id.New(), Name: name, Location: location, CreatedAt: s.now()}
	s.comms = append(s.comms, c)
	return c.ID, nil
}

// AddDomain: requires komunitas ada, domain tidak kosong dan belum terdaftar.
func (s *Store) AddDomain(communityID, emailDomain string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.has(communityID) {
		return errs.New(errs.NotFound, "Komunitas tidak ada")
	}
	if strings.TrimSpace(emailDomain) == "" {
		return errs.New(errs.Invalid, "emailDomain wajib")
	}
	if s.domain(emailDomain) != nil {
		return errs.New(errs.Conflict, "Domain sudah terdaftar")
	}
	s.domains = append(s.domains, domainRow{communityID, strings.ToLower(emailDomain)})
	return nil
}

// JoinByDomain: requires domain dikenal dan pengguna belum menjadi anggota.
func (s *Store) JoinByDomain(user, emailDomain string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := s.domain(emailDomain)
	if d == nil {
		return errs.New(errs.NotFound, "Domain tidak cocok dengan komunitas")
	}
	for _, m := range s.members {
		if m.user == user && m.community == d.community {
			return errs.New(errs.Conflict, "Sudah menjadi anggota")
		}
	}
	s.members = append(s.members, member{user, d.community})
	return nil
}

// Leave: requires pengguna anggota komunitas itu.
func (s *Store) Leave(user, communityID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, m := range s.members {
		if m.user == user && m.community == communityID {
			s.members = append(s.members[:i], s.members[i+1:]...)
			return nil
		}
	}
	return errs.New(errs.NotFound, "Bukan anggota komunitas ini")
}

// Members: requires komunitas ada.
func (s *Store) Members(communityID string) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.has(communityID) {
		return nil, errs.New(errs.NotFound, "Komunitas tidak ada")
	}
	out := []string{}
	for _, m := range s.members {
		if m.community == communityID {
			out = append(out, m.user)
		}
	}
	return out, nil
}

func (s *Store) MatchesDomain(emailDomain string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.domain(emailDomain) != nil
}

func (s *Store) CommunityOf(user string) []Community {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []Community{}
	for _, c := range s.comms {
		for _, m := range s.members {
			if m.user == user && m.community == c.ID {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// FellowMembers: pengguna yang berbagi minimal satu komunitas (termasuk dirinya).
func (s *Store) FellowMembers(user string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	mine := map[string]bool{}
	for _, m := range s.members {
		if m.user == user {
			mine[m.community] = true
		}
	}
	set := map[string]bool{}
	for _, m := range s.members {
		if mine[m.community] {
			set[m.user] = true
		}
	}
	out := []string{}
	for u := range set {
		out = append(out, u)
	}
	sort.Strings(out)
	return out
}

func (s *Store) RemoveUser(user string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.members[:0]
	for _, m := range s.members {
		if m.user != user {
			out = append(out, m)
		}
	}
	s.members = out
}
