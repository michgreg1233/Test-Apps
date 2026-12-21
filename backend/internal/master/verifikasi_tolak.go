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

// Tolak di tabel Verifikator (Mich, 2026-12-21): pengajuan keluar dari tabel Verifikator dan masuk Pending Verifikasi
// (ditolak_tahap = verifikasi). Verifikator tetap tersimpan, jadi Kembalikan nanti membawa pengajuan ke tabel yang sama.
// Hak sama dengan Setujui: izin Setujui dan hanya pemilik tabel (atau Kelola penuh). Catatan wajib (catatan.go).

// tolakVerifikasi: penyimpanan yang bisa menolak pengajuan di tabel Verifikator.
type tolakVerifikasi interface {
	TolakVerifikasi(kode, tahap, catatan, pelaku string, pada time.Time) error
}

// TolakVerifikasi: POST /api/verifikasi/{kode}/tolak (isian: catatan).
func (h *Handler) TolakVerifikasi(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, halamanVerifikasi) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Daftar Verifikasi"})
		return
	}
	if !auth.PunyaAksi(u, auth.AksiSetujuiVerifikasi) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Akun Anda tidak punya izin menolak pengajuan"})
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
	pemegang, err := h.daftarVerifikator()
	if err != nil {
		writeErr(w, err)
		return
	}
	tahap := nomorVerifikator(pemegang, u.Username)
	if tahap == "" {
		if !auth.CanManage(u) {
			auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Akun Anda belum termasuk Verifikator 1, 2, atau 3"})
			return
		}
		tahap = tahapSemuaVerifikator
	}
	tolak, ok := h.store.(tolakVerifikasi)
	if !ok {
		writeErr(w, errors.New("penyimpanan belum mendukung Daftar Verifikasi"))
		return
	}
	if err := tolak.TolakVerifikasi(kode, tahap, catatan, namaPelaku(u), time.Now()); err != nil {
		writeErr(w, err)
		return
	}
	if err := catatRiwayat(h.store, kode, "verifikasi", "tolak", namaPelaku(u), catatan); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// cocokTahapVerifikator: pengajuan harus ada di tabel tahap (atau tahapSemuaVerifikator untuk Kelola penuh).
func cocokTahapVerifikator(v, tahap string) error {
	if tahap == tahapSemuaVerifikator {
		if v == "" {
			return ConflictError("Pengajuan ini belum ada di tabel Verifikator")
		}
		return nil
	}
	if v != tahap {
		return ConflictError("Pengajuan ini tidak ada di tabel Verifikator Anda")
	}
	return nil
}

// TolakVerifikasi (Store di memori): pengajuan masuk Pending Verifikasi bila belum masuk Komite dan belum ditolak.
func (s *Store) TolakVerifikasi(kode, tahap, catatan, pelaku string, pada time.Time) error {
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
	if teksBaris(baris, "ditolak_tahap") != "" {
		return ConflictError("Pengajuan ini sudah ditolak")
	}
	if err := cocokTahapVerifikator(teksBaris(baris, "verifikator"), tahap); err != nil {
		return err
	}
	baris["ditolak_tahap"] = "verifikasi"
	baris["ditolak_pada"] = pada.Format(time.RFC3339)
	baris["ditolak_oleh"] = pelaku
	baris["ditolak_catatan"] = catatan
	return nil
}

// TolakVerifikasi (PostgreSQL): mengunci baris lalu mengisi data penolakan bila verifikator cocok.
func (p *PGStore) TolakVerifikasi(kode, tahap, catatan, pelaku string, pada time.Time) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var v, ditolak string
		var sudah bool
		err := tx.QueryRow(ctx, `SELECT verifikator, komite_masuk_pada IS NOT NULL, ditolak_tahap FROM pengajuan WHERE kode = $1 FOR UPDATE`, kode).
			Scan(&v, &sudah, &ditolak)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if sudah {
			return ConflictError("Pengajuan ini sudah masuk Daftar Komite")
		}
		if ditolak != "" {
			return ConflictError("Pengajuan ini sudah ditolak")
		}
		if err := cocokTahapVerifikator(v, tahap); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE pengajuan SET ditolak_tahap = 'verifikasi', ditolak_pada = $2, ditolak_oleh = $3, ditolak_catatan = $4 WHERE kode = $1`,
			kode, pada, pelaku, catatan)
		return err
	})
}
