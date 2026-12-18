package sarana

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/koperasi-cempaka/backend/internal/db"
)

// PGStore menyimpan barang di tabel sarana_barang dan unit di tabel sarana_unit.
type PGStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) *PGStore { return &PGStore{pool: pool} }

func (p *PGStore) ListBarang() ([]Barang, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT b.kode, b.nama, b.departemen, b.satuan, COUNT(u.kode)::int
		FROM sarana_barang b LEFT JOIN sarana_unit u ON u.barang = b.kode
		GROUP BY b.kode ORDER BY b.kode`)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, scanBarang)
	if out == nil {
		out = []Barang{}
	}
	return out, err
}

func scanBarang(row pgx.CollectableRow) (Barang, error) {
	var b Barang
	err := row.Scan(&b.Kode, &b.Nama, &b.Departemen, &b.Satuan, &b.Jumlah)
	return b, err
}

func (p *PGStore) GetBarang(kode string) (Barang, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	var b Barang
	err := p.pool.QueryRow(ctx, `SELECT b.kode, b.nama, b.departemen, b.satuan, COUNT(u.kode)::int
		FROM sarana_barang b LEFT JOIN sarana_unit u ON u.barang = b.kode
		WHERE b.kode = $1 GROUP BY b.kode`, kode).Scan(&b.Kode, &b.Nama, &b.Departemen, &b.Satuan, &b.Jumlah)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, ErrNotFound
	}
	return b, err
}

func (p *PGStore) CreateBarang(b Barang) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	_, err := p.pool.Exec(ctx, `INSERT INTO sarana_barang (kode, nama, departemen, satuan) VALUES ($1, $2, $3, $4)`,
		b.Kode, b.Nama, b.Departemen, b.Satuan)
	if db.IsUnique(err) {
		return ErrDuplikat
	}
	return err
}

func (p *PGStore) UpdateBarang(kode string, b Barang) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `UPDATE sarana_barang SET nama = $2, departemen = $3, satuan = $4 WHERE kode = $1`,
		kode, b.Nama, b.Departemen, b.Satuan)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PGStore) DeleteBarang(kode string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `DELETE FROM sarana_barang WHERE kode = $1`, kode)
	if db.IsForeignKey(err) {
		return ErrMasihDipakai
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PGStore) ListUnit(barang string) ([]Unit, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT kode, barang, lokasi FROM sarana_unit WHERE barang = $1 ORDER BY kode`, barang)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, scanUnit)
	if out == nil {
		out = []Unit{}
	}
	return out, err
}

func scanUnit(row pgx.CollectableRow) (Unit, error) {
	var u Unit
	err := row.Scan(&u.Kode, &u.Barang, &u.Lokasi)
	return u, err
}

func (p *PGStore) GetUnit(kode string) (Unit, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	var u Unit
	err := p.pool.QueryRow(ctx, `SELECT kode, barang, lokasi FROM sarana_unit WHERE kode = $1`, kode).Scan(&u.Kode, &u.Barang, &u.Lokasi)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

// AddUnit menaikkan nomor urut barang lalu menyimpan unit baru; nomor tidak pernah dipakai ulang.
// Bila kode acak bentrok dengan unit lain, kode acak dibuat ulang.
func (p *PGStore) AddUnit(barang, lokasi string) (Unit, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	var nomor int
	err := p.pool.QueryRow(ctx, `UPDATE sarana_barang SET unit_terakhir = unit_terakhir + 1 WHERE kode = $1
		RETURNING unit_terakhir`, barang).Scan(&nomor)
	if errors.Is(err, pgx.ErrNoRows) {
		return Unit{}, ErrNotFound
	}
	if err != nil {
		return Unit{}, err
	}
	for i := 0; i < 5; i++ {
		acak, err := kodeAcak(8)
		if err != nil {
			return Unit{}, err
		}
		u := Unit{Kode: kodeUnit(barang, nomor, acak), Barang: barang, Lokasi: lokasi}
		_, err = p.pool.Exec(ctx, `INSERT INTO sarana_unit (kode, barang, lokasi) VALUES ($1, $2, $3)`, u.Kode, u.Barang, u.Lokasi)
		if !db.IsUnique(err) {
			return u, err
		}
	}
	return Unit{}, errors.New("gagal membuat kode unit unik")
}

func (p *PGStore) UpdateUnit(kode, lokasi string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `UPDATE sarana_unit SET lokasi = $2 WHERE kode = $1`, kode, lokasi)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (p *PGStore) DeleteUnit(kode string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `DELETE FROM sarana_unit WHERE kode = $1`, kode)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// GetFoto mengembalikan foto bukti unit ("" bila belum ada).
func (p *PGStore) GetFoto(kode string) (string, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	var foto *string
	err := p.pool.QueryRow(ctx, `SELECT foto FROM sarana_unit WHERE kode = $1`, kode).Scan(&foto)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil || foto == nil {
		return "", err
	}
	return *foto, nil
}

// SetFoto menyimpan foto bukti unit; foto kosong berarti dihapus.
func (p *PGStore) SetFoto(kode, foto string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	var nilai *string
	if foto != "" {
		nilai = &foto
	}
	tag, err := p.pool.Exec(ctx, `UPDATE sarana_unit SET foto = $2 WHERE kode = $1`, kode, nilai)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
