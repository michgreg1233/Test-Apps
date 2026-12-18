package lembur

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/koperasi-cempaka/backend/internal/db"
)

// PGStore menyimpan pengajuan lembur di PostgreSQL (tabel pengajuan_lembur).
type PGStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) *PGStore { return &PGStore{pool: pool} }

func (p *PGStore) List(karyawan string) ([]Pengajuan, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	q := `SELECT kode, karyawan, to_char(tanggal, 'YYYY-MM-DD'), jam::float8, hari_libur, status,
		diajukan_oleh, diputus_oleh, batch, konteks FROM pengajuan_lembur`
	var args []any
	if karyawan != "" {
		q += ` WHERE karyawan = $1`
		args = append(args, karyawan)
	}
	q += ` ORDER BY tanggal DESC, kode DESC`
	rows, err := p.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Pengajuan
	for rows.Next() {
		var r Pengajuan
		if err := rows.Scan(&r.Kode, &r.Karyawan, &r.Tanggal, &r.Jam, &r.HariLibur, &r.Status,
			&r.DiajukanOleh, &r.DiputusOleh, &r.Batch, &r.Konteks); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (p *PGStore) Tambah(list []Pengajuan) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, r := range list {
		if _, err := tx.Exec(ctx, `INSERT INTO pengajuan_lembur
			(karyawan, tanggal, jam, hari_libur, status, diajukan_oleh, diputus_oleh, batch, konteks)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			r.Karyawan, r.Tanggal, r.Jam, r.HariLibur, r.Status, r.DiajukanOleh, r.DiputusOleh, r.Batch, r.Konteks); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (p *PGStore) Putus(kode, status, oleh string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `UPDATE pengajuan_lembur SET status = $2, diputus_oleh = $3
		WHERE kode = $1 AND status = $4`, kode, status, oleh, StatusDiajukan)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 1 {
		return nil
	}
	var sekarang string
	err = p.pool.QueryRow(ctx, `SELECT status FROM pengajuan_lembur WHERE kode = $1`, kode).Scan(&sekarang)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrTidakAda
	}
	if err != nil {
		return err
	}
	return ErrSudahDiputus
}
