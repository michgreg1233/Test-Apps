package master

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/db"
)

// Daftar Komite (Operasional, Mich 2026-12-19).
// Revisi: pengajuan kembali ke tabel verifikator yang mengambilnya (komite_masuk_pada dikosongkan).
// Tolak (Mich 2026-12-21): pengajuan keluar dari Daftar Komite dan masuk Pending Verifikasi (ditolak_tahap = komite).
// Setujui di Komite (Mich, 2026-12-21): komite_status = "Disetujui". Butuh izin per user "komite-setujui" (PunyaAksi).
// Revisi, Tolak, dan Setujui wajib membawa catatan (catatan.go).

const halamanKomite = "operasional/daftar-komite"

// statusTaskMenungguApproval: status task setelah Komite menyetujui. Pengajuan pindah ke Daftar Approval (Mich, 2026-12-21).
// Teks ini belum ada di kode lain sebelumnya; Mich yang menentukannya.
const statusTaskMenungguApproval = "Menunggu Approval"

// setujuiKomite: penyimpanan yang bisa menyetujui pengajuan di Daftar Komite.
type setujuiKomite interface {
	SetujuiKomite(kode, catatan, pelaku string) error
}

// SetujuiKomite: POST /api/komite/{kode}/setujui (isian: catatan).
func (h *Handler) SetujuiKomite(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, halamanKomite) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Daftar Komite"})
		return
	}
	if !auth.PunyaAksi(u, auth.AksiSetujuiKomite) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Akun Anda tidak punya izin menyetujui di Daftar Komite"})
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	if !kodeBerkasValid.MatchString(kode) {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Kode pengajuan tidak valid"})
		return
	}
	catatan, ok := bacaCatatan(w, r)
	if !ok {
		return
	}
	a, ok := h.store.(setujuiKomite)
	if !ok {
		writeErr(w, errors.New("penyimpanan belum mendukung Daftar Komite"))
		return
	}
	if err := a.SetujuiKomite(kode, catatan, namaPelaku(u)); err != nil {
		writeErr(w, err)
		return
	}
	if err := catatRiwayat(h.store, kode, "komite", "setujui", namaPelaku(u), catatan); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// SetujuiKomite (Store di memori): menandai pengajuan di Daftar Komite sebagai Disetujui.
func (s *Store) SetujuiKomite(kode, catatan, pelaku string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find("pengajuan", kode)
	if i < 0 {
		return ErrNotFound
	}
	baris := s.data["pengajuan"][i]
	if _, ada := baris["komite_masuk_pada"]; !ada {
		return ConflictError("Pengajuan ini belum masuk Daftar Komite")
	}
	if teksBaris(baris, "ditolak_tahap") != "" {
		return ConflictError("Pengajuan ini sudah ditolak")
	}
	if teksBaris(baris, "komite_status") == komiteDisetujui {
		return ConflictError("Pengajuan ini sudah disetujui Komite")
	}
	baris["komite_status"] = komiteDisetujui
	baris["status_task"] = statusTaskMenungguApproval
	return nil
}

// SetujuiKomite (PostgreSQL): mengunci baris lalu mengisi komite_status = Disetujui.
func (p *PGStore) SetujuiKomite(kode, catatan, pelaku string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var sudah bool
		var ditolak, status string
		err := tx.QueryRow(ctx, `SELECT komite_masuk_pada IS NOT NULL, ditolak_tahap, COALESCE(komite_status, '') FROM pengajuan WHERE kode = $1 FOR UPDATE`, kode).
			Scan(&sudah, &ditolak, &status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if !sudah {
			return ConflictError("Pengajuan ini belum masuk Daftar Komite")
		}
		if ditolak != "" {
			return ConflictError("Pengajuan ini sudah ditolak")
		}
		if status == komiteDisetujui {
			return ConflictError("Pengajuan ini sudah disetujui Komite")
		}
		_, err = tx.Exec(ctx, `UPDATE pengajuan SET komite_status = $2, status_task = $3 WHERE kode = $1`, kode, komiteDisetujui, statusTaskMenungguApproval)
		return err
	})
}

// aksiKomite: penyimpanan yang bisa mengembalikan (Revisi) dan menolak (Tolak) pengajuan di Daftar Komite.
type aksiKomite interface {
	RevisiKomite(kode, catatan, pelaku string) error
	TolakKomite(kode, catatan, pelaku string) error
}

// RevisiKomite: POST /api/komite/{kode}/revisi (isian: catatan).
func (h *Handler) RevisiKomite(w http.ResponseWriter, r *http.Request) {
	h.aksiKomiteUmum(w, r, "revisi", func(a aksiKomite, kode, catatan, pelaku string) error {
		return a.RevisiKomite(kode, catatan, pelaku)
	})
}

// TolakKomite: POST /api/komite/{kode}/tolak (isian: catatan).
func (h *Handler) TolakKomite(w http.ResponseWriter, r *http.Request) {
	h.aksiKomiteUmum(w, r, "tolak", func(a aksiKomite, kode, catatan, pelaku string) error {
		return a.TolakKomite(kode, catatan, pelaku)
	})
}

// aksiKomiteUmum memeriksa akses, kode pengajuan, catatan, dan penyimpanan, lalu menjalankan aksi.
func (h *Handler) aksiKomiteUmum(w http.ResponseWriter, r *http.Request, aksi string, jalankan func(aksiKomite, string, string, string) error) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, halamanKomite) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Daftar Komite"})
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	if !kodeBerkasValid.MatchString(kode) {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Kode pengajuan tidak valid"})
		return
	}
	catatan, ok := bacaCatatan(w, r)
	if !ok {
		return
	}
	a, ok := h.store.(aksiKomite)
	if !ok {
		writeErr(w, errors.New("penyimpanan belum mendukung Daftar Komite"))
		return
	}
	if err := jalankan(a, kode, catatan, namaPelaku(u)); err != nil {
		writeErr(w, err)
		return
	}
	if err := catatRiwayat(h.store, kode, "komite", aksi, namaPelaku(u), catatan); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// RevisiKomite (Store di memori): mengosongkan komite_masuk_pada agar pengajuan kembali ke verifikator.
func (s *Store) RevisiKomite(kode, catatan, pelaku string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find("pengajuan", kode)
	if i < 0 {
		return ErrNotFound
	}
	baris := s.data["pengajuan"][i]
	if _, ada := baris["komite_masuk_pada"]; !ada {
		return ConflictError("Pengajuan ini belum masuk Daftar Komite")
	}
	delete(baris, "komite_masuk_pada")
	baris["komite_status"] = ""
	return nil
}

// TolakKomite (Store di memori): pengajuan keluar dari Daftar Komite dan masuk Pending Verifikasi.
func (s *Store) TolakKomite(kode, catatan, pelaku string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find("pengajuan", kode)
	if i < 0 {
		return ErrNotFound
	}
	baris := s.data["pengajuan"][i]
	if _, ada := baris["komite_masuk_pada"]; !ada {
		return ConflictError("Pengajuan ini belum masuk Daftar Komite")
	}
	if v := teksBaris(baris, "ditolak_tahap"); v != "" {
		return ConflictError("Pengajuan ini sudah ditolak")
	}
	baris["komite_status"] = "Ditolak"
	baris["ditolak_tahap"] = "komite"
	baris["ditolak_pada"] = time.Now().Format(time.RFC3339)
	baris["ditolak_oleh"] = pelaku
	baris["ditolak_catatan"] = catatan
	return nil
}

// RevisiKomite (PostgreSQL): mengosongkan komite_masuk_pada agar pengajuan kembali ke verifikator.
func (p *PGStore) RevisiKomite(kode, catatan, pelaku string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var sudah bool
		err := tx.QueryRow(ctx, `SELECT komite_masuk_pada IS NOT NULL FROM pengajuan WHERE kode = $1 FOR UPDATE`, kode).Scan(&sudah)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if !sudah {
			return ConflictError("Pengajuan ini belum masuk Daftar Komite")
		}
		_, err = tx.Exec(ctx, `UPDATE pengajuan SET komite_masuk_pada = NULL, komite_status = '' WHERE kode = $1`, kode)
		return err
	})
}

// TolakKomite (PostgreSQL): pengajuan keluar dari Daftar Komite dan masuk Pending Verifikasi.
func (p *PGStore) TolakKomite(kode, catatan, pelaku string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var sudah bool
		var ditolak string
		err := tx.QueryRow(ctx, `SELECT komite_masuk_pada IS NOT NULL, ditolak_tahap FROM pengajuan WHERE kode = $1 FOR UPDATE`, kode).
			Scan(&sudah, &ditolak)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if !sudah {
			return ConflictError("Pengajuan ini belum masuk Daftar Komite")
		}
		if ditolak != "" {
			return ConflictError("Pengajuan ini sudah ditolak")
		}
		_, err = tx.Exec(ctx, `UPDATE pengajuan SET komite_status = 'Ditolak', ditolak_tahap = 'komite', ditolak_pada = $2, ditolak_oleh = $3, ditolak_catatan = $4 WHERE kode = $1`,
			kode, time.Now(), pelaku, catatan)
		return err
	})
}
