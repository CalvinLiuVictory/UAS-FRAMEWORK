// Package authentication: concept Authentication (tidak dihitung dalam batas concept).
// Hash kata sandi memakai argon2id (lihat password.go). Tidak boleh mengimpor concept lain.
package authentication

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"belio/internal/errs"
	"belio/internal/id"

	"database/sql"
)

type Role string

const (
	Buyer  Role = "BUYER"
	Seller Role = "SELLER"
	Admin  Role = "ADMIN"
)

type user struct {
	id, name, email, hash string
	role                  Role
	verifiedAt            *time.Time
}
type session struct {
	user, token string
	expires     time.Time
}
type vtoken struct {
	token, user string
	expires     time.Time
}

type Profile struct {
	ID, Name, Email string
	Role            Role
}

type Registration struct{ User, Email, VerificationToken string }

type Options struct {
	Now          func() time.Time
	SessionHours int // default 168
	TokenHours   int // default 24
}

type Store struct {
	mu       sync.Mutex
	o        Options
	db       *sql.DB
	users    []*user
	sessions []*session
	tokens   []*vtoken
}

func New(o Options) *Store {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.SessionHours == 0 {
		o.SessionHours = 24 * 7
	}
	if o.TokenHours == 0 {
		o.TokenHours = 24
	}
	return &Store{o: o}
}

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Store) byEmail(email string) *user {
	for _, u := range s.users {
		if u.email == strings.ToLower(email) {
			return u
		}
	}
	return nil
}

func (s *Store) need(userID string) (*user, error) {
	for _, u := range s.users {
		if u.id == userID {
			return u, nil
		}
	}
	return nil, errs.New(errs.NotFound, "User tidak ada")
}

// Register: requires role BUYER/SELLER, nama tidak kosong, kata sandi >= 8, email valid dan belum dipakai.
func (s *Store) Register(name, email, password string, role Role) (Registration, error) {
	if role != Buyer && role != Seller {
		return Registration{}, errs.New(errs.Invalid, "Role harus BUYER atau SELLER")
	}
	if strings.TrimSpace(name) == "" || len(password) < 8 || !emailRe.MatchString(email) {
		return Registration{}, errs.New(errs.Invalid, "Data registrasi tidak valid")
	}
	if s.db != nil {
		return s.registerDB(name, email, password, role)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.byEmail(email) != nil {
		return Registration{}, errs.New(errs.Conflict, "Email sudah dipakai")
	}
	u := &user{id: id.New(), name: name, email: strings.ToLower(email), hash: hashPassword(password), role: role}
	s.users = append(s.users, u)
	t := &vtoken{token: randHex(24), user: u.id, expires: s.o.Now().Add(time.Duration(s.o.TokenHours) * time.Hour)}
	s.tokens = append(s.tokens, t)
	return Registration{User: u.id, Email: u.email, VerificationToken: t.token}, nil
}

// VerifyEmail: requires token ada dan belum kedaluwarsa.
func (s *Store) VerifyEmail(token string) (string, error) {
	// Gunakan PostgreSQL jika koneksi DB tersedia.
	if s.db != nil {
		return s.verifyEmailDB(token)
	}

	// Jika tidak, gunakan in-memory.
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, t := range s.tokens {
		if t.token == token && !t.expires.Before(s.o.Now()) {
			u, err := s.need(t.user)
			if err != nil {
				return "", err
			}
			now := s.o.Now()
			u.verifiedAt = &now
			s.tokens = append(s.tokens[:i], s.tokens[i+1:]...)
			return u.id, nil
		}
	}
	return "", errs.New(errs.Invalid, "Token tidak valid atau kedaluwarsa")
}

// Login: requires email dan kata sandi cocok (UNAUTHENTICATED) dan email terverifikasi (FORBIDDEN).
func (s *Store) Login(email, password string) (string, error) {
	if s.db != nil {
		return s.loginDB(email, password)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u := s.byEmail(email)
	if u == nil || !checkPassword(password, u.hash) {
		return "", errs.New(errs.Unauthenticated, "Email atau password salah")
	}
	if u.verifiedAt == nil {
		return "", errs.New(errs.Forbidden, "Email belum diverifikasi")
	}
	ss := &session{user: u.id, token: randHex(32), expires: s.o.Now().Add(time.Duration(s.o.SessionHours) * time.Hour)}
	s.sessions = append(s.sessions, ss)
	return ss.token, nil
}

// Logout: requires sesi ada.
func (s *Store) Logout(token string) error {
	if s.db != nil {
		return s.logoutDB(token)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for i, ss := range s.sessions {
		if ss.token == token {
			s.sessions = append(s.sessions[:i], s.sessions[i+1:]...)
			return nil
		}
	}
	return errs.New(errs.NotFound, "Sesi tidak ada")
}

// GetUser: requires sesi ada dan belum kedaluwarsa.
func (s *Store) GetUser(token string) (string, error) {
	if s.db != nil {
		return s.getUserDB(token)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for _, ss := range s.sessions {
		if ss.token == token && !ss.expires.Before(s.o.Now()) {
			return ss.user, nil
		}
	}
	return "", errs.New(errs.Unauthenticated, "Sesi tidak valid")
}

func (s *Store) GetRole(userID string) (Role, error) {
	if s.db != nil {
		return s.getRoleDB(userID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := s.need(userID)
	if err != nil {
		return "", err
	}
	return u.role, nil
}

func (s *Store) ProfileOf(userID string) (Profile, error) {
	if s.db != nil {
		return s.profileOfDB(userID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := s.need(userID)
	if err != nil {
		return Profile{}, err
	}
	return Profile{ID: u.id, Name: u.name, Email: u.email, Role: u.role}, nil
}

// UpdateProfile: requires pengguna ada dan nama 1..80 karakter.
func (s *Store) UpdateProfile(userID, name string) error {
	if s.db != nil {
		return s.updateProfileDB(userID, name)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := s.need(userID)
	if err != nil {
		return err
	}
	n := strings.TrimSpace(name)
	if n == "" || utf8.RuneCountInString(n) > 80 {
		return errs.New(errs.Invalid, "Nama wajib diisi (maksimal 80 karakter)")
	}
	u.name = n
	return nil
}

// ChangePassword: requires kata sandi saat ini benar, baru >= 8 dan berbeda.
func (s *Store) ChangePassword(userID, current, next string) error {
	if s.db != nil {
		return s.changePasswordDB(userID, current, next)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := s.need(userID)
	if err != nil {
		return err
	}
	if !checkPassword(current, u.hash) {
		return errs.New(errs.Unauthenticated, "Password saat ini salah")
	}
	if len(next) < 8 {
		return errs.New(errs.Invalid, "Password baru minimal 8 karakter")
	}
	if next == current {
		return errs.New(errs.Invalid, "Password baru harus berbeda")
	}
	u.hash = hashPassword(next)
	return nil
}

// DeleteAccount: requires kata sandi benar. effects: mencabut sesi dan menganonimkan akun.
func (s *Store) DeleteAccount(userID, password string) error {
	if s.db != nil {
		return s.deleteAccountDB(userID, password)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := s.need(userID)
	if err != nil {
		return err
	}
	if !checkPassword(password, u.hash) {
		return errs.New(errs.Unauthenticated, "Password salah")
	}
	out := s.sessions[:0]
	for _, ss := range s.sessions {
		if ss.user != userID {
			out = append(out, ss)
		}
	}
	s.sessions = out
	u.name, u.email, u.hash = "", "deleted-"+u.id, ""
	return nil
}

// CreateAdmin dipakai seed dan tes. Bukan aksi B4.
func (s *Store) CreateAdmin(name, email, password string) string {
	if s.db != nil {
		return s.createAdminDB(name, email, password)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.o.Now()
	u := &user{
		id:         id.New(),
		name:       name,
		email:      strings.ToLower(email),
		hash:       hashPassword(password),
		role:       Admin,
		verifiedAt: &now,
	}
	s.users = append(s.users, u)
	return u.id
}
