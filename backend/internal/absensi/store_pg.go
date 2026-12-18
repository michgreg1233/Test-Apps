package absensi

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/koperasi-cempaka/backend/internal/db"
)

// PGStore menyimpan absensi dan lokasi kantor di PostgreSQL.
type PGStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) *PGStore { return &PGStore{pool: pool} }

const selectCols = `karyawan, to_char(tanggal, 'YYYY-MM-DD') AS tanggal, jam_masuk, lat_masuk, lng_masuk, jarak_masuk,
	terlambat, COALESCE(lokasi_masuk, '') AS lokasi_masuk, jam_pulang, COALESCE(lat_pulang, 0) AS lat_pulang,
	COALESCE(lng_pulang, 0) AS lng_pulang, COALESCE(lokasi_pulang, '') AS lokasi_pulang,
	COALESCE(jarak_pulang, 0) AS jarak_pulang, pulang_cepat`

func scanRecord(row pgx.CollectableRow) (Record, error) {
	var r Record
	var masuk time.Time
	var pulang *time.Time
	err := row.Scan(&r.Karyawan, &r.Tanggal, &masuk, &r.LatMasuk, &r.LngMasuk, &r.JarakMasuk,
		&r.Terlambat, &r.LokasiMasuk, &pulang, &r.LatPulang, &r.LngPulang, &r.LokasiPulang,
		&r.JarakPulang, &r.PulangCepat)
	if err != nil {
		return r, err
	}
	m := masuk.In(WIB)
	r.JamMasuk = &m
	if pulang != nil {
		p := pulang.In(WIB)
		r.JamPulang = &p
	}
	return r, nil
}

func (p *PGStore) Get(karyawan, tanggal string) (*Record, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT `+selectCols+` FROM absensi WHERE karyawan = $1 AND tanggal = $2`, karyawan, tanggal)
	if err != nil {
		return nil, err
	}
	r, err := pgx.CollectOneRow(rows, scanRecord)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (p *PGStore) Masuk(rec Record) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	_, err := p.pool.Exec(ctx, `INSERT INTO absensi (karyawan, tanggal, jam_masuk, lat_masuk, lng_masuk, jarak_masuk, terlambat, lokasi_masuk, foto_masuk)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		rec.Karyawan, rec.Tanggal, rec.JamMasuk, rec.LatMasuk, rec.LngMasuk, rec.JarakMasuk, rec.Terlambat, rec.LokasiMasuk, rec.FotoMasuk)
	if db.IsUnique(err) {
		return ErrSudahAbsen
	}
	return err
}

func (p *PGStore) Pulang(karyawan, tanggal string, jam time.Time, lokasi Lokasi, lokasiNama string, jarak float64, foto string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `UPDATE absensi SET jam_pulang = $3, lat_pulang = $4, lng_pulang = $5,
		lokasi_pulang = $6, jarak_pulang = $7, pulang_cepat = $8, foto_pulang = $9
		WHERE karyawan = $1 AND tanggal = $2 AND jam_pulang IS NULL`,
		karyawan, tanggal, jam, lokasi.Lat, lokasi.Lng, lokasiNama, jarak, PulangCepat(jam), foto)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		r, err := p.Get(karyawan, tanggal)
		if err != nil {
			return err
		}
		if r == nil {
			return ErrBelumMasuk
		}
		return ErrSudahPulang
	}
	return nil
}

func (p *PGStore) Rekap(dari, sampai string) ([]Record, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT `+selectCols+` FROM absensi
		WHERE tanggal BETWEEN $1 AND $2 ORDER BY tanggal, karyawan`, dari, sampai)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanRecord)
}

func (p *PGStore) Foto(karyawan, tanggal, jenis string) (string, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	col := "foto_masuk"
	if jenis == "pulang" {
		col = "foto_pulang"
	}
	var foto *string
	err := p.pool.QueryRow(ctx, `SELECT `+col+` FROM absensi WHERE karyawan = $1 AND tanggal = $2`, karyawan, tanggal).Scan(&foto)
	if errors.Is(err, pgx.ErrNoRows) || foto == nil {
		return "", nil
	}
	return *foto, err
}

func (p *PGStore) LokasiList() ([]LokasiKantor, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT kode, nama, lat, lng FROM lokasi_absensi ORDER BY kode`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []LokasiKantor
	for rows.Next() {
		var k LokasiKantor
		if err := rows.Scan(&k.Kode, &k.Nama, &k.Lat, &k.Lng); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

func (p *PGStore) LokasiTambah(nama string, lokasi Lokasi) (LokasiKantor, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	var k LokasiKantor
	err := p.pool.QueryRow(ctx, `INSERT INTO lokasi_absensi (kode, nama, lat, lng)
		VALUES ('LOK-' || lpad((COALESCE((SELECT MAX(substring(kode from '[0-9]+$')::int) FROM lokasi_absensi), 0) + 1)::text, 3, '0'), $1, $2, $3)
		RETURNING kode, nama, lat, lng`, nama, lokasi.Lat, lokasi.Lng).Scan(&k.Kode, &k.Nama, &k.Lat, &k.Lng)
	return k, err
}

func (p *PGStore) LokasiHapus(kode string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `DELETE FROM lokasi_absensi WHERE kode = $1`, kode)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrLokasiTidakAda
	}
	return nil
}
