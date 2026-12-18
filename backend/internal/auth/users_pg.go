package auth

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/koperasi-cempaka/backend/internal/db"
)

// PGUsers menyimpan user di tabel `users` PostgreSQL.
type PGUsers struct{ pool *pgxpool.Pool }

func NewPGUsers(pool *pgxpool.Pool) *PGUsers { return &PGUsers{pool: pool} }

// nextKodePG menaikkan nomor urut kode user untuk role di dalam transaksi.
func nextKodePG(tx pgx.Tx, role string) (string, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	prefix := rolePrefix(role)
	var n int
	err := tx.QueryRow(ctx, `INSERT INTO kode_urut (nama, terakhir) VALUES ($1, 1)
		ON CONFLICT (nama) DO UPDATE SET terakhir = kode_urut.terakhir + 1
		RETURNING terakhir`, "user:"+prefix).Scan(&n)
	return formatKode(prefix, n), err
}

func (p *PGUsers) Create(username, password, name, role string) error {
	username, name, role, hash, err := prepareNew(username, password, name, role)
	if err != nil {
		return err
	}
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users WHERE username = $1)`, username).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return ErrUserExists
		}
		kode, err := nextKodePG(tx, role)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO users (username, kode, nama, role, password_hash) VALUES ($1, $2, $3, $4, $5)`,
			username, kode, name, role, string(hash))
		if db.IsUnique(err) {
			return ErrUserExists
		}
		return err
	})
}

// lockAdmins mengunci tabel users agar cek "admin terakhir" tidak balapan.
func lockAdmins(tx pgx.Tx) (int, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	if _, err := tx.Exec(ctx, `LOCK TABLE users IN SHARE ROW EXCLUSIVE MODE`); err != nil {
		return 0, err
	}
	var n int
	err := tx.QueryRow(ctx, `SELECT count(*) FROM users WHERE role = $1`, RoleAdmin).Scan(&n)
	return n, err
}

func (p *PGUsers) Update(username, name, role, password string) error {
	username = normUsername(username)
	name, role, hash, err := prepareUpdate(name, role, password)
	if err != nil {
		return err
	}
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		admins, err := lockAdmins(tx)
		if err != nil {
			return err
		}
		var oldRole, kode string
		err = tx.QueryRow(ctx, `SELECT role, kode FROM users WHERE username = $1`, username).Scan(&oldRole, &kode)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotFound
		} else if err != nil {
			return err
		}
		if oldRole == RoleAdmin && role != RoleAdmin && admins <= 1 {
			return ErrLastAdmin
		}
		if role != oldRole {
			if kode, err = nextKodePG(tx, role); err != nil {
				return err
			}
		}
		if hash == nil {
			_, err = tx.Exec(ctx, `UPDATE users SET kode = $2, nama = $3, role = $4 WHERE username = $1`, username, kode, name, role)
		} else {
			_, err = tx.Exec(ctx, `UPDATE users SET kode = $2, nama = $3, role = $4, password_hash = $5 WHERE username = $1`,
				username, kode, name, role, string(hash))
		}
		return err
	})
}

func (p *PGUsers) Delete(username string) error {
	username = normUsername(username)
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		admins, err := lockAdmins(tx)
		if err != nil {
			return err
		}
		var role string
		err = tx.QueryRow(ctx, `SELECT role FROM users WHERE username = $1`, username).Scan(&role)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotFound
		} else if err != nil {
			return err
		}
		if role == RoleAdmin && admins <= 1 {
			return ErrLastAdmin
		}
		_, err = tx.Exec(ctx, `DELETE FROM users WHERE username = $1`, username)
		return err
	})
}

func (p *PGUsers) get(username string) (User, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	var u User
	var hash string
	err := p.pool.QueryRow(ctx, `SELECT username, kode, nama, role, subrole, password_hash, warna_sidebar FROM users WHERE username = $1`,
		normUsername(username)).Scan(&u.Username, &u.Kode, &u.Name, &u.Role, &u.SubRole, &hash, &u.WarnaSidebar)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUserNotFound
	}
	u.passwordHash = []byte(hash)
	return u, err
}

func (p *PGUsers) Get(username string) (User, error) { return p.get(username) }

func (p *PGUsers) Authenticate(username, password string) (User, error) {
	u, err := p.get(username)
	if errors.Is(err, ErrUserNotFound) {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return User{}, ErrBadLogin
	} else if err != nil {
		return User{}, err
	}
	if bcrypt.CompareHashAndPassword(u.passwordHash, []byte(password)) != nil {
		return User{}, ErrBadLogin
	}
	return u, nil
}

func (p *PGUsers) List() ([]User, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT username, kode, nama, role, subrole FROM users ORDER BY username`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (User, error) {
		var u User
		err := r.Scan(&u.Username, &u.Kode, &u.Name, &u.Role, &u.SubRole)
		return u, err
	})
}

// SetFoto menyimpan foto profil user (PostgreSQL). Foto kosong menghapus foto.
func (p *PGUsers) SetFoto(username, foto string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `UPDATE users SET foto = NULLIF($2, '') WHERE username = $1`, normUsername(username), foto)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

// SetWarnaSidebar menyimpan warna sidebar user (PostgreSQL).
func (p *PGUsers) SetWarnaSidebar(username, warna string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `UPDATE users SET warna_sidebar = $2 WHERE username = $1`, normUsername(username), warna)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}

// GetFoto mengembalikan foto profil user (PostgreSQL).
func (p *PGUsers) GetFoto(username string) (string, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	var foto *string
	err := p.pool.QueryRow(ctx, `SELECT foto FROM users WHERE username = $1`, normUsername(username)).Scan(&foto)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrUserNotFound
	} else if err != nil {
		return "", err
	}
	if foto == nil {
		return "", nil
	}
	return *foto, nil
}

// SetSubRole menyimpan sub-role user (PostgreSQL). Sub-role kosong = tidak punya sub-role.
func (p *PGUsers) SetSubRole(username, subrole string) error {
	subrole, err := checkSubRole(subrole)
	if err != nil {
		return err
	}
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `UPDATE users SET subrole = $2 WHERE username = $1`, normUsername(username), subrole)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrUserNotFound
	}
	return nil
}
