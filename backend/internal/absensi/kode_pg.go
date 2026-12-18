package absensi

import (
	"github.com/koperasi-cempaka/backend/internal/db"
)

// KodeList, KodeSimpan, dan KodeHapus untuk PostgreSQL (tabel absensi_kode).

func (p *PGStore) KodeList(dari, sampai string) ([]KodeAbsen, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT karyawan, to_char(tanggal, 'YYYY-MM-DD'), slot, kode FROM absensi_kode
		WHERE tanggal BETWEEN $1 AND $2 ORDER BY tanggal, karyawan, slot`, dari, sampai)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []KodeAbsen
	for rows.Next() {
		var k KodeAbsen
		if err := rows.Scan(&k.Karyawan, &k.Tanggal, &k.Slot, &k.Kode); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

func (p *PGStore) KodeSimpan(k KodeAbsen) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	_, err := p.pool.Exec(ctx, `INSERT INTO absensi_kode (karyawan, tanggal, slot, kode)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (karyawan, tanggal, slot) DO UPDATE SET kode = EXCLUDED.kode`,
		k.Karyawan, k.Tanggal, k.Slot, k.Kode)
	return err
}

func (p *PGStore) KodeHapus(karyawan, tanggal, slot string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `DELETE FROM absensi_kode WHERE karyawan = $1 AND tanggal = $2 AND slot = $3`,
		karyawan, tanggal, slot)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrKodeTidakAda
	}
	return nil
}
