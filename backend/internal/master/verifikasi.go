package master

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/db"
)

// Daftar Verifikasi (Operasional, Mich 2026-12-19).
// Pengajuan yang baru dibuat (verifikator kosong) tampil di antrian. Tombol Periksa memindahkannya
// ke tabel Verifikator sesuai user yang login. Verifikator 1, 2, 3 = pemegang role Staff Verifikator
// menurut urutan kode user (paling kecil = 1). Judul tiap tabel memakai nama pemegangnya.
// Setujui di Verifikator memasukkan pengajuan ke Daftar Komite (komite_masuk_pada terisi).
// Status Slik: ANTRI bila berkas slik belum diunggah, OKE bila sudah ada.

const halamanVerifikasi = "operasional/daftar-verifikasi"

// statusTaskMenungguVerifikasi: status task untuk pengajuan yang sedang di Daftar Verifikasi.
const statusTaskMenungguVerifikasi = "Menunggu Verifikasi"

// tahapSemuaVerifikator: penanda Setujui oleh Kelola penuh; tabel diambil dari pengajuan itu sendiri.
const tahapSemuaVerifikator = "*"

// statusTaskMenungguKomite: status task untuk pengajuan yang sudah ada di Daftar Komite.
const statusTaskMenungguKomite = "Menunggu Komite"

// pindahVerifikator: penyimpanan yang bisa memindahkan pengajuan ke tabel Verifikator N.
type pindahVerifikator interface {
	PindahVerifikator(kode, tahap, nama string, pada time.Time) error
}

// setujuiVerifikasi: penyimpanan yang bisa memasukkan pengajuan dari Verifikator N ke Daftar Komite.
type setujuiVerifikasi interface {
	SetujuiVerifikasi(kode, tahap string, pada time.Time) error
}

// pemegangVerifikator: satu user pemegang role Staff Verifikator.
type pemegangVerifikator struct {
	Kode     string
	Username string
	Nama     string
}

// daftarVerifikator: pemegang role Staff Verifikator, diurutkan menurut kode user.
func (h *Handler) daftarVerifikator() ([]pemegangVerifikator, error) {
	list, err := h.users.List()
	if err != nil {
		return nil, err
	}
	out := []pemegangVerifikator{}
	for _, x := range list {
		if x.Role == auth.RoleStaffVerifikator {
			out = append(out, pemegangVerifikator{Kode: x.Kode, Username: x.Username, Nama: x.Name})
		}
	}
	slices.SortFunc(out, func(a, b pemegangVerifikator) int { return strings.Compare(a.Kode, b.Kode) })
	return out, nil
}

// nomorVerifikator: "1", "2", atau "3" menurut urutan pemegang. "" bila user bukan pemegang atau urutannya lebih dari 3.
func nomorVerifikator(daftar []pemegangVerifikator, username string) string {
	for i, p := range daftar {
		if p.Username == username && i < 3 {
			return fmt.Sprint(i + 1)
		}
	}
	return ""
}

// namaVerifikator: nama pemegang tiap tahap ("1", "2", "3"). Tahap tanpa pemegang tidak masuk peta.
func namaVerifikator(daftar []pemegangVerifikator) map[string]string {
	out := map[string]string{}
	for i, p := range daftar {
		if i < 3 {
			out[fmt.Sprint(i+1)] = p.Nama
		}
	}
	return out
}

// statusSlikVerifikasi: status SLIK di Daftar Verifikasi (Mich, 2026-12-22).
// Hanya OKE bila hasil SLIK (hasil_slik) sudah ada dan status tersimpannya OKE. Bila hasil SLIK ada dan status
// tersimpannya selain OKE (mis. Reject), yang tampil status tersimpan itu. Selain itu ANTRI, termasuk bila
// hanya Berkas Slik (slik.pdf) yang sudah diunggah.
func statusSlikVerifikasi(kode, tersimpan string) string {
	if !adaBerkas(kode, "hasil_slik") || tersimpan == "" {
		return "ANTRI"
	}
	return tersimpan
}

// adaBerkas: berkas dengan kunci jenis (slik, hasil_slik, ...) sudah ada di folder pengajuan.
func adaBerkas(kode, kunci string) bool {
	_, err := os.Stat(filepath.Join(folderBerkas(kode), kunci+jenisBerkasList[kunci].ext))
	return err == nil
}

// adaBerkasSlik: Berkas Slik (slik.pdf) sudah diunggah. Dipakai Daftar Approval (approval.go).
func adaBerkasSlik(kode string) bool {
	return adaBerkas(kode, "slik")
}

// lamaAntrianJam: jam penuh sejak pengajuan dibuat sampai kini. nil bila waktu pembuatan tidak terbaca.
func lamaAntrianJam(dibuat any, kini time.Time) any {
	var t time.Time
	switch x := dibuat.(type) {
	case time.Time:
		t = x
	case string:
		p, err := time.Parse(time.RFC3339, x)
		if err != nil {
			return nil
		}
		t = p
	default:
		return nil
	}
	jam := int(kini.Sub(t).Hours())
	if jam < 0 {
		jam = 0
	}
	return jam
}

// teksBaris: isi kolom bertipe teks, kosong bila bukan teks.
func teksBaris(baris Row, kunci string) string {
	s, _ := baris[kunci].(string)
	return s
}

// kelompokVerifikasi: "antrian", "1"/"2"/"3" (tabel Verifikator), "komite" (sudah disetujui), atau "pending" (ditolak).
func kelompokVerifikasi(baris Row) string {
	if _, lengkap := baris["lengkap_pada"]; !lengkap {
		return "pelengkapan" // belum di-Approve: masih di Pelengkapan Data / Berkas, tidak tampil di sini
	}
	if teksBaris(baris, "ditolak_tahap") != "" {
		return "pending" // ditolak di Verifikasi atau Komite (Mich, 2026-12-21): tampil di Pending Verifikasi
	}
	if teksBaris(baris, "komite_status") == komiteDisetujui {
		return "disetujui" // sudah disetujui Komite (Mich, 2026-12-21): hilang dari Daftar Komite, tampil di Daftar Approval
	}
	if _, sudahKomite := baris["komite_masuk_pada"]; sudahKomite {
		return "komite"
	}
	if v := teksBaris(baris, "verifikator"); v != "" {
		return v
	}
	return "antrian"
}

// barisVerifikasi menyusun satu baris tabel Daftar Verifikasi.
// Status Pengajuan dana belum diisi (akan terisi otomatis dari menu lain), jadi dikirim kosong.
func barisVerifikasi(baris Row, namaUnit map[string]string, kini time.Time) map[string]any {
	kode := teksBaris(baris, "kode")
	unit := teksBaris(baris, "unit_pelayanan")
	if nama, ada := namaUnit[unit]; ada {
		unit = nama
	}
	return map[string]any{
		"kode":                  kode,
		"nopen":                 baris["nopen"],
		"nama_ktp":              baris["nama_ktp"],
		"nik_ktp":               baris["nik_ktp"],
		"tempat_lahir_ktp":      baris["tempat_lahir_ktp"],
		"tanggal_lahir_ktp":     baris["tanggal_lahir_ktp"],
		"jenis_kelamin":         baris["jenis_kelamin"],
		"status_perkawinan":     baris["status_perkawinan"],
		"unit_pelayanan":        unit,
		"bank":                  baris["bank"],
		"tenor":                 baris["tenor"],
		"plafon":                baris["plafon"],
		"produk_dipakai":        baris["produk_dipakai"],
		"jenis_pinjaman":        baris["jenis_pinjaman"],
		"status_pembiayaan":     baris["status_pembiayaan"],
		"status_task":           baris["status_task"],
		"status_slik":           statusSlikVerifikasi(kode, teksBaris(baris, "status_slik")),
		"lama_antrian":          lamaAntrianJam(baris["created_at"], kini),
		"status_pengajuan_dana": "",
		"status_komite":         teksBaris(baris, "komite_status"),
		"verifikator":           teksBaris(baris, "verifikator"),
		"verifikator_nama":      teksBaris(baris, "verifikator_nama"),
		"ditolak_tahap":         teksBaris(baris, "ditolak_tahap"),
		"ditolak_oleh":          teksBaris(baris, "ditolak_oleh"),
		"ditolak_pada":          baris["ditolak_pada"],
		"ditolak_catatan":       teksBaris(baris, "ditolak_catatan"),
		"time_bisnis":           waktuTahapDari(baris, kini).Bisnis,
		"time_bank":             waktuTahapDari(baris, kini).Bank,
		"time_ops":              waktuTahapDari(baris, kini).Ops,
	}
}

// DaftarVerifikasi: GET /api/verifikasi → {"antrian", "1", "2", "3", "komite": [...], "nama_verifikator": {...}}.
func (h *Handler) DaftarVerifikasi(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, halamanVerifikasi) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Daftar Verifikasi"})
		return
	}
	rows, err := h.store.List("pengajuan")
	if err != nil {
		writeErr(w, err)
		return
	}
	units, err := h.store.List("unit-pelayanan")
	if err != nil {
		writeErr(w, err)
		return
	}
	pemegang, err := h.daftarVerifikator()
	if err != nil {
		writeErr(w, err)
		return
	}
	namaUnit := map[string]string{}
	for _, x := range units {
		namaUnit[fmt.Sprint(x["kode"])] = fmt.Sprint(x["nama"])
	}
	kini := time.Now()
	out := map[string]any{
		"antrian":          []map[string]any{},
		"1":                []map[string]any{},
		"2":                []map[string]any{},
		"3":                []map[string]any{},
		"komite":           []map[string]any{},
		"pending":          []map[string]any{},
		"nama_verifikator": namaVerifikator(pemegang),
		// Tabel verifikator milik user yang login ("1", "2", "3", atau kosong). Dipakai untuk menampilkan tombol (Mich, 2026-12-21).
		"saya_verifikator": nomorVerifikator(pemegang, u.Username),
		// Kelola penuh (Asisten Direktur) boleh Setujui pengajuan di tabel verifikator mana pun (Mich, 2026-12-21).
		"bisa_semua": auth.CanManage(u),
	}
	for _, baris := range rows {
		kelompok := kelompokVerifikasi(baris)
		daftar, ada := out[kelompok].([]map[string]any)
		if !ada {
			continue
		}
		item := barisVerifikasi(baris, namaUnit, kini)
		// Status task mengikuti tabel tempat pengajuan berada (Mich, 2026-12-21). Tidak mengubah data di database:
		// antrian dan Verifikator → "Menunggu Verifikasi" (termasuk yang dikembalikan dari Komite), Komite → "Menunggu Komite".
		switch kelompok {
		case "komite":
			item["status_task"] = statusTaskMenungguKomite
		default:
			item["status_task"] = statusTaskMenungguVerifikasi
		}
		out[kelompok] = append(daftar, item)
	}
	auth.WriteJSON(w, http.StatusOK, out)
}

// PeriksaVerifikasi: POST /api/verifikasi/{kode}/periksa (tanpa isian).
// Pengajuan pindah ke tabel Verifikator sesuai user yang login. Hanya pemegang role Staff Verifikator.
// Pengajuan yang sudah diambil verifikator lain ditolak.
func (h *Handler) PeriksaVerifikasi(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, halamanVerifikasi) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Daftar Verifikasi"})
		return
	}
	if !auth.PunyaAksi(u, auth.AksiPeriksaVerifikasi) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Akun Anda tidak punya izin memeriksa pengajuan"})
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	if !kodeBerkasValid.MatchString(kode) {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Kode pengajuan tidak valid"})
		return
	}
	pemegang, err := h.daftarVerifikator()
	if err != nil {
		writeErr(w, err)
		return
	}
	tahap := nomorVerifikator(pemegang, u.Username)
	if tahap == "" {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Akun Anda belum termasuk Verifikator 1, 2, atau 3"})
		return
	}
	pindah, ok := h.store.(pindahVerifikator)
	if !ok {
		writeErr(w, errors.New("penyimpanan belum mendukung Daftar Verifikasi"))
		return
	}
	// Nama user yang Periksa disimpan di pengajuan, agar nama verifikator tetap meski pemegang role berganti (Mich, 2026-12-21).
	if err := pindah.PindahVerifikator(kode, tahap, namaPelaku(u), time.Now()); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]string{"verifikator": tahap})
}

// SetujuiVerifikasi: POST /api/verifikasi/{kode}/setujui (tanpa isian).
// Pengajuan dari tabel Verifikator N pindah ke Daftar Komite. Hanya verifikator yang mengambil pengajuan itu.
func (h *Handler) SetujuiVerifikasi(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, halamanVerifikasi) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Daftar Verifikasi"})
		return
	}
	if !auth.PunyaAksi(u, auth.AksiSetujuiVerifikasi) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Akun Anda tidak punya izin menyetujui pengajuan"})
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	if !kodeBerkasValid.MatchString(kode) {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Kode pengajuan tidak valid"})
		return
	}
	pemegang, err := h.daftarVerifikator()
	if err != nil {
		writeErr(w, err)
		return
	}
	tahap := nomorVerifikator(pemegang, u.Username)
	if tahap == "" {
		// Kelola penuh tidak punya tabel sendiri: Setujui memakai tabel tempat pengajuan itu berada.
		if !auth.CanManage(u) {
			auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Akun Anda belum termasuk Verifikator 1, 2, atau 3"})
			return
		}
		tahap = tahapSemuaVerifikator
	}
	catatan, ok := bacaCatatan(w, r) // catatan wajib (Mich, 2026-12-21)
	if !ok {
		return
	}
	setujui, ok := h.store.(setujuiVerifikasi)
	if !ok {
		writeErr(w, errors.New("penyimpanan belum mendukung Daftar Verifikasi"))
		return
	}
	if err := setujui.SetujuiVerifikasi(kode, tahap, time.Now()); err != nil {
		writeErr(w, err)
		return
	}
	if err := catatRiwayat(h.store, kode, "verifikasi", "setujui", namaPelaku(u), catatan); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]string{"komite": "ya"})
}

// PindahVerifikator (Store di memori): mengisi verifikator pengajuan bila belum diambil.
func (s *Store) PindahVerifikator(kode, tahap, nama string, pada time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find("pengajuan", kode)
	if i < 0 {
		return ErrNotFound
	}
	baris := s.data["pengajuan"][i]
	if v, _ := baris["verifikator"].(string); v != "" {
		return ConflictError("Pengajuan ini sudah ada di Verifikator " + v)
	}
	baris["verifikator"] = tahap
	baris["verifikator_nama"] = nama
	baris["verifikator_diambil_pada"] = pada.Format(time.RFC3339)
	return nil
}

// PindahVerifikator (PostgreSQL): mengunci baris pengajuan lalu mengisi verifikator bila masih kosong.
func (p *PGStore) PindahVerifikator(kode, tahap, nama string, pada time.Time) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var sudah string
		err := tx.QueryRow(ctx, `SELECT verifikator FROM pengajuan WHERE kode = $1 FOR UPDATE`, kode).Scan(&sudah)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if sudah != "" {
			return ConflictError("Pengajuan ini sudah ada di Verifikator " + sudah)
		}
		_, err = tx.Exec(ctx, `UPDATE pengajuan SET verifikator = $2, verifikator_diambil_pada = $3, verifikator_nama = $4 WHERE kode = $1`,
			kode, tahap, pada, nama)
		return err
	})
}

// SetujuiVerifikasi (Store di memori): memasukkan pengajuan ke Daftar Komite bila diambil verifikator ini dan belum masuk Komite.
func (s *Store) SetujuiVerifikasi(kode, tahap string, pada time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find("pengajuan", kode)
	if i < 0 {
		return ErrNotFound
	}
	baris := s.data["pengajuan"][i]
	if _, sudah := baris["komite_masuk_pada"]; sudah {
		return ConflictError("Pengajuan ini sudah masuk Daftar Komite")
	}
	if v, _ := baris["verifikator"].(string); tahap == tahapSemuaVerifikator {
		if v == "" {
			return ConflictError("Pengajuan ini belum ada di tabel Verifikator")
		}
	} else if v != tahap {
		return ConflictError("Pengajuan ini tidak ada di tabel Verifikator Anda")
	}
	baris["komite_masuk_pada"] = pada.Format(time.RFC3339)
	return nil
}

// SetujuiVerifikasi (PostgreSQL): mengunci baris lalu mengisi komite_masuk_pada bila verifikator cocok dan belum di Komite.
func (p *PGStore) SetujuiVerifikasi(kode, tahap string, pada time.Time) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var v string
		var sudah bool
		err := tx.QueryRow(ctx, `SELECT verifikator, komite_masuk_pada IS NOT NULL FROM pengajuan WHERE kode = $1 FOR UPDATE`, kode).
			Scan(&v, &sudah)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if sudah {
			return ConflictError("Pengajuan ini sudah masuk Daftar Komite")
		}
		if tahap == tahapSemuaVerifikator {
			if v == "" {
				return ConflictError("Pengajuan ini belum ada di tabel Verifikator")
			}
		} else if v != tahap {
			return ConflictError("Pengajuan ini tidak ada di tabel Verifikator Anda")
		}
		_, err = tx.Exec(ctx, `UPDATE pengajuan SET komite_masuk_pada = $2 WHERE kode = $1`, kode, pada)
		return err
	})
}
