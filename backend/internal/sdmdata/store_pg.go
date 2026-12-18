package sdmdata

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/koperasi-cempaka/backend/internal/db"
)

// PGStore menyimpan data SDM di PostgreSQL (lihat schema.sql).
type PGStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) *PGStore { return &PGStore{pool: pool} }

const tglSQL = "COALESCE(to_char(%s, 'YYYY-MM-DD'), '')"

func tgl(col string) string { return fmt.Sprintf(tglSQL, col) }

func (p *PGStore) ListGaji() (map[string]Gaji, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT g.karyawan, COALESCE(k.nip, ''), k.nama, g.total, `+
		tgl("g.pkwt_awal")+`, `+tgl("g.pkwt_akhir")+` FROM gaji_karyawan g JOIN karyawan k ON k.kode = g.karyawan`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Gaji{}
	for rows.Next() {
		var g Gaji
		if err := rows.Scan(&g.Karyawan, &g.NIP, &g.Nama, &g.Total, &g.PKWTAwal, &g.PKWTAkhir); err != nil {
			return nil, err
		}
		g.IsiBagian()
		out[g.Karyawan] = g
	}
	return out, rows.Err()
}

func (p *PGStore) SetGaji(g Gaji) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	var awal, akhir any
	if g.PKWTAwal != "" {
		awal = g.PKWTAwal
	}
	if g.PKWTAkhir != "" {
		akhir = g.PKWTAkhir
	}
	// total adalah sumber utama; gaji_pokok dan tunjangan ikut disimpan agar kolom lama tetap sesuai.
	_, err := p.pool.Exec(ctx, `INSERT INTO gaji_karyawan (karyawan, total, gaji_pokok, tunjangan, pkwt_awal, pkwt_akhir)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (karyawan) DO UPDATE SET total = EXCLUDED.total, gaji_pokok = EXCLUDED.gaji_pokok,
			tunjangan = EXCLUDED.tunjangan, pkwt_awal = EXCLUDED.pkwt_awal, pkwt_akhir = EXCLUDED.pkwt_akhir`,
		g.Karyawan, g.Total, g.GajiPokok, g.Tunjangan, awal, akhir)
	return err
}

func (p *PGStore) ListTambahan(periode string) (map[string]Tambahan, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT karyawan, tunj_komunikasi, bonus, lembur, potongan, bpjs_kesehatan,
		bpjs_ketenagakerjaan, pph, iuran, potongan_pinjaman FROM gaji_periode WHERE periode = $1`, periode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]Tambahan{}
	for rows.Next() {
		var t Tambahan
		if err := rows.Scan(&t.Karyawan, &t.TunjKomunikasi, &t.Bonus, &t.Lembur, &t.Potongan, &t.BPJSKesehatan,
			&t.BPJSKetenagakerjaan, &t.PPh, &t.Iuran, &t.PotonganPinjaman); err != nil {
			return nil, err
		}
		out[t.Karyawan] = t
	}
	return out, rows.Err()
}

func (p *PGStore) SetTambahan(periode string, t Tambahan) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	_, err := p.pool.Exec(ctx, `INSERT INTO gaji_periode (periode, karyawan, tunj_komunikasi, bonus, lembur, potongan,
		bpjs_kesehatan, bpjs_ketenagakerjaan, pph, iuran, potongan_pinjaman)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (periode, karyawan) DO UPDATE SET tunj_komunikasi = EXCLUDED.tunj_komunikasi, bonus = EXCLUDED.bonus,
			lembur = EXCLUDED.lembur, potongan = EXCLUDED.potongan, bpjs_kesehatan = EXCLUDED.bpjs_kesehatan,
			bpjs_ketenagakerjaan = EXCLUDED.bpjs_ketenagakerjaan, pph = EXCLUDED.pph, iuran = EXCLUDED.iuran,
			potongan_pinjaman = EXCLUDED.potongan_pinjaman`,
		periode, t.Karyawan, t.TunjKomunikasi, t.Bonus, t.Lembur, t.Potongan, t.BPJSKesehatan, t.BPJSKetenagakerjaan,
		t.PPh, t.Iuran, t.PotonganPinjaman)
	return err
}

const izinCols = `i.kode, i.karyawan, COALESCE(k.nama, ''), i.jenis, ` + "to_char(i.mulai, 'YYYY-MM-DD'), to_char(i.selesai, 'YYYY-MM-DD'), " +
	`i.alasan, i.status, COALESCE(i.catatan, ''), COALESCE(i.diputus_oleh, '')`

func scanIzin(row pgx.CollectableRow) (Izin, error) {
	var i Izin
	err := row.Scan(&i.Kode, &i.Karyawan, &i.Nama, &i.Jenis, &i.Mulai, &i.Selesai, &i.Alasan, &i.Status, &i.Catatan, &i.DiputusOleh)
	return i, err
}

func (p *PGStore) ListIzin() ([]Izin, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT `+izinCols+` FROM pengajuan_izin i JOIN karyawan k ON k.kode = i.karyawan ORDER BY i.kode DESC`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanIzin)
}

func (p *PGStore) CreateIzin(i Izin) (Izin, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	err := p.pool.QueryRow(ctx, `INSERT INTO pengajuan_izin (kode, karyawan, jenis, mulai, selesai, alasan, status)
		VALUES ('IZN-' || lpad((COALESCE((SELECT MAX(substring(kode from '[0-9]+$')::int) FROM pengajuan_izin), 0) + 1)::text, 3, '0'),
			$1, $2, $3, $4, $5, $6)
		RETURNING kode`, i.Karyawan, i.Jenis, i.Mulai, i.Selesai, i.Alasan, StatusDiajukan).Scan(&i.Kode)
	if err != nil {
		return Izin{}, err
	}
	i.Status = StatusDiajukan
	return i, nil
}

func (p *PGStore) PutusIzin(kode, status, catatan, oleh string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `UPDATE pengajuan_izin SET status = $2, catatan = $3, diputus_oleh = $4
		WHERE kode = $1 AND status = 'Diajukan'`, kode, status, catatan, oleh)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		var ada bool
		if err := p.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pengajuan_izin WHERE kode = $1)`, kode).Scan(&ada); err != nil {
			return err
		}
		if !ada {
			return ErrNotFound
		}
		return ErrSudahPutus
	}
	return nil
}

const perjadinCols = `d.kode, d.karyawan, COALESCE(k.nama, ''), d.tujuan, to_char(d.berangkat, 'YYYY-MM-DD'),
	to_char(d.kembali, 'YYYY-MM-DD'), d.keperluan, d.nominal, d.status, COALESCE(d.catatan, ''), COALESCE(d.diputus_oleh, '')`

func scanPerjadin(row pgx.CollectableRow) (Perjadin, error) {
	var d Perjadin
	err := row.Scan(&d.Kode, &d.Karyawan, &d.Nama, &d.Tujuan, &d.Berangkat, &d.Kembali, &d.Keperluan, &d.Nominal,
		&d.Status, &d.Catatan, &d.DiputusOleh)
	d.Bukti = []Bukti{}
	return d, err
}

func (p *PGStore) ListPerjadin() ([]Perjadin, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT `+perjadinCols+` FROM perjalanan_dinas d JOIN karyawan k ON k.kode = d.karyawan ORDER BY d.kode DESC`)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, scanPerjadin)
	if err != nil {
		return nil, err
	}
	brows, err := p.pool.Query(ctx, `SELECT id, perjadin, nama, jenis FROM perjalanan_dinas_bukti ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer brows.Close()
	bukti := map[string][]Bukti{}
	for brows.Next() {
		var b Bukti
		var kode string
		if err := brows.Scan(&b.ID, &kode, &b.Nama, &b.Jenis); err != nil {
			return nil, err
		}
		bukti[kode] = append(bukti[kode], b)
	}
	if err := brows.Err(); err != nil {
		return nil, err
	}
	for i := range list {
		if b, ok := bukti[list[i].Kode]; ok {
			list[i].Bukti = b
		}
	}
	return list, nil
}

func (p *PGStore) CreatePerjadin(d Perjadin) (Perjadin, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	err := p.pool.QueryRow(ctx, `INSERT INTO perjalanan_dinas (kode, karyawan, tujuan, berangkat, kembali, keperluan, nominal, status)
		VALUES ('PDJ-' || lpad((COALESCE((SELECT MAX(substring(kode from '[0-9]+$')::int) FROM perjalanan_dinas), 0) + 1)::text, 3, '0'),
			$1, $2, $3, $4, $5, $6, $7)
		RETURNING kode`, d.Karyawan, d.Tujuan, d.Berangkat, d.Kembali, d.Keperluan, d.Nominal, StatusDiajukan).Scan(&d.Kode)
	if err != nil {
		return Perjadin{}, err
	}
	d.Status = StatusDiajukan
	d.Bukti = []Bukti{}
	return d, nil
}

func (p *PGStore) PutusPerjadin(kode, status, catatan, oleh string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `UPDATE perjalanan_dinas SET status = $2, catatan = $3, diputus_oleh = $4
		WHERE kode = $1 AND status = 'Diajukan'`, kode, status, catatan, oleh)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		if _, err := p.PemilikPerjadin(kode); err != nil {
			return err
		}
		return ErrSudahPutus
	}
	return nil
}

func (p *PGStore) AddBukti(perjadin string, b Bukti) (Bukti, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	err := p.pool.QueryRow(ctx, `INSERT INTO perjalanan_dinas_bukti (perjadin, nama, jenis, data)
		SELECT kode, $2, $3, $4 FROM perjalanan_dinas WHERE kode = $1 RETURNING id`,
		perjadin, b.Nama, b.Jenis, b.Data).Scan(&b.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Bukti{}, ErrNotFound
	}
	return b, err
}

func (p *PGStore) GetBukti(perjadin string, id int64) (Bukti, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	var b Bukti
	err := p.pool.QueryRow(ctx, `SELECT id, nama, jenis, data FROM perjalanan_dinas_bukti WHERE perjadin = $1 AND id = $2`,
		perjadin, id).Scan(&b.ID, &b.Nama, &b.Jenis, &b.Data)
	if errors.Is(err, pgx.ErrNoRows) {
		return Bukti{}, ErrNotFound
	}
	return b, err
}

func (p *PGStore) PemilikPerjadin(kode string) (string, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	var k string
	err := p.pool.QueryRow(ctx, `SELECT karyawan FROM perjalanan_dinas WHERE kode = $1`, kode).Scan(&k)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return k, err
}

func (p *PGStore) ListPeriodeMaster() ([]PeriodeMaster, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT periode, status, `+tgl("tanggal_submit")+` FROM gaji_periode_master ORDER BY periode DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PeriodeMaster{}
	for rows.Next() {
		var m PeriodeMaster
		if err := rows.Scan(&m.Periode, &m.Status, &m.TanggalSubmit); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (p *PGStore) GetPeriodeMaster(periode string) (PeriodeMaster, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	var m PeriodeMaster
	err := p.pool.QueryRow(ctx, `SELECT periode, status, `+tgl("tanggal_submit")+` FROM gaji_periode_master WHERE periode = $1`, periode).
		Scan(&m.Periode, &m.Status, &m.TanggalSubmit)
	if errors.Is(err, pgx.ErrNoRows) {
		return PeriodeMaster{}, ErrNotFound
	}
	return m, err
}

func (p *PGStore) CreatePeriodeMaster(periode string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tag, err := p.pool.Exec(ctx, `INSERT INTO gaji_periode_master (periode, status) VALUES ($1, $2) ON CONFLICT (periode) DO NOTHING`,
		periode, StatusPeriodeDraf)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrSudahAda
	}
	return nil
}

// SubmitPeriode mengunci periode dan menyimpan slip semuanya dalam satu transaksi.
func (p *PGStore) SubmitPeriode(periode string, slips []Slip, tanggal string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	tx, err := p.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM gaji_periode_master WHERE periode = $1 FOR UPDATE`, periode).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if status == StatusPeriodeSubmit {
		return ErrPeriodeTerkunci
	}
	if _, err := tx.Exec(ctx, `DELETE FROM slip_gaji WHERE periode = $1`, periode); err != nil {
		return err
	}
	for _, s := range slips {
		if _, err := tx.Exec(ctx, `INSERT INTO slip_gaji (periode, karyawan, nip, nama, jabatan, departemen, gaji_pokok,
			tunj_jabatan, tunj_makan, tunj_transport, bonus, lembur, terlambat, potongan_absensi, potongan_lainnya, gaji_bersih, no_rekening, metode_bayar)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)`,
			periode, s.Kode, s.NIP, s.Nama, s.Jabatan, s.Departemen, s.GajiPokok, s.TunjJabatan, s.TunjMakan, s.TunjTransport,
			s.Bonus, s.Lembur, s.Terlambat, s.PotonganAbsensi, s.PotonganLainnya, s.GajiBersih, s.NoRekening, s.MetodeBayar); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE gaji_periode_master SET status = $2, tanggal_submit = $3::date WHERE periode = $1`,
		periode, StatusPeriodeSubmit, tanggal); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (p *PGStore) ListSlip(periode string) ([]Slip, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT periode, karyawan, nip, nama, jabatan, departemen, gaji_pokok, tunj_jabatan, tunj_makan,
		tunj_transport, bonus, lembur, terlambat, potongan_absensi, potongan_lainnya, gaji_bersih, no_rekening, metode_bayar
		FROM slip_gaji WHERE periode = $1 ORDER BY karyawan`, periode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Slip{}
	for rows.Next() {
		var s Slip
		if err := rows.Scan(&s.Periode, &s.Kode, &s.NIP, &s.Nama, &s.Jabatan, &s.Departemen, &s.GajiPokok, &s.TunjJabatan,
			&s.TunjMakan, &s.TunjTransport, &s.Bonus, &s.Lembur, &s.Terlambat, &s.PotonganAbsensi, &s.PotonganLainnya, &s.GajiBersih, &s.NoRekening, &s.MetodeBayar); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
