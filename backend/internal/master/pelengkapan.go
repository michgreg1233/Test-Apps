package master

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/db"
)

// Pelengkapan Data / Berkas (Pelayanan, Mich 2026-12-19).
// Pengajuan parkir di sini sampai di-Approve. Approve sekali langsung mengirim pengajuan
// ke Daftar SLIK dan Daftar Verifikasi, dan menghentikan waktu Bisnis.

const halamanPelengkapan = "pelayanan/pelengkapan-data-berkas"

// aksiPelengkapan: penyimpanan yang bisa menandai pengajuan sudah lengkap.
type aksiPelengkapan interface {
	ApprovePelengkapan(kode string, pada time.Time) error
}

// DaftarPelengkapan: GET /api/pelengkapan → {"pelengkapan": [...]} (pengajuan yang belum di-Approve).
func (h *Handler) DaftarPelengkapan(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, halamanPelengkapan) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Pelengkapan Data / Berkas"})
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
	namaUnit := map[string]string{}
	for _, x := range units {
		namaUnit[fmt.Sprint(x["kode"])] = fmt.Sprint(x["nama"])
	}
	kini := time.Now()
	out := []map[string]any{}
	for _, baris := range rows {
		if _, lengkap := baris["lengkap_pada"]; lengkap {
			continue
		}
		out = append(out, barisVerifikasi(baris, namaUnit, kini))
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{"pelengkapan": out})
}

// ApprovePelengkapan: POST /api/pelengkapan/{kode}/approve (tanpa isian).
func (h *Handler) ApprovePelengkapan(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, halamanPelengkapan) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Pelengkapan Data / Berkas"})
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	if !kodeBerkasValid.MatchString(kode) {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Kode pengajuan tidak valid"})
		return
	}
	catatan, ok := bacaCatatan(w, r) // catatan wajib (Mich, 2026-12-21)
	if !ok {
		return
	}
	a, ok := h.store.(aksiPelengkapan)
	if !ok {
		writeErr(w, errors.New("penyimpanan belum mendukung Pelengkapan Data / Berkas"))
		return
	}
	if err := a.ApprovePelengkapan(kode, time.Now()); err != nil {
		writeErr(w, err)
		return
	}
	if err := catatRiwayat(h.store, kode, "pelengkapan", "approve", namaPelaku(u), catatan); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ApprovePelengkapan (Store di memori): mengisi lengkap_pada bila belum.
func (s *Store) ApprovePelengkapan(kode string, pada time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find("pengajuan", kode)
	if i < 0 {
		return ErrNotFound
	}
	baris := s.data["pengajuan"][i]
	if _, sudah := baris["lengkap_pada"]; sudah {
		return ConflictError("Pengajuan ini sudah di-Approve")
	}
	baris["lengkap_pada"] = pada.Format(time.RFC3339)
	return nil
}

// ApprovePelengkapan (PostgreSQL): mengunci baris lalu mengisi lengkap_pada bila masih kosong.
func (p *PGStore) ApprovePelengkapan(kode string, pada time.Time) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var sudah bool
		err := tx.QueryRow(ctx, `SELECT lengkap_pada IS NOT NULL FROM pengajuan WHERE kode = $1 FOR UPDATE`, kode).Scan(&sudah)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if sudah {
			return ConflictError("Pengajuan ini sudah di-Approve")
		}
		_, err = tx.Exec(ctx, `UPDATE pengajuan SET lengkap_pada = $2 WHERE kode = $1`, kode, pada)
		return err
	})
}
