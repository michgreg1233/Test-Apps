package lembur

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/koperasi-cempaka/backend/internal/absensi"
	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/master"
)

const (
	pageLembur           = "sdm/pengajuan-lembur"
	roleManajerSDM       = "MANAJER_SDM"
	roleAdminSDM         = "ADMIN_SDM"
	roleManajerSDMSarana = "MANAGER_SDM_SARANA"
	maksItemLembur       = 200
)

// Handler melayani /api/lembur/*. Semua rute harus dibungkus auth.Handler.Protect.
type Handler struct {
	store  Store
	master master.Repo
	libur  absensi.LiburStore
}

func NewHandler(store Store, m master.Repo, libur absensi.LiburStore) *Handler {
	return &Handler{store: store, master: m, libur: libur}
}

func writeJSON(w http.ResponseWriter, status int, v any) { auth.WriteJSON(w, status, v) }

func writeErr(w http.ResponseWriter, err error) {
	var ie absensi.ErrInput
	switch {
	case errors.As(err, &ie):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	case errors.Is(err, ErrTidakAda):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, ErrSudahDiputus):
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
	default:
		log.Printf("kesalahan lembur: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Terjadi kesalahan di server. Coba lagi nanti."})
	}
}

// bolehBuka: pengguna yang punya akses submenu Pengajuan Lembur.
func bolehBuka(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, pageLembur) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke pengajuan lembur"})
		return u, false
	}
	return u, true
}

// bolehKelolaKaryawan: role dengan hak kelola data karyawan (Asisten Direktur, Admin SDM, Manajer SDM,
// Admin SDM & Sarana, dan Manager SDM & Sarana). Dicek lewat hak akses, bukan kode role, supaya role baru ikut.
func bolehKelolaKaryawan(u auth.User) bool {
	return auth.CanManageEntity(u, "karyawan")
}

// manajerSDM: Manajer SDM dan Manager SDM & Sarana, yang boleh menyetujui lembur.
func manajerSDM(u auth.User) bool {
	return u.Role == roleManajerSDM || u.Role == roleManajerSDMSarana
}

// bolehLihatPersetujuan: daftar persetujuan lembur dan daftar pengajuan batch (read-only untuk selain Manajer SDM).
func bolehLihatPersetujuan(u auth.User) bool {
	return bolehKelolaKaryawan(u)
}

// bolehBatch: Manajer SDM, Admin SDM, dan Asisten Direktur boleh mencatat lembur untuk banyak karyawan sekaligus.
func bolehBatch(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
	u, ok := bolehBuka(w, r)
	if !ok {
		return u, false
	}
	if !bolehKelolaKaryawan(u) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Hanya Asisten Direktur, Admin SDM, dan Manajer SDM yang bisa mencatat lembur untuk banyak karyawan"})
		return u, false
	}
	return u, true
}

// bolehPutus: hanya Manajer SDM yang menyetujui dan mencatat lembur untuk karyawan lain.
func bolehPutus(w http.ResponseWriter, r *http.Request) (auth.User, bool) {
	u, ok := bolehBuka(w, r)
	if !ok {
		return u, false
	}
	if !manajerSDM(u) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Hanya Manajer SDM yang boleh menyetujui lembur"})
		return u, false
	}
	return u, true
}

// karyawanSaya: data karyawan yang terhubung ke akun yang login.
func (h *Handler) karyawanSaya(w http.ResponseWriter, r *http.Request) (master.Row, bool) {
	u, _ := auth.CurrentUser(r)
	k, err := h.master.KaryawanByUsername(u.Username)
	if errors.Is(err, master.ErrNotFound) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Akun ini belum terhubung ke data karyawan"})
		return nil, false
	}
	if err != nil {
		writeErr(w, err)
		return nil, false
	}
	if k["status"] != "Aktif" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Status karyawan tidak aktif, pengajuan lembur tidak bisa dibuat"})
		return nil, false
	}
	return k, true
}

func (h *Handler) liburSekarang() (Libur, error) {
	list, err := h.libur.LiburList()
	if err != nil {
		return nil, err
	}
	return NewLibur(list), nil
}

// enrich: menambahkan nama, divisi, dan jabatan karyawan ke tiap pengajuan.
func (h *Handler) enrich(rows []Pengajuan) error {
	list, err := h.master.List("karyawan")
	if err != nil {
		return err
	}
	peta := map[string]master.Row{}
	for _, k := range list {
		if kode, ok := k["kode"].(string); ok {
			peta[kode] = k
		}
	}
	for i := range rows {
		k := peta[rows[i].Karyawan]
		rows[i].Nama, _ = k["nama"].(string)
		rows[i].Divisi, _ = k["divisi"].(string)
		rows[i].Jabatan, _ = k["jabatan"].(string)
	}
	return nil
}

// Hari: GET /api/lembur/hari?tanggal=YYYY-MM-DD → hari libur dan batas jam untuk tanggal itu.
func (h *Handler) Hari(w http.ResponseWriter, r *http.Request) {
	if _, ok := bolehBuka(w, r); !ok {
		return
	}
	t, err := ParseTanggal(r.URL.Query().Get("tanggal"))
	if err != nil {
		writeErr(w, err)
		return
	}
	tambahan, err := h.liburSekarang()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"tanggal":    t.Format("2006-01-02"),
		"hari_libur": EhLibur(t, tambahan),
		"maks_jam":   MaksJam(t, tambahan),
	})
}

// Saya: GET /api/lembur/saya → pengajuan lembur milik karyawan yang login.
func (h *Handler) Saya(w http.ResponseWriter, r *http.Request) {
	if _, ok := bolehBuka(w, r); !ok {
		return
	}
	k, ok := h.karyawanSaya(w, r)
	if !ok {
		return
	}
	kode, _ := k["kode"].(string)
	rows, err := h.store.List(kode)
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := h.enrich(rows); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": rows})
}

type ajukanIn struct {
	Tanggal string  `json:"tanggal"`
	Jam     float64 `json:"jam"`
}

// AjukanSaya: POST /api/lembur/saya {tanggal, jam}. Karyawan mengajukan sendiri; menunggu persetujuan Manajer SDM.
func (h *Handler) AjukanSaya(w http.ResponseWriter, r *http.Request) {
	if _, ok := bolehBuka(w, r); !ok {
		return
	}
	var in ajukanIn
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	k, ok := h.karyawanSaya(w, r)
	if !ok {
		return
	}
	t, err := ParseTanggal(strings.TrimSpace(in.Tanggal))
	if err != nil {
		writeErr(w, err)
		return
	}
	tambahan, err := h.liburSekarang()
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := ValidasiJam(t, in.Jam, tambahan); err != nil {
		writeErr(w, err)
		return
	}
	u, _ := auth.CurrentUser(r)
	kode, _ := k["kode"].(string)
	baru := Pengajuan{
		Karyawan: kode, Tanggal: t.Format("2006-01-02"), Jam: in.Jam, HariLibur: EhLibur(t, tambahan),
		Status: StatusDiajukan, DiajukanOleh: u.Username,
	}
	if err := h.store.Tambah([]Pengajuan{baru}); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true})
}

// Persetujuan: GET /api/lembur/persetujuan → semua pengajuan. Menyetujui hanya Manajer SDM (lihat Putus).
func (h *Handler) Persetujuan(w http.ResponseWriter, r *http.Request) {
	u, ok := bolehBuka(w, r)
	if !ok {
		return
	}
	if !bolehLihatPersetujuan(u) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Hanya Asisten Direktur, Admin SDM, dan Manajer SDM yang bisa melihat persetujuan lembur"})
		return
	}
	rows, err := h.store.List("")
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := h.enrich(rows); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": rows})
}

// Putus: PUT /api/lembur/{kode}/keputusan {status: "Disetujui" | "Ditolak"} (Manajer SDM).
func (h *Handler) Putus(w http.ResponseWriter, r *http.Request) {
	u, ok := bolehPutus(w, r)
	if !ok {
		return
	}
	var in struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<12)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	if in.Status != StatusDisetujui && in.Status != StatusDitolak {
		writeErr(w, absensi.ErrInput("Status harus Disetujui atau Ditolak"))
		return
	}
	if err := h.store.Putus(r.PathValue("kode"), in.Status, u.Username); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Batch: GET /api/lembur/batch → daftar pengajuan batch Manajer SDM beserta karyawan yang ikut (untuk preview).
func (h *Handler) Batch(w http.ResponseWriter, r *http.Request) {
	u, ok := bolehBuka(w, r)
	if !ok {
		return
	}
	if !bolehLihatPersetujuan(u) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Hanya Asisten Direktur, Admin SDM, dan Manajer SDM yang bisa melihat pengajuan batch"})
		return
	}
	rows, err := h.store.List("")
	if err != nil {
		writeErr(w, err)
		return
	}
	if err := h.enrich(rows); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"rows": groupBatch(rows)})
}

type itemManajer struct {
	Karyawan string  `json:"karyawan"`
	Tanggal  string  `json:"tanggal"`
	Jam      float64 `json:"jam"`
}

// Manajer: POST /api/lembur/manajer {items: [{karyawan, tanggal, jam}]} (Manajer SDM).
// Langsung tercatat dan disetujui. Setiap karyawan bisa punya tanggal dan jam sendiri.
func (h *Handler) Manajer(w http.ResponseWriter, r *http.Request) {
	u, ok := bolehBatch(w, r)
	if !ok {
		return
	}
	var in struct {
		Items   []itemManajer `json:"items"`
		Konteks string        `json:"konteks"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Format permintaan tidak valid"})
		return
	}
	konteks := strings.TrimSpace(in.Konteks)
	if konteks == "" {
		writeErr(w, absensi.ErrInput("Tujuan lembur wajib diisi"))
		return
	}
	if len(konteks) > 200 {
		writeErr(w, absensi.ErrInput("Tujuan lembur maksimal 200 karakter"))
		return
	}
	if len(in.Items) == 0 {
		writeErr(w, absensi.ErrInput("Pilih minimal satu karyawan"))
		return
	}
	if len(in.Items) > maksItemLembur {
		writeErr(w, absensi.ErrInput(fmt.Sprintf("Maksimal %d entri per pengajuan", maksItemLembur)))
		return
	}
	karyawan, err := h.master.List("karyawan")
	if err != nil {
		writeErr(w, err)
		return
	}
	nama := map[string]string{}
	nonaktif := map[string]bool{} // karyawan nonaktif tidak boleh dicatat lembur
	for _, k := range karyawan {
		if kode, ok := k["kode"].(string); ok {
			if k["status"] == "Nonaktif" {
				nonaktif[kode] = true
				continue
			}
			nama[kode], _ = k["nama"].(string)
		}
	}
	tambahan, err := h.liburSekarang()
	if err != nil {
		writeErr(w, err)
		return
	}
	batch := fmt.Sprintf("BTH-%d", time.Now().UnixNano())
	var rows []Pengajuan
	for _, it := range in.Items {
		kode := strings.ToUpper(strings.TrimSpace(it.Karyawan))
		if nonaktif[kode] {
			writeErr(w, absensi.ErrInput(fmt.Sprintf("Karyawan %s nonaktif, tidak bisa dicatat lembur", kode)))
			return
		}
		nm, ada := nama[kode]
		if !ada {
			writeErr(w, absensi.ErrInput(fmt.Sprintf("Karyawan %q tidak ditemukan", it.Karyawan)))
			return
		}
		t, err := ParseTanggal(strings.TrimSpace(it.Tanggal))
		if err != nil {
			writeErr(w, err)
			return
		}
		if err := ValidasiJam(t, it.Jam, tambahan); err != nil {
			writeErr(w, absensi.ErrInput(fmt.Sprintf("%s (%s): %s", nm, t.Format("02-01-2006"), err.Error())))
			return
		}
		rows = append(rows, Pengajuan{
			Karyawan: kode, Tanggal: t.Format("2006-01-02"), Jam: it.Jam, HariLibur: EhLibur(t, tambahan),
			Status: StatusDisetujui, DiajukanOleh: u.Username, DiputusOleh: u.Username,
			Batch: batch, Konteks: konteks,
		})
	}
	if err := h.store.Tambah(rows); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"jumlah": len(rows), "dibuat": time.Now().In(absensi.WIB).Format(time.RFC3339)})
}
