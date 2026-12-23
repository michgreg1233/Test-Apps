package master

import (
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/db"
)

// Riwayat tahap (Mich, 2026-12-21): satu tabel riwayat_tahap untuk semua tahap pengajuan.
// Tahap: pelengkapan, verifikasi, komite, pending. Aksi: approve, setujui, tolak, revisi, kembalikan.
// Setiap aksi yang berhasil menambah satu entri (pelaku, waktu, catatan). Dibuka dari tombol Riwayat.
// Riwayat SLIK lama (task_riwayat pada pengajuan) tetap dipakai dan tidak dipindah ke sini.

// riwayatTahap: penyimpanan yang mencatat dan membaca riwayat tahap.
type riwayatTahap interface {
	CatatRiwayat(kode, tahap, aksi, pelaku, catatan string, pada time.Time) error
	DaftarRiwayat(kode string) ([]Row, error)
}

// catatRiwayat menambah entri riwayat setelah aksi berhasil.
func catatRiwayat(st any, kode, tahap, aksi, pelaku, catatan string) error {
	r, ok := st.(riwayatTahap)
	if !ok {
		return errors.New("penyimpanan belum mendukung riwayat tahap")
	}
	return r.CatatRiwayat(kode, tahap, aksi, pelaku, catatan, time.Now())
}

// RiwayatPengajuan: GET /api/riwayat/{kode} → {"riwayat": [...]} urut waktu.
func (h *Handler) RiwayatPengajuan(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !(auth.CanView(u, halamanVerifikasi) || auth.CanView(u, halamanKomite) || auth.CanView(u, halamanPelengkapan) || auth.CanView(u, pages["pengajuan"])) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke riwayat pengajuan"})
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	if !kodeBerkasValid.MatchString(kode) {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Kode pengajuan tidak valid"})
		return
	}
	st, ok := h.store.(riwayatTahap)
	if !ok {
		writeErr(w, errors.New("penyimpanan belum mendukung riwayat tahap"))
		return
	}
	rows, err := st.DaftarRiwayat(kode)
	if err != nil {
		writeErr(w, err)
		return
	}
	if rows == nil {
		rows = []Row{}
	}
	// Kolom Oleh tampil sebagai "Nama - Role" (Mich, 2026-12-22), dibaca dari data user saat ini.
	for _, row := range rows {
		row["pelaku"] = h.labelPelaku(teksBaris(row, "pelaku"))
	}
	// Terbaru di atas (Mich, 2026-12-21). Isi entri tidak diubah, hanya urutannya.
	sort.SliceStable(rows, func(i, j int) bool { return waktuRiwayat(rows[i]).After(waktuRiwayat(rows[j])) })
	auth.WriteJSON(w, http.StatusOK, map[string]any{"riwayat": rows})
}

// labelPelaku: "Nama - Role" untuk user yang masih ada. Kosong: "Sistem". Tidak ditemukan: teks asli (username atau kode lama).
// Role memakai nama di Daftar Role (roles.go, field Nama). Tidak ada perubahan skema: data lama ikut terbaca.
func (h *Handler) labelPelaku(pelaku string) string {
	if strings.TrimSpace(pelaku) == "" {
		return "Sistem"
	}
	u, err := h.users.Get(pelaku)
	if err != nil {
		return pelaku
	}
	nama := u.Name
	if strings.TrimSpace(nama) == "" {
		nama = u.Username
	}
	role := u.Role
	if r, ok := auth.RoleByKode(u.Role); ok && r.Nama != "" {
		role = r.Nama
	}
	return nama + " - " + role
}

// waktuRiwayat membaca kolom pada, baik berupa waktu dari PostgreSQL maupun teks RFC3339 dari memori.
func waktuRiwayat(r Row) time.Time {
	switch v := r["pada"].(type) {
	case time.Time:
		return v
	case string:
		if t, err := time.Parse(time.RFC3339Nano, v); err == nil {
			return t
		}
	}
	return time.Time{}
}

// CatatRiwayat (Store di memori): riwayat disimpan di memori bersama data lain.
func (s *Store) CatatRiwayat(kode, tahap, aksi, pelaku, catatan string, pada time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.find("pengajuan", kode) < 0 {
		return ErrNotFound
	}
	if s.riwayat == nil {
		s.riwayat = map[string][]Row{}
	}
	s.riwayat[kode] = append(s.riwayat[kode], Row{
		"tahap": tahap, "aksi": aksi, "pelaku": pelaku, "catatan": catatan, "pada": pada.Format(time.RFC3339),
	})
	return nil
}

// DaftarRiwayat (Store di memori): entri riwayat satu pengajuan, urut waktu masuk.
func (s *Store) DaftarRiwayat(kode string) ([]Row, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneRows(s.riwayat[kode]), nil
}

// CatatRiwayat (PostgreSQL): menambah satu baris ke riwayat_tahap.
func (p *PGStore) CatatRiwayat(kode, tahap, aksi, pelaku, catatan string, pada time.Time) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	_, err := p.pool.Exec(ctx,
		`INSERT INTO riwayat_tahap (pengajuan_kode, tahap, aksi, pelaku, catatan, pada) VALUES ($1, $2, $3, $4, $5, $6)`,
		kode, tahap, aksi, pelaku, catatan, pada)
	return err
}

// DaftarRiwayat (PostgreSQL): riwayat satu pengajuan, urut waktu.
func (p *PGStore) DaftarRiwayat(kode string) ([]Row, error) {
	ctx, cancel := db.Ctx()
	defer cancel()
	rows, err := p.pool.Query(ctx,
		`SELECT tahap, aksi, pelaku, catatan, pada FROM riwayat_tahap WHERE pengajuan_kode = $1 ORDER BY pada, id`, kode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Row{}
	for rows.Next() {
		var tahap, aksi, pelaku, catatan string
		var pada time.Time
		if err := rows.Scan(&tahap, &aksi, &pelaku, &catatan, &pada); err != nil {
			return nil, err
		}
		out = append(out, Row{"tahap": tahap, "aksi": aksi, "pelaku": pelaku, "catatan": catatan, "pada": pada.Format(time.RFC3339)})
	}
	return out, rows.Err()
}
