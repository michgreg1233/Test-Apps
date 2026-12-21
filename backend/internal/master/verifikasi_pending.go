package master

import (
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/db"
)

// Pending Verifikasi (Mich, 2026-12-21): pengajuan yang ditolak di Verifikasi atau di Komite.
// Kembalikan membawa pengajuan kembali ke tabel verifikator yang mengambilnya (bukan ke Komite, bukan ke antrian).
// Pengajuan ditolak Komite juga kembali ke verifikator yang sama, lalu komite_masuk_pada dikosongkan.
// Hak sama dengan Setujui: izin Setujui dan hanya pemilik tabel (atau Kelola penuh). Catatan wajib (catatan.go).

const halamanPending = "pelayanan/pending-verifikasi"

// kembalikanPending: penyimpanan yang bisa mengembalikan pengajuan ditolak ke tabel verifikator.
type kembalikanPending interface {
	KembalikanPending(kode, tahap string) error
}

// KembalikanPending: POST /api/pending/{kode}/kembalikan (isian: catatan).
func (h *Handler) KembalikanPending(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !(auth.CanView(u, halamanPending) || auth.CanView(u, halamanVerifikasi)) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Pending Verifikasi"})
		return
	}
	if !auth.PunyaAksi(u, auth.AksiSetujuiVerifikasi) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Akun Anda tidak punya izin mengembalikan pengajuan"})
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
	kembali, ok := h.store.(kembalikanPending)
	if !ok {
		writeErr(w, errors.New("penyimpanan belum mendukung Pending Verifikasi"))
		return
	}
	if err := kembali.KembalikanPending(kode, tahap); err != nil {
		writeErr(w, err)
		return
	}
	if err := catatRiwayat(h.store, kode, "pending", "kembalikan", namaPelaku(u), catatan); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// KembalikanPending (Store di memori): hapus tanda ditolak dan kembalikan ke tabel verifikator yang sama.
func (s *Store) KembalikanPending(kode, tahap string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find("pengajuan", kode)
	if i < 0 {
		return ErrNotFound
	}
	baris := s.data["pengajuan"][i]
	if teksBaris(baris, "ditolak_tahap") == "" {
		return ConflictError("Pengajuan ini tidak ada di Pending Verifikasi")
	}
	if err := cocokTahapVerifikator(teksBaris(baris, "verifikator"), tahap); err != nil {
		return err
	}
	delete(baris, "komite_masuk_pada")
	delete(baris, "ditolak_pada")
	baris["komite_status"] = ""
	baris["ditolak_tahap"] = ""
	baris["ditolak_oleh"] = ""
	baris["ditolak_catatan"] = ""
	return nil
}

// KembalikanPending (PostgreSQL): mengunci baris, lalu menghapus tanda ditolak dan komite_masuk_pada.
func (p *PGStore) KembalikanPending(kode, tahap string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var v, ditolak string
		err := tx.QueryRow(ctx, `SELECT verifikator, ditolak_tahap FROM pengajuan WHERE kode = $1 FOR UPDATE`, kode).Scan(&v, &ditolak)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if ditolak == "" {
			return ConflictError("Pengajuan ini tidak ada di Pending Verifikasi")
		}
		if err := cocokTahapVerifikator(v, tahap); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE pengajuan SET komite_masuk_pada = NULL, komite_status = '', ditolak_tahap = '', ditolak_pada = NULL, ditolak_oleh = '', ditolak_catatan = '' WHERE kode = $1`, kode)
		return err
	})
}
