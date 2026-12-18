package master

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/koperasi-cempaka/backend/internal/db"
)

// Akun menghubungkan data karyawan dengan akun login (satu karyawan paling banyak
// satu akun, dan satu akun paling banyak milik satu karyawan).
type Akun interface {
	Karyawan(kode string) (Row, error)               // ErrNotFound bila tidak ada
	KaryawanByUsername(username string) (Row, error) // ErrNotFound bila akun tidak terhubung
	SetAkun(kode, username string) error             // username "" = lepaskan akun
}

var errAkunDipakai = ConflictError("Akun ini sudah terhubung ke karyawan lain")

// ---- memori ----

func (s *Store) Karyawan(kode string) (Row, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	i := s.find("karyawan", strings.TrimSpace(kode))
	if i < 0 {
		return nil, ErrNotFound
	}
	return cloneRows(s.data["karyawan"][i : i+1])[0], nil
}

func (s *Store) KaryawanByUsername(username string) (Row, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, r := range s.data["karyawan"] {
		if u, _ := r["username"].(string); u != "" && u == username {
			return cloneRows([]Row{r})[0], nil
		}
	}
	return nil, ErrNotFound
}

func (s *Store) SetAkun(kode, username string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find("karyawan", strings.TrimSpace(kode))
	if i < 0 {
		return ErrNotFound
	}
	if username == "" {
		delete(s.data["karyawan"][i], "username")
		return nil
	}
	for j, r := range s.data["karyawan"] {
		if u, _ := r["username"].(string); j != i && u == username {
			return errAkunDipakai
		}
	}
	s.data["karyawan"][i]["username"] = username
	return nil
}

// ---- PostgreSQL ----

func (p *PGStore) karyawanWhere(where string, arg any) (Row, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT kode, nama, COALESCE(jabatan, '') AS jabatan, penempatan, status,
		COALESCE(username, '') AS username FROM karyawan WHERE `+where, arg) // where: konstanta di file ini
	if err != nil {
		return nil, err
	}
	r, err := pgx.CollectOneRow(rows, pgx.RowToMap)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}
	if r["username"] == "" {
		delete(r, "username")
	}
	return r, nil
}

func (p *PGStore) Karyawan(kode string) (Row, error) {
	return p.karyawanWhere("kode = $1", strings.ToUpper(strings.TrimSpace(kode)))
}

func (p *PGStore) KaryawanByUsername(username string) (Row, error) {
	return p.karyawanWhere("username = $1", username)
}

func (p *PGStore) SetAkun(kode, username string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	var u any
	if username != "" {
		u = username
	}
	tag, err := p.pool.Exec(ctx, `UPDATE karyawan SET username = $2 WHERE kode = $1`, strings.ToUpper(strings.TrimSpace(kode)), u)
	if db.IsUnique(err) {
		return errAkunDipakai
	}
	if db.IsForeignKey(err) {
		return InputError(fmt.Sprintf("Akun %s tidak ditemukan", username))
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
