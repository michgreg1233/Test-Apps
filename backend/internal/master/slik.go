package master

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/db"
)

// Pengecekan SLIK (Daftar SLIK), tahap 1. Hasil hanya Pass atau Reject.
// Pass: pengajuan masuk approval bank dan menunggu komite koperasi selesai.
// Reject: pengajuan menunggu keputusan Direvisi atau Dihapus di Daftar Pengajuan (Mich yang memilih).
// Cara komite ditandai selesai belum ditentukan, jadi belum ada aksinya di sini.

// HasilSlik: isian hasil pemeriksaan SLIK dari halaman Daftar SLIK.
type HasilSlik struct {
	Status     string
	Keterangan string
	Pemeriksa  string
	Pada       time.Time
}

// PerubahanSlik: kolom pengajuan yang berubah saat hasil SLIK disimpan.
type PerubahanSlik struct {
	StatusSlik     string
	KeteranganSlik string
	Pemeriksa      string
	FileHasilSlik  string
	Pada           time.Time
	TaskAktif      string
	StatusTask     string
	// TanggalTaskMasuk: nil bila belum ada task aktif (Reject).
	TanggalTaskMasuk *time.Time
}

// RiwayatTask: satu baris tabel pengajuan_task.
type RiwayatTask struct {
	Action      string
	Name        string
	Status      string
	Note        string
	Pemeriksa   string
	EnteredAt   time.Time
	CompletedAt *time.Time
}

// rencanaSlik menghitung perubahan pengajuan dan riwayat task dari hasil SLIK. Tidak menyentuh database.
func rencanaSlik(h HasilSlik, fileHasil string) (PerubahanSlik, []RiwayatTask, error) {
	status := strings.TrimSpace(h.Status)
	keterangan := strings.TrimSpace(h.Keterangan)
	if status != "Pass" && status != "Reject" {
		return PerubahanSlik{}, nil, InputError("Status SLIK harus Pass atau Reject")
	}
	if keterangan == "" {
		return PerubahanSlik{}, nil, InputError("Keterangan SLIK wajib diisi")
	}
	pada := h.Pada
	selesai := pada
	ubahan := PerubahanSlik{
		StatusSlik: status, KeteranganSlik: keterangan, Pemeriksa: h.Pemeriksa,
		FileHasilSlik: fileHasil, Pada: pada,
	}
	riwayat := []RiwayatTask{{
		Action: "slik", Name: "Pengecekan SLIK", Status: status, Note: keterangan,
		Pemeriksa: h.Pemeriksa, EnteredAt: pada, CompletedAt: &selesai,
	}}
	if status == "Pass" {
		masuk := pada
		ubahan.TaskAktif = "approval.bank"
		ubahan.StatusTask = "Menunggu komite"
		ubahan.TanggalTaskMasuk = &masuk
		riwayat = append(riwayat, RiwayatTask{
			Action: "approval.bank", Name: "Approval Bank", Status: "Menunggu komite", EnteredAt: pada,
		})
	} else {
		ubahan.StatusTask = "Menunggu keputusan"
	}
	return ubahan, riwayat, nil
}

// bolehDaftarSlik: role bank (Daftar SLIK) dan role pelayanan (Pengajuan) boleh melihat dan menyimpan hasil SLIK.
func bolehDaftarSlik(u auth.User) bool {
	return auth.CanView(u, halamanDaftarSlik) || auth.CanView(u, pages["pengajuan"])
}

// DaftarSlik: GET /api/slik/pengajuan → pengajuan yang belum punya hasil SLIK.
func (h *Handler) DaftarSlik(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !bolehDaftarSlik(u) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Daftar SLIK"})
		return
	}
	rows, err := h.store.List("pengajuan")
	if err != nil {
		writeErr(w, err)
		return
	}
	riwayat, err := h.store.RiwayatTaskSemua()
	if err != nil {
		writeErr(w, err)
		return
	}
	units, err := h.store.List("unit-pelayanan")
	if err != nil {
		writeErr(w, err)
		return
	}
	namaUnit := map[string]string{}
	for _, u := range units {
		namaUnit[fmt.Sprint(u["kode"])] = fmt.Sprint(u["nama"])
	}
	out := []map[string]any{}
	for _, baris := range rows {
		kode := fmt.Sprint(baris["kode"])
		if s, _ := baris["status_slik"].(string); s != "" {
			continue // sudah ada hasil SLIK: tidak lagi ditampilkan di Daftar SLIK
		}
		if _, lengkap := baris["lengkap_pada"]; !lengkap {
			continue // masih di Pelengkapan Data / Berkas: belum masuk Daftar SLIK
		}
		out = append(out, barisDaftarSlik(baris, riwayat[kode], namaUnit))
	}
	auth.WriteJSON(w, http.StatusOK, out)
}

// barisDaftarSlik menyusun satu baris daftar SLIK. Kolom yang belum punya datanya dikirim kosong (nil).
// Unit pelayanan ditampilkan namanya; bila nama tidak ditemukan, kode dipakai apa adanya.
func barisDaftarSlik(baris Row, rt []RiwayatTask, namaUnit map[string]string) map[string]any {
	unit := baris["unit_pelayanan"]
	if kode, ok := unit.(string); ok {
		if nama, ada := namaUnit[kode]; ada {
			unit = nama
		}
	}
	statusSlik, _ := baris["status_slik"].(string)
	alur := []map[string]any{}
	for _, t := range rt {
		alur = append(alur, map[string]any{
			"nama": t.Name, "status": t.Status, "catatan": t.Note, "pemeriksa": t.Pemeriksa,
			"masuk": t.EnteredAt.Format(time.RFC3339), "selesai": waktuJadiNil(t.CompletedAt),
		})
	}
	alurTerakhir := ""
	if n := len(rt); n > 0 {
		alurTerakhir = rt[n-1].Name
	}
	return map[string]any{
		"kode":                    baris["kode"],
		"nopen":                   baris["nopen"],
		"nama_pensiunan":          baris["nama_pensiunan"],
		"nama_ktp":                baris["nama_ktp"],
		"unit_pelayanan":          unit,
		"created_at":              baris["created_at"],
		"tanggal_akad":            baris["tanggal_akad"],
		"bank":                    baris["bank"],
		"tanggal_input":           baris["tanggal_input"],
		"plafon":                  baris["plafon"],
		"produk_dipakai":          baris["produk_dipakai"],
		"status":                  baris["status"],
		"tenor":                   baris["tenor"],
		"status_task":             baris["status_task"],
		"status_flagging":         baris["status_flagging"],
		"tanggal_update_flagging": baris["tanggal_update_flagging"],
		"sudah_diperiksa":         statusSlik != "",
		"status_slik":             statusSlik,
		"alur_terakhir":           alurTerakhir,
		"riwayat_task":            alur,
	}
}

// RiwayatTaskSemua (Store di memori): riwayat task per kode pengajuan, urut waktu masuk.
func (s *Store) RiwayatTaskSemua() (map[string][]RiwayatTask, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := map[string][]RiwayatTask{}
	for _, r := range s.data["pengajuan_task"] {
		kode := fmt.Sprint(r["pengajuan_kode"])
		masuk, _ := time.Parse(time.RFC3339, fmt.Sprint(r["entered_at"]))
		t := RiwayatTask{
			Action: fmt.Sprint(r["task_action"]), Name: fmt.Sprint(r["task_name"]), Status: fmt.Sprint(r["status"]),
			Note: fmt.Sprint(r["note"]), Pemeriksa: fmt.Sprint(r["pemeriksa"]), EnteredAt: masuk,
		}
		if v, ok := r["completed_at"].(string); ok {
			if selesai, err := time.Parse(time.RFC3339, v); err == nil {
				t.CompletedAt = &selesai
			}
		}
		out[kode] = append(out[kode], t)
	}
	return out, nil
}

// RiwayatTaskSemua (PostgreSQL): riwayat task semua pengajuan dalam satu kueri.
func (p *PGStore) RiwayatTaskSemua() (map[string][]RiwayatTask, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx, `SELECT pengajuan_kode, task_action, task_name, entered_at, completed_at,
		COALESCE(status, ''), COALESCE(note, ''), COALESCE(pemeriksa, '')
		FROM pengajuan_task ORDER BY entered_at, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]RiwayatTask{}
	for rows.Next() {
		var kode string
		var t RiwayatTask
		var selesai *time.Time
		if err := rows.Scan(&kode, &t.Action, &t.Name, &t.EnteredAt, &selesai, &t.Status, &t.Note, &t.Pemeriksa); err != nil {
			return nil, err
		}
		t.CompletedAt = selesai
		out[kode] = append(out[kode], t)
	}
	return out, rows.Err()
}

// SimpanSlik: PUT /api/slik/pengajuan/{kode} dengan {"status": "Pass|Reject", "keterangan": "..."}.
// File hasil SLIK (hasil_slik.pdf) harus sudah diunggah lewat endpoint berkas.
func (h *Handler) SimpanSlik(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !bolehDaftarSlik(u) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Daftar SLIK"})
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	if !kodeBerkasValid.MatchString(kode) {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Kode pengajuan tidak valid"})
		return
	}
	var in struct {
		Status     string `json:"status"`
		Keterangan string `json:"keterangan"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Data tidak valid"})
		return
	}
	// File hasil SLIK wajib untuk Pass. Untuk Reject tidak wajib (Mich, 2026-12-22); file lama tidak dihapus.
	fileHasil := ""
	if _, err := os.Stat(filepath.Join(folderBerkas(kode), "hasil_slik"+jenisBerkasList["hasil_slik"].ext)); err == nil {
		fileHasil = "hasil_slik" + jenisBerkasList["hasil_slik"].ext
	} else if strings.TrimSpace(in.Status) != "Reject" {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Unggah file hasil SLIK terlebih dahulu"})
		return
	}
	ubahan, riwayat, err := rencanaSlik(HasilSlik{Status: in.Status, Keterangan: in.Keterangan, Pemeriksa: u.Username, Pada: time.Now()}, fileHasil)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := h.store.SimpanSlik(kode, ubahan, riwayat); err != nil {
		writeErr(w, err)
		return
	}
	// Riwayat tahap (Mich, 2026-12-22): hasil SLIK Pass atau Reject masuk Riwayat pengajuan.
	if err := catatRiwayat(h.store, kode, "slik", strings.ToLower(ubahan.StatusSlik), namaPelaku(u), strings.TrimSpace(in.Keterangan)); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{
		"status_slik": ubahan.StatusSlik,
		"status_task": ubahan.StatusTask,
		"task_aktif":  ubahan.TaskAktif,
	})
}

// SimpanSlik (Store di memori): mengisi kolom SLIK pengajuan dan mencatat riwayat task.
// Pengajuan yang sudah punya hasil SLIK ditolak (ConflictError).
func (s *Store) SimpanSlik(kode string, ubahan PerubahanSlik, riwayat []RiwayatTask) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find("pengajuan", kode)
	if i < 0 {
		return ErrNotFound
	}
	baris := s.data["pengajuan"][i]
	if v, _ := baris["status_slik"].(string); v != "" {
		return ConflictError("SLIK untuk pengajuan ini sudah diperiksa")
	}
	baris["status_slik"] = ubahan.StatusSlik
	baris["keterangan_slik"] = ubahan.KeteranganSlik
	baris["slik_diperiksa_oleh"] = ubahan.Pemeriksa
	baris["slik_diperiksa_pada"] = ubahan.Pada.Format(time.RFC3339)
	baris["file_hasil_slik"] = ubahan.FileHasilSlik
	baris["status_task"] = ubahan.StatusTask
	if ubahan.TaskAktif != "" {
		baris["task_aktif"] = ubahan.TaskAktif
	}
	if ubahan.TanggalTaskMasuk != nil {
		baris["tanggal_task_masuk"] = ubahan.TanggalTaskMasuk.Format(time.RFC3339)
	}
	for _, rt := range riwayat {
		catatan := Row{
			"pengajuan_kode": kode, "task_action": rt.Action, "task_name": rt.Name,
			"entered_at": rt.EnteredAt.Format(time.RFC3339), "status": rt.Status,
			"note": rt.Note, "pemeriksa": rt.Pemeriksa,
		}
		if rt.CompletedAt != nil {
			catatan["completed_at"] = rt.CompletedAt.Format(time.RFC3339)
		}
		s.data["pengajuan_task"] = append(s.data["pengajuan_task"], catatan)
	}
	return nil
}

// SimpanSlik (PostgreSQL): kolom SLIK dan riwayat task dalam satu transaksi.
func (p *PGStore) SimpanSlik(kode string, ubahan PerubahanSlik, riwayat []RiwayatTask) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var sudah *string
		err := tx.QueryRow(ctx, `SELECT status_slik FROM pengajuan WHERE kode = $1 FOR UPDATE`, kode).Scan(&sudah)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if sudah != nil && *sudah != "" {
			return ConflictError("SLIK untuk pengajuan ini sudah diperiksa")
		}
		_, err = tx.Exec(ctx, `UPDATE pengajuan SET status_slik = $2, keterangan_slik = $3, slik_diperiksa_oleh = $4,
			slik_diperiksa_pada = $5, file_hasil_slik = $6, task_aktif = $7, status_task = $8, tanggal_task_masuk = $9
			WHERE kode = $1`,
			kode, ubahan.StatusSlik, ubahan.KeteranganSlik, ubahan.Pemeriksa, ubahan.Pada,
			ubahan.FileHasilSlik, kosongJadiNil(ubahan.TaskAktif), ubahan.StatusTask, waktuJadiNil(ubahan.TanggalTaskMasuk))
		if err != nil {
			return err
		}
		for _, rt := range riwayat {
			if _, err := tx.Exec(ctx, `INSERT INTO pengajuan_task
				(pengajuan_kode, task_action, task_name, entered_at, completed_at, status, note, pemeriksa)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
				kode, rt.Action, rt.Name, rt.EnteredAt, waktuJadiNil(rt.CompletedAt), rt.Status, rt.Note, rt.Pemeriksa); err != nil {
				return err
			}
		}
		return nil
	})
}

func kosongJadiNil(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func waktuJadiNil(t *time.Time) any {
	if t == nil {
		return nil
	}
	return *t
}
