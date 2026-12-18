package absensi

import (
	"github.com/koperasi-cempaka/backend/internal/db"
)

// LiburList, LiburSimpan, dan LiburHapus untuk PostgreSQL (tabel hari_libur).

func (p *PGStore) LiburList() ([]HariLibur, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT to_char(tanggal, 'YYYY-MM-DD'), keterangan, kerja_tambahan FROM hari_libur ORDER BY tanggal`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HariLibur
	for rows.Next() {
		var h HariLibur
		if err := rows.Scan(&h.Tanggal, &h.Keterangan, &h.KerjaTambahan); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (p *PGStore) LiburSimpan(h HariLibur) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	_, err := p.pool.Exec(ctx, `INSERT INTO hari_libur (tanggal, keterangan, kerja_tambahan) VALUES ($1, $2, $3)
		ON CONFLICT (tanggal) DO UPDATE SET keterangan = EXCLUDED.keterangan, kerja_tambahan = EXCLUDED.kerja_tambahan`, h.Tanggal, h.Keterangan, h.KerjaTambahan)
	return err
}

func (p *PGStore) LiburHapus(tanggal string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `DELETE FROM hari_libur WHERE tanggal = $1`, tanggal)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLiburTidakAda
	}
	return nil
}
