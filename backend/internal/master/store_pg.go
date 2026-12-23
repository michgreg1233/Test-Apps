package master

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/koperasi-cempaka/backend/internal/db"
)

// PGStore menyimpan data master di tabel PostgreSQL (lihat internal/db/schema.sql).
// Nama tabel = nama entity dengan "-" diganti "_" (mis. area_pelayanan);
// nama kolom = kunci isian di `editable`.
type PGStore struct{ pool *pgxpool.Pool }

func NewPGStore(pool *pgxpool.Pool) *PGStore { return &PGStore{pool: pool} }

// table aman dipakai di SQL karena hanya menerima entity yang dikenal (bukan input bebas).
func table(entity string) string {
	if _, ok := codes[entity]; !ok {
		panic("entity tidak dikenal: " + entity)
	}
	return strings.ReplaceAll(entity, "-", "_")
}

func (p *PGStore) List(entity string) ([]Row, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	q := fmt.Sprintf(`SELECT * FROM %s ORDER BY kode`, table(entity))
	if entity == "area-pelayanan" {
		q = `SELECT a.*, (SELECT count(*) FROM unit_pelayanan u WHERE u.area = a.kode) AS jumlah_unit
			FROM area_pelayanan a ORDER BY a.kode`
	}
	rows, err := p.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectRows(rows, pgx.RowToMap)
	if err != nil {
		return nil, err
	}
	res := make([]Row, len(out))
	cabang, err := p.daftarCabangAO(entity)
	if err != nil {
		return nil, err
	}
	for i, r := range out {
		for k, v := range r {
			switch x := v.(type) {
			case time.Time:
				if k == "created_at" || waktuPenuh[k] {
					r[k] = x.Format(time.RFC3339) // waktu pembuatan pengajuan memuat jam
				} else {
					r[k] = x.Format("2006-01-02")
				}
			case nil:
				delete(r, k)
			case []any:
				strs := make([]string, 0, len(x))
				for _, v := range x {
					strs = append(strs, fmt.Sprint(v))
				}
				r[k] = strs
			case pgtype.Numeric:
				f, _ := x.Float64Value()
				r[k] = f.Float64
			}
		}
		if entity == "area-pelayanan" {
			delete(r, "koperasi") // kolom lama dari sebelum area terhubung ke bank
		}
		if entity == "bank" {
			for _, k := range kolomBankLama {
				delete(r, k)
			}
		}
		if entity == "account-officer" {
			list := cabang[fmt.Sprint(r["kode"])]
			if list == nil {
				list = []string{}
			}
			r["cabang"] = list
		}
		res[i] = r
	}
	if entity == "bank" {
		if err := p.attachProduk(res); err != nil {
			return nil, err
		}
	}
	return res, nil
}

// attachProduk menambahkan daftar produk (tabel bank_produk) ke tiap baris bank.
func (p *PGStore) attachProduk(rows []Row) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	q, err := p.pool.Query(ctx, `SELECT bank, produk, usia_masuk, usia_lunas, COALESCE(maks_tenor, 0), COALESCE(maks_plafon, 0),
		rate_cbd::float8, rate_bank::float8, asuransi::float8
		FROM bank_produk ORDER BY bank, array_position(ARRAY['Reguler','Platinum','Plus','Yatim'], produk)`)
	if err != nil {
		return err
	}
	defer q.Close()
	byBank := map[string][]Produk{}
	for q.Next() {
		var bank string
		var pr Produk
		if err := q.Scan(&bank, &pr.Produk, &pr.UsiaMasuk, &pr.UsiaLunas, &pr.MaksTenor, &pr.MaksPlafon,
			&pr.RateCBD, &pr.RateBank, &pr.Asuransi); err != nil {
			return err
		}
		byBank[bank] = append(byBank[bank], pr)
	}
	if err := q.Err(); err != nil {
		return err
	}
	for _, r := range rows {
		list := byBank[fmt.Sprint(r["kode"])]
		if list == nil {
			list = []Produk{}
		}
		r["produk"] = list
	}
	return nil
}

func (p *PGStore) Create(entity string, in map[string]string) (Row, error) {
	row, fields, err := validate(entity, in)
	if err != nil {
		return nil, err
	}
	ctx, cancel := db.Ctx()
	defer cancel()
	err = pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		for _, f := range fields {
			if v, _ := row[f.key].(string); f.ref == "" || v == "" {
				continue // rujukan kosong (opsional) tidak perlu dicek
			}
			var ok bool
			q := fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s WHERE kode = $1)`, table(f.ref))
			if err := tx.QueryRow(ctx, q, row[f.key]).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return InputError(fmt.Sprintf("%s %v tidak ditemukan", f.label, row[f.key]))
			}
		}
		if entity == "account-officer" {
			form, _ := row["cabang"].([]string)
			fin, err := cabangAOFinal(form, nil, func(k string) (string, bool, error) { return statusUnitTx(ctx, tx, k) })
			if err != nil {
				return err
			}
			row["cabang"] = fin
			row["unit"] = fin[0]
		}
		// Daftar kode (mis. cabang AO) harus ada di tabel rujukannya.
		for _, f := range fields {
			list, ok := row[f.key].([]string)
			if !ok || f.ref == "" {
				continue
			}
			for _, k := range list {
				var ada bool
				if err := tx.QueryRow(ctx, fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s WHERE kode = $1)`, table(f.ref)), k).Scan(&ada); err != nil {
					return err
				}
				if !ada {
					return InputError(fmt.Sprintf("%s %v tidak ditemukan", f.label, k))
				}
			}
		}
		// Kode otomatis: lanjut dari nomor terbesar (nomor urut tersimpan atau kode
		// terbesar di tabel, mis. data contoh/impor), lalu pastikan belum dipakai.
		c := codes[entity]
		var maxKode int
		q := fmt.Sprintf(`SELECT COALESCE(MAX(substring(kode from '[0-9]+$')::int), 0) FROM %s`, table(entity))
		if err := tx.QueryRow(ctx, q).Scan(&maxKode); err != nil {
			return err
		}
		for {
			var n int
			err := tx.QueryRow(ctx, `INSERT INTO kode_urut (nama, terakhir) VALUES ($1, $2 + 1)
				ON CONFLICT (nama) DO UPDATE SET terakhir = GREATEST(kode_urut.terakhir, $2) + 1
				RETURNING terakhir`, "master:"+entity, maxKode).Scan(&n)
			if err != nil {
				return err
			}
			kode := fmt.Sprintf("%s-%0*d", c.prefix, c.digits, n)
			var used bool
			if err := tx.QueryRow(ctx, fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s WHERE kode = $1)`, table(entity)), kode).Scan(&used); err != nil {
				return err
			}
			if !used {
				row["kode"] = kode
				break
			}
		}
		if err := insertRow(tx, entity, row); err != nil {
			return err
		}
		return insertCabangAO(ctx, tx, entity, row)
	})
	if err != nil {
		return nil, err
	}
	if entity == "account-officer" {
		row["jumlah_nasabah"] = 0
	}
	return row, nil
}

func insertRow(tx pgx.Tx, entity string, row Row) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	cols := make([]string, 0, len(row))
	args := make([]any, 0, len(row))
	marks := make([]string, 0, len(row))
	for k, v := range row {
		if k == "produk" || k == "cabang" {
			continue // disimpan di tabel bank_produk
		}
		cols = append(cols, k) // kunci berasal dari definisi `editable`/data contoh, bukan input bebas
		args = append(args, v)
		marks = append(marks, fmt.Sprintf("$%d", len(args)))
	}
	q := fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s) ON CONFLICT (kode) DO NOTHING`,
		table(entity), strings.Join(cols, ", "), strings.Join(marks, ", "))
	if _, err := tx.Exec(ctx, q, args...); err != nil {
		return err
	}
	if list, ok := row["produk"].([]Produk); ok {
		for _, pr := range list {
			if _, err := tx.Exec(ctx, `INSERT INTO bank_produk (bank, produk, usia_masuk, usia_lunas, maks_tenor, rate_cbd, rate_bank, asuransi, maks_plafon)
				VALUES ($1, $2, $3, $4, NULLIF($5, 0), $6, $7, $8, NULLIF($9, 0)) ON CONFLICT (bank, produk) DO NOTHING`,
				row["kode"], pr.Produk, pr.UsiaMasuk, pr.UsiaLunas, pr.MaksTenor, pr.RateCBD, pr.RateBank, pr.Asuransi, pr.MaksPlafon); err != nil {
				return err
			}
		}
	}
	return nil
}

// statusUnitTx: status cabang (unit_pelayanan) menurut kode, dibaca dalam transaksi.
func statusUnitTx(ctx context.Context, tx pgx.Tx, kode string) (string, bool, error) {
	var st string
	err := tx.QueryRow(ctx, `SELECT status FROM unit_pelayanan WHERE kode = $1`, kode).Scan(&st)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return st, true, nil
}

// cabangTerhubungTx: cabang yang sudah terhubung ke AO ini di account_officer_cabang.
func cabangTerhubungTx(ctx context.Context, tx pgx.Tx, ao string) ([]string, error) {
	rows, err := tx.Query(ctx, `SELECT unit FROM account_officer_cabang WHERE ao = $1 ORDER BY unit`, ao)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// insertCabangAO mencatat cabang AO di tabel account_officer_cabang (satu AO bisa banyak cabang).
// Hanya untuk entity account-officer; entity lain dilewati.
func insertCabangAO(ctx context.Context, tx pgx.Tx, entity string, row Row) error {
	list, ok := row["cabang"].([]string)
	if entity != "account-officer" || !ok {
		return nil
	}
	for _, unit := range list {
		if _, err := tx.Exec(ctx, `INSERT INTO account_officer_cabang (ao, unit) VALUES ($1, $2) ON CONFLICT DO NOTHING`, row["kode"], unit); err != nil {
			return err
		}
	}
	return nil
}

// daftarCabangAO mengambil cabang tiap AO dari account_officer_cabang. Untuk entity lain hasilnya kosong.
func (p *PGStore) daftarCabangAO(entity string) (map[string][]string, error) {
	out := map[string][]string{}
	if entity != "account-officer" {
		return out, nil
	}
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT ao, unit FROM account_officer_cabang ORDER BY ao, unit`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var ao, unit string
		if err := rows.Scan(&ao, &unit); err != nil {
			return nil, err
		}
		out[ao] = append(out[ao], unit)
	}
	return out, rows.Err()
}

func (p *PGStore) Delete(entity, kode string) error {
	if !Editable(entity) {
		return InputError("Data ini tidak bisa dihapus lewat aplikasi")
	}
	kode = strings.ToUpper(strings.TrimSpace(kode))
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var k string
		err := tx.QueryRow(ctx, fmt.Sprintf(`SELECT kode FROM %s WHERE kode = $1 FOR UPDATE`, table(entity)), kode).Scan(&k)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if entity == "karyawan" {
			var punya bool
			if err := tx.QueryRow(ctx, `SELECT username IS NOT NULL FROM karyawan WHERE kode = $1`, kode).Scan(&punya); err != nil {
				return err
			}
			if punya {
				return errAkunHapus
			}
		}
		for other, cols := range refs {
			for col, target := range cols {
				if target != entity {
					continue
				}
				var n int
				q := fmt.Sprintf(`SELECT count(*) FROM %s WHERE %s = $1`, table(other), col)
				if err := tx.QueryRow(ctx, q, kode).Scan(&n); err != nil {
					return err
				}
				if n > 0 {
					return inUse(n, other)
				}
			}
		}
		_, err = tx.Exec(ctx, fmt.Sprintf(`DELETE FROM %s WHERE kode = $1`, table(entity)), kode)
		if db.IsForeignKey(err) {
			return ConflictError("Tidak bisa dihapus: masih dipakai oleh data lain.")
		}
		return err
	})
}

// Update mengubah satu baris (kode tetap). Untuk bank, daftar produk diganti seluruhnya.
func (p *PGStore) Update(entity, kode string, in map[string]string) (Row, error) {
	if !updatable[entity] {
		return nil, InputError("Data ini tidak bisa diubah lewat aplikasi")
	}
	row, fields, err := validate(entity, in)
	if err != nil {
		return nil, err
	}
	kode = strings.ToUpper(strings.TrimSpace(kode))
	ctx, cancel := db.Ctx()
	defer cancel()
	err = pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var k string
		err := tx.QueryRow(ctx, fmt.Sprintf(`SELECT kode FROM %s WHERE kode = $1 FOR UPDATE`, table(entity)), kode).Scan(&k)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if entity == "karyawan" && row["penempatan"] == PenempatanCabang {
			var punya bool
			if err := tx.QueryRow(ctx, `SELECT username IS NOT NULL FROM karyawan WHERE kode = $1`, kode).Scan(&punya); err != nil {
				return err
			}
			if punya {
				return errAkunCabang
			}
		}
		sets := []string{}
		args := []any{kode}
		cols := []string{}
		for _, f := range fields {
			if f.kind != "produk" && f.kind != "refmulti" {
				cols = append(cols, f.key)
			}
		}
		for _, c := range cols { // nama kolom dari definisi `editable`, bukan input bebas
			if _, ada := row[c]; !ada {
				// Kosong: pakai nilai bawaan kolom. Kolom teks wajib (mis. no_rekening, divisi) jadi '', kolom lain NULL.
				sets = append(sets, fmt.Sprintf("%s = DEFAULT", c))
				continue
			}
			args = append(args, row[c])
			sets = append(sets, fmt.Sprintf("%s = $%d", c, len(args)))
		}
		for _, f := range fields {
			if v, _ := row[f.key].(string); f.ref == "" || v == "" {
				continue // rujukan kosong (opsional) tidak perlu dicek
			}
			var ok bool
			if err := tx.QueryRow(ctx, fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s WHERE kode = $1)`, table(f.ref)), row[f.key]).Scan(&ok); err != nil {
				return err
			}
			if !ok {
				return InputError(fmt.Sprintf("%s %v tidak ditemukan", f.label, row[f.key]))
			}
		}
		// AO: cabang nonaktif yang sudah terhubung dipertahankan; pilihan form dicek lewat cabangAOFinal.
		if entity == "account-officer" {
			form, _ := row["cabang"].([]string)
			sudah, err := cabangTerhubungTx(ctx, tx, kode)
			if err != nil {
				return err
			}
			fin, err := cabangAOFinal(form, sudah, func(k string) (string, bool, error) { return statusUnitTx(ctx, tx, k) })
			if err != nil {
				return err
			}
			row["cabang"] = fin
		}
		// AO: cabang disimpan di account_officer_cabang (daftar lengkap), dan kolom unit diisi cabang pertama.
		if list, ok := row["cabang"].([]string); ok && entity == "account-officer" {
			for _, k := range list {
				var ada bool
				if err := tx.QueryRow(ctx, fmt.Sprintf(`SELECT EXISTS (SELECT 1 FROM %s WHERE kode = $1)`, table("unit-pelayanan")), k).Scan(&ada); err != nil {
					return err
				}
				if !ada {
					return InputError(fmt.Sprintf("Cabang %v tidak ditemukan", k))
				}
			}
			args = append(args, list[0])
			sets = append(sets, fmt.Sprintf("unit = $%d", len(args)))
			if _, err := tx.Exec(ctx, `DELETE FROM account_officer_cabang WHERE ao = $1`, kode); err != nil {
				return err
			}
			if err := insertCabangAO(ctx, tx, entity, Row{"kode": kode, "cabang": list}); err != nil {
				return err
			}
		}
		q := fmt.Sprintf(`UPDATE %s SET %s WHERE kode = $1`, table(entity), strings.Join(sets, ", "))
		if _, err := tx.Exec(ctx, q, args...); err != nil {
			return err
		}
		if list, ok := row["produk"].([]Produk); ok {
			if _, err := tx.Exec(ctx, `DELETE FROM bank_produk WHERE bank = $1`, kode); err != nil {
				return err
			}
			for _, pr := range list {
				if _, err := tx.Exec(ctx, `INSERT INTO bank_produk (bank, produk, usia_masuk, usia_lunas, maks_tenor, rate_cbd, rate_bank, asuransi, maks_plafon)
					VALUES ($1, $2, $3, $4, NULLIF($5, 0), $6, $7, $8, NULLIF($9, 0))`, kode, pr.Produk, pr.UsiaMasuk, pr.UsiaLunas, pr.MaksTenor, pr.RateCBD, pr.RateBank, pr.Asuransi, pr.MaksPlafon); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	row["kode"] = kode
	return row, nil
}

// SeedPG mengisi data contoh ke tabel yang masih kosong (untuk mencoba aplikasi).
// Mengembalikan true bila ada tabel yang diisi.
func SeedPG(pool *pgxpool.Pool) (bool, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	seeded := false
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		for _, e := range []struct {
			entity string
			rows   []Row
		}{
			{"bank", bank}, {"unit-pelayanan", unit},
			{"mitra", mitra},
		} {
			var n int
			if err := tx.QueryRow(ctx, fmt.Sprintf(`SELECT count(*) FROM %s`, table(e.entity))).Scan(&n); err != nil {
				return err
			}
			if n > 0 {
				continue
			}
			for _, r := range e.rows {
				if err := insertRow(tx, e.entity, r); err != nil {
					return fmt.Errorf("%s %v: %w", e.entity, r["kode"], err)
				}
			}
			seeded = true
		}
		return nil
	})
	return seeded && err == nil, err
}

// SudahImpor: apakah import sekali dengan kunci ini sudah pernah dijalankan.
func (p *PGStore) SudahImpor(kunci string) (bool, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	var ada bool
	err := p.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM data_impor WHERE kunci = $1)`, kunci).Scan(&ada)
	return ada, err
}

// TandaiImpor: mencatat bahwa import dengan kunci ini sudah selesai.
func (p *PGStore) TandaiImpor(kunci string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	_, err := p.pool.Exec(ctx, `INSERT INTO data_impor (kunci) VALUES ($1) ON CONFLICT DO NOTHING`, kunci)
	return err
}
