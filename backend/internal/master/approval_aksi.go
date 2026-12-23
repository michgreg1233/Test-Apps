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

// Bank > Daftar Approval (Mich, 2026-12-21): keputusan bank atas pengajuan yang sudah disetujui Komite.
//   Setujui: pengajuan pindah ke Operasional > Checker Akad, Status Task "Menunggu Checker Akad".
//   Tolak:   pengajuan pindah ke Bank > Approval Ditolak (ditolak_tahap = approval).
// Keduanya wajib catatan, dan dicatat ke riwayat_tahap. Hak: akses menu pembiayaan/daftar-approval (tanpa izin baru).

const statusTaskMenungguCheckerAkad = "Menunggu Checker Akad"
const approvalSetujui = "Disetujui"
const approvalTolak = "Ditolak"
const halamanCheckerAkad = "operasional/checker-akad"

// aksiApproval: penyimpanan yang bisa mencatat keputusan bank di Daftar Approval.
type aksiApproval interface {
	SetujuiApproval(kode, catatan, pelaku string) error
	TolakApproval(kode, catatan, pelaku string) error
}

// SetujuiApproval: POST /api/approval/{kode}/setujui (isian: catatan).
func (h *Handler) SetujuiApproval(w http.ResponseWriter, r *http.Request) {
	h.aksiApprovalUmum(w, r, "setujui", func(a aksiApproval, kode, catatan, pelaku string) error {
		return a.SetujuiApproval(kode, catatan, pelaku)
	})
}

// TolakApproval: POST /api/approval/{kode}/tolak (isian: catatan).
func (h *Handler) TolakApproval(w http.ResponseWriter, r *http.Request) {
	h.aksiApprovalUmum(w, r, "tolak", func(a aksiApproval, kode, catatan, pelaku string) error {
		return a.TolakApproval(kode, catatan, pelaku)
	})
}

func (h *Handler) aksiApprovalUmum(w http.ResponseWriter, r *http.Request, aksi string, jalankan func(aksiApproval, string, string, string) error) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, halamanDaftarApproval) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Daftar Approval"})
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
	a, ok := h.store.(aksiApproval)
	if !ok {
		writeErr(w, errors.New("penyimpanan belum mendukung Daftar Approval"))
		return
	}
	if err := jalankan(a, kode, catatan, namaPelaku(u)); err != nil {
		writeErr(w, err)
		return
	}
	if err := catatRiwayat(h.store, kode, "approval", aksi, namaPelaku(u), catatan); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// cekBolehApproval: pengajuan harus sudah disetujui Komite, belum ditolak, dan belum diputuskan bank.
func cekBolehApproval(komite, ditolak, keputusan string) error {
	if komite != komiteDisetujui {
		return ConflictError("Pengajuan ini belum disetujui Komite")
	}
	if ditolak != "" {
		return ConflictError("Pengajuan ini sudah ditolak")
	}
	if keputusan != "" {
		return ConflictError("Pengajuan ini sudah diputuskan di Daftar Approval")
	}
	return nil
}

// SetujuiApproval (Store di memori): pindah ke Checker Akad.
func (s *Store) SetujuiApproval(kode, catatan, pelaku string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find("pengajuan", kode)
	if i < 0 {
		return ErrNotFound
	}
	baris := s.data["pengajuan"][i]
	if err := cekBolehApproval(teksBaris(baris, "komite_status"), teksBaris(baris, "ditolak_tahap"), teksBaris(baris, "approval_status")); err != nil {
		return err
	}
	baris["approval_status"] = approvalSetujui
	baris["status_task"] = statusTaskMenungguCheckerAkad
	s.tambahNasabahTerkunci(teksBaris(baris, "ao")) // jumlah nasabah AO +1 saat approval bank disetujui
	return nil
}

// tambahNasabahTerkunci menambah jumlah_nasabah AO +1 (memori). s.mu harus sudah terkunci. AO kosong atau tidak ada dilewati.
func (s *Store) tambahNasabahTerkunci(kodeAO string) {
	if kodeAO == "" {
		return
	}
	i := s.find("account-officer", kodeAO)
	if i < 0 {
		return
	}
	row := s.data["account-officer"][i]
	row["jumlah_nasabah"] = nasabahInt(row["jumlah_nasabah"]) + 1
}

// nasabahInt membaca jumlah_nasabah dari berbagai tipe angka (memori bisa int, PostgreSQL bisa int32/int64).
func nasabahInt(v any) int {
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case int32:
		return int(x)
	case float64:
		return int(x)
	}
	return 0
}

// TolakApproval (Store di memori): pindah ke Approval Ditolak.
func (s *Store) TolakApproval(kode, catatan, pelaku string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find("pengajuan", kode)
	if i < 0 {
		return ErrNotFound
	}
	baris := s.data["pengajuan"][i]
	if err := cekBolehApproval(teksBaris(baris, "komite_status"), teksBaris(baris, "ditolak_tahap"), teksBaris(baris, "approval_status")); err != nil {
		return err
	}
	baris["approval_status"] = approvalTolak
	baris["ditolak_tahap"] = "approval"
	baris["ditolak_pada"] = time.Now().Format(time.RFC3339)
	baris["ditolak_oleh"] = pelaku
	baris["ditolak_catatan"] = catatan
	return nil
}

// SetujuiApproval (PostgreSQL): mengunci baris lalu pindah ke Checker Akad.
func (p *PGStore) SetujuiApproval(kode, catatan, pelaku string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var komite, ditolak, keputusan string
		err := tx.QueryRow(ctx, `SELECT COALESCE(komite_status, ''), COALESCE(ditolak_tahap, ''), COALESCE(approval_status, '') FROM pengajuan WHERE kode = $1 FOR UPDATE`, kode).
			Scan(&komite, &ditolak, &keputusan)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if err := cekBolehApproval(komite, ditolak, keputusan); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE pengajuan SET approval_status = $2, status_task = $3 WHERE kode = $1`, kode, approvalSetujui, statusTaskMenungguCheckerAkad)
		if err != nil {
			return err
		}
		// Jumlah nasabah AO +1 saat approval bank disetujui (transaksi yang sama; keputusan hanya bisa sekali, lihat cekBolehApproval).
		_, err = tx.Exec(ctx, `UPDATE account_officer SET jumlah_nasabah = jumlah_nasabah + 1 WHERE kode = (SELECT ao FROM pengajuan WHERE kode = $1)`, kode)
		return err
	})
}

// TolakApproval (PostgreSQL): mengunci baris lalu pindah ke Approval Ditolak.
func (p *PGStore) TolakApproval(kode, catatan, pelaku string) error {
	ctx, cancel := db.Ctx()
	defer cancel()
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		var komite, ditolak, keputusan string
		err := tx.QueryRow(ctx, `SELECT COALESCE(komite_status, ''), COALESCE(ditolak_tahap, ''), COALESCE(approval_status, '') FROM pengajuan WHERE kode = $1 FOR UPDATE`, kode).
			Scan(&komite, &ditolak, &keputusan)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		if err := cekBolehApproval(komite, ditolak, keputusan); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE pengajuan SET approval_status = $2, ditolak_tahap = 'approval', ditolak_pada = $3, ditolak_oleh = $4, ditolak_catatan = $5 WHERE kode = $1`,
			kode, approvalTolak, time.Now(), pelaku, catatan)
		return err
	})
}

// DaftarCheckerAkad: GET /api/checker-akad → {"rows": [...]}. Pengajuan yang sudah disetujui bank. Hanya membaca.
func (h *Handler) DaftarCheckerAkad(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, halamanCheckerAkad) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Checker Akad"})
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
		if teksBaris(baris, "approval_status") != approvalSetujui {
			continue
		}
		out = append(out, barisVerifikasi(baris, namaUnit, kini))
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{"rows": out})
}
