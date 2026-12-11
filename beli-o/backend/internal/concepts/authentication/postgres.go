package authentication

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"belio/internal/errs"
	"belio/internal/id"

	"unicode/utf8"
)

// NewWithDB membuat Authentication Store yang menggunakan PostgreSQL.
func NewWithDB(o Options, db *sql.DB) (*Store, error) {
	if db == nil {
		return nil, errors.New("koneksi PostgreSQL tidak boleh nil")
	}

	s := New(o)
	s.db = db
	return s, nil
}

// registerDB menyimpan akun dan token verifikasi dalam satu transaksi.
func (s *Store) registerDB(name, email, password string, role Role) (Registration, error) {
	email = strings.ToLower(email)

	tx, err := s.db.Begin()
	if err != nil {
		return Registration{}, fmt.Errorf("mulai transaksi registrasi: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	userID := id.New()
	token := randHex(24)
	now := s.o.Now()
	expires := now.Add(time.Duration(s.o.TokenHours) * time.Hour)

	_, err = tx.Exec(`
		INSERT INTO "User"
			("id", "name", "email", "passwordHash", "role", "createdAt")
		VALUES ($1, $2, $3, $4, $5, $6)
	`, userID, name, email, hashPassword(password), string(role), now)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return Registration{}, errs.New(errs.Conflict, "Email sudah dipakai")
		}
		return Registration{}, fmt.Errorf("simpan akun: %w", err)
	}

	_, err = tx.Exec(`
		INSERT INTO "VerificationToken" ("token", "userId", "expiresAt")
		VALUES ($1, $2, $3)
	`, token, userID, expires)
	if err != nil {
		return Registration{}, fmt.Errorf("simpan token verifikasi: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return Registration{}, fmt.Errorf("commit registrasi: %w", err)
	}

	return Registration{
		User:              userID,
		Email:             email,
		VerificationToken: token,
	}, nil
}

// verifyEmailDB memverifikasi token dan menghapusnya dalam satu transaksi.
func (s *Store) verifyEmailDB(token string) (string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", fmt.Errorf("mulai transaksi verifikasi: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var userID string
	var expires time.Time

	err = tx.QueryRow(`
		SELECT "userId", "expiresAt"
		FROM "VerificationToken"
		WHERE "token" = $1
		FOR UPDATE
	`, token).Scan(&userID, &expires)

	if errors.Is(err, sql.ErrNoRows) {
		return "", errs.New(errs.Invalid, "Token tidak valid atau kedaluwarsa")
	}
	if err != nil {
		return "", fmt.Errorf("ambil token verifikasi: %w", err)
	}

	if expires.Before(s.o.Now()) {
		return "", errs.New(errs.Invalid, "Token tidak valid atau kedaluwarsa")
	}

	now := s.o.Now()

	result, err := tx.Exec(`
		UPDATE "User"
		SET "emailVerifiedAt" = $1
		WHERE "id" = $2
	`, now, userID)
	if err != nil {
		return "", fmt.Errorf("verifikasi email: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("periksa akun terverifikasi: %w", err)
	}
	if affected == 0 {
		return "", errs.New(errs.NotFound, "User tidak ada")
	}

	_, err = tx.Exec(`
		DELETE FROM "VerificationToken"
		WHERE "token" = $1
	`, token)
	if err != nil {
		return "", fmt.Errorf("hapus token verifikasi: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit verifikasi: %w", err)
	}

	return userID, nil
}

// loginDB memeriksa kredensial dan membuat sesi PostgreSQL.
func (s *Store) loginDB(email, password string) (string, error) {
	var userID, passwordHash string
	var verifiedAt sql.NullTime

	err := s.db.QueryRow(`
		SELECT "id", "passwordHash", "emailVerifiedAt"
		FROM "User"
		WHERE "email" = $1
	`, strings.ToLower(email)).Scan(
		&userID, &passwordHash, &verifiedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return "", errs.New(errs.Unauthenticated, "Email atau password salah")
	}
	if err != nil {
		return "", fmt.Errorf("ambil akun untuk login: %w", err)
	}

	if !checkPassword(password, passwordHash) {
		return "", errs.New(errs.Unauthenticated, "Email atau password salah")
	}

	if !verifiedAt.Valid {
		return "", errs.New(errs.Forbidden, "Email belum diverifikasi")
	}

	token := randHex(32)
	expires := s.o.Now().Add(time.Duration(s.o.SessionHours) * time.Hour)

	_, err = s.db.Exec(`
		INSERT INTO "Session" ("id", "userId", "token", "expiresAt")
		VALUES ($1, $2, $3, $4)
	`, id.New(), userID, token, expires)
	if err != nil {
		return "", fmt.Errorf("simpan sesi login: %w", err)
	}

	return token, nil
}

// logoutDB menghapus sesi berdasarkan token.
func (s *Store) logoutDB(token string) error {
	result, err := s.db.Exec(`
		DELETE FROM "Session"
		WHERE "token" = $1
	`, token)
	if err != nil {
		return fmt.Errorf("hapus sesi: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("periksa sesi yang dihapus: %w", err)
	}
	if affected == 0 {
		return errs.New(errs.NotFound, "Sesi tidak ada")
	}

	return nil
}

// getUserDB mengambil ID pengguna dari sesi yang masih berlaku.
func (s *Store) getUserDB(token string) (string, error) {
	var userID string

	err := s.db.QueryRow(`
		SELECT "userId"
		FROM "Session"
		WHERE "token" = $1 AND "expiresAt" >= $2
	`, token, s.o.Now()).Scan(&userID)

	if errors.Is(err, sql.ErrNoRows) {
		return "", errs.New(errs.Unauthenticated, "Sesi tidak valid")
	}
	if err != nil {
		return "", fmt.Errorf("periksa sesi: %w", err)
	}

	return userID, nil
}

// getRoleDB mengambil role pengguna dari PostgreSQL.
func (s *Store) getRoleDB(userID string) (Role, error) {
	var role Role

	err := s.db.QueryRow(`
        SELECT "role"
        FROM "User"
        WHERE "id" = $1
    `, userID).Scan(&role)

	if errors.Is(err, sql.ErrNoRows) {
		return "", errs.New(errs.NotFound, "Pengguna tidak ditemukan")
	}

	if err != nil {
		return "", fmt.Errorf("ambil role pengguna: %w", err)
	}

	return role, nil
}

// profileOfDB mengambil profil pengguna dari PostgreSQL.
func (s *Store) profileOfDB(userID string) (Profile, error) {
	var profile Profile

	err := s.db.QueryRow(`
        SELECT "id", "name", "email", "role"
        FROM "User"
        WHERE "id" = $1
    `, userID).Scan(
		&profile.ID,
		&profile.Name,
		&profile.Email,
		&profile.Role,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return Profile{}, errs.New(errs.NotFound, "Pengguna tidak ditemukan")
	}

	if err != nil {
		return Profile{}, fmt.Errorf("ambil profil pengguna: %w", err)
	}

	return profile, nil
}

// updateProfileDB memperbarui nama pengguna di PostgreSQL.
func (s *Store) updateProfileDB(userID, name string) error {
	n := strings.TrimSpace(name)
	if n == "" || utf8.RuneCountInString(n) > 80 {
		return errs.New(errs.Invalid, "Nama wajib diisi (maksimal 80 karakter)")
	}

	result, err := s.db.Exec(`
        UPDATE "User"
        SET "name" = $1
        WHERE "id" = $2
    `, n, userID)

	if err != nil {
		return fmt.Errorf("perbarui profil pengguna: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("periksa profil yang diperbarui: %w", err)
	}

	if affected == 0 {
		return errs.New(errs.NotFound, "Pengguna tidak ditemukan")
	}

	return nil
}

// changePasswordDB mengganti password pengguna di PostgreSQL.
func (s *Store) changePasswordDB(userID, current, next string) error {
	var passwordHash string

	err := s.db.QueryRow(`
        SELECT "passwordHash"
        FROM "User"
        WHERE "id" = $1
    `, userID).Scan(&passwordHash)

	if errors.Is(err, sql.ErrNoRows) {
		return errs.New(errs.NotFound, "Pengguna tidak ditemukan")
	}

	if err != nil {
		return fmt.Errorf("ambil password pengguna: %w", err)
	}

	if !checkPassword(current, passwordHash) {
		return errs.New(errs.Unauthenticated, "Password saat ini salah")
	}

	if len(next) < 8 {
		return errs.New(errs.Invalid, "Password baru minimal 8 karakter")
	}

	if next == current {
		return errs.New(errs.Invalid, "Password baru harus berbeda")
	}

	newHash := hashPassword(next)

	_, err = s.db.Exec(`
        UPDATE "User"
        SET "passwordHash" = $1
        WHERE "id" = $2
    `, newHash, userID)

	if err != nil {
		return fmt.Errorf("perbarui password pengguna: %w", err)
	}

	return nil
}

// deleteAccountDB menghapus sesi dan token, lalu menganonimkan akun.
func (s *Store) deleteAccountDB(userID, password string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("mulai transaksi hapus akun: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var passwordHash string

	err = tx.QueryRow(`
        SELECT "passwordHash"
        FROM "User"
        WHERE "id" = $1
        FOR UPDATE
    `, userID).Scan(&passwordHash)

	if errors.Is(err, sql.ErrNoRows) {
		return errs.New(errs.NotFound, "Pengguna tidak ditemukan")
	}
	if err != nil {
		return fmt.Errorf("ambil akun: %w", err)
	}

	if !checkPassword(password, passwordHash) {
		return errs.New(errs.Unauthenticated, "Password salah")
	}

	// Hapus token verifikasi email.
	_, err = tx.Exec(`
        DELETE FROM "VerificationToken"
        WHERE "userId" = $1
    `, userID)
	if err != nil {
		return fmt.Errorf("hapus token verifikasi: %w", err)
	}

	// Cabut semua sesi pengguna.
	_, err = tx.Exec(`
        DELETE FROM "Session"
        WHERE "userId" = $1
    `, userID)
	if err != nil {
		return fmt.Errorf("hapus sesi pengguna: %w", err)
	}

	// Anonimkan akun, bukan menghapus baris User.
	_, err = tx.Exec(`
        UPDATE "User"
        SET "name" = '',
            "email" = $1,
            "passwordHash" = ''
        WHERE "id" = $2
    `, "deleted-"+userID, userID)
	if err != nil {
		return fmt.Errorf("anonimkan akun: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("simpan penghapusan akun: %w", err)
	}

	return nil
}

// createAdminDB membuat akun admin yang langsung terverifikasi.
func (s *Store) createAdminDB(name, email, password string) string {
	userID := id.New()
	now := s.o.Now()
	passwordHash := hashPassword(password)

	_, err := s.db.Exec(`
        INSERT INTO "User"
            ("id", "name", "email", "passwordHash", "role", "emailVerifiedAt", "createdAt")
        VALUES ($1, $2, $3, $4, $5, $6, $7)
    `,
		userID,
		name,
		strings.ToLower(email),
		passwordHash,
		Admin,
		now,
		now,
	)

	if err != nil {
		return ""
	}

	return userID
}
