package master

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// Berkas Form Pengajuan disimpan sebagai file di folder BERKAS_DIR (bawaan ./berkas-pengajuan/<kode>/),
// bukan di database, karena video bisa besar. Nama file mengikuti jenis berkas, mis. slik.pdf.
// shortcut: satu file per jenis (unggah ulang mengganti), tanpa riwayat versi; cukup untuk tim pusat.

type jenisBerkas struct {
	label string
	ext   string
	maks  int64
	cocok func([]byte) bool // cek tanda awal file, supaya nama file tidak menipu
}

var jenisBerkasList = map[string]jenisBerkas{
	"slik":      {"Berkas Slik", ".pdf", 10 << 20, adalahPDF},
	"pengajuan": {"Berkas Pengajuan", ".pdf", 10 << 20, adalahPDF},
	"wawancara": {"Video Wawancara", ".mp4", 300 << 20, adalahMP4},
	"asuransi":  {"Video Asuransi", ".mp4", 300 << 20, adalahMP4},
}

var kodeBerkasValid = regexp.MustCompile(`^[A-Z0-9-]{1,32}$`)

func adalahPDF(h []byte) bool { return bytes.HasPrefix(h, []byte("%PDF-")) }
func adalahMP4(h []byte) bool { return len(h) >= 8 && string(h[4:8]) == "ftyp" }

func folderBerkas(kode string) string {
	dir := os.Getenv("BERKAS_DIR")
	if dir == "" {
		dir = "berkas-pengajuan"
	}
	return filepath.Join(dir, kode)
}

func (h *Handler) pengajuanAda(kode string) (bool, error) {
	rows, err := h.store.List("pengajuan")
	if err != nil {
		return false, err
	}
	for _, r := range rows {
		if s, _ := r["kode"].(string); s == kode {
			return true, nil
		}
	}
	return false, nil
}

// berkasPembuka memeriksa hak akses, format kode, dan keberadaan pengajuan. Bila gagal, respons sudah ditulis.
func (h *Handler) berkasPembuka(w http.ResponseWriter, r *http.Request) (string, bool) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, pages["pengajuan"]) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke pengajuan"})
		return "", false
	}
	kode := strings.ToUpper(strings.TrimSpace(r.PathValue("kode")))
	if !kodeBerkasValid.MatchString(kode) {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Kode pengajuan tidak valid"})
		return "", false
	}
	ada, err := h.pengajuanAda(kode)
	if err != nil {
		writeErr(w, err)
		return "", false
	}
	if !ada {
		auth.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Pengajuan tidak ditemukan"})
		return "", false
	}
	return kode, true
}

func jenisDari(w http.ResponseWriter, r *http.Request) (string, jenisBerkas, bool) {
	kunci := r.PathValue("jenis")
	jenis, ada := jenisBerkasList[kunci]
	if !ada {
		auth.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Jenis berkas tidak dikenal"})
		return "", jenisBerkas{}, false
	}
	return kunci, jenis, true
}

// ListBerkas: GET /api/master/pengajuan/{kode}/berkas → {"slik": {"ada": true, "ukuran": 1234}, ...}
func (h *Handler) ListBerkas(w http.ResponseWriter, r *http.Request) {
	kode, ok := h.berkasPembuka(w, r)
	if !ok {
		return
	}
	out := map[string]map[string]any{}
	for kunci, jenis := range jenisBerkasList {
		info := map[string]any{"ada": false, "ukuran": int64(0)}
		if fi, err := os.Stat(filepath.Join(folderBerkas(kode), kunci+jenis.ext)); err == nil {
			info["ada"] = true
			info["ukuran"] = fi.Size()
		}
		out[kunci] = info
	}
	auth.WriteJSON(w, http.StatusOK, out)
}

// UploadBerkas: PUT /api/master/pengajuan/{kode}/berkas/{jenis} (form-data, field "file").
func (h *Handler) UploadBerkas(w http.ResponseWriter, r *http.Request) {
	kode, ok := h.berkasPembuka(w, r)
	if !ok {
		return
	}
	kunci, jenis, ok := jenisDari(w, r)
	if !ok {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, jenis.maks+1<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("%s melebihi batas ukuran %d MB", jenis.label, jenis.maks>>20)})
		return
	}
	berkas, hdr, err := r.FormFile("file")
	if err != nil {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Pilih berkas terlebih dahulu"})
		return
	}
	defer berkas.Close()
	format := strings.ToUpper(strings.TrimPrefix(jenis.ext, "."))
	if strings.ToLower(filepath.Ext(hdr.Filename)) != jenis.ext {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("%s harus berformat %s", jenis.label, format)})
		return
	}
	if hdr.Size > jenis.maks {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("%s melebihi batas ukuran %d MB", jenis.label, jenis.maks>>20)})
		return
	}
	awal := make([]byte, 8)
	n, _ := io.ReadFull(berkas, awal) // berkas kecil bisa lebih pendek dari 8 byte; dipakai apa adanya
	if !jenis.cocok(awal[:n]) {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Isi berkas bukan %s yang valid", format)})
		return
	}
	if _, err := berkas.Seek(0, io.SeekStart); err != nil {
		writeErr(w, err)
		return
	}
	dir := folderBerkas(kode)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		writeErr(w, err)
		return
	}
	tujuan := filepath.Join(dir, kunci+jenis.ext)
	tmp := tujuan + ".unggah"
	out, err := os.Create(tmp)
	if err != nil {
		writeErr(w, err)
		return
	}
	tertulis, err := io.Copy(out, io.LimitReader(berkas, jenis.maks+1))
	errTutup := out.Close()
	if err == nil {
		err = errTutup
	}
	if err == nil && tertulis > jenis.maks {
		err = InputError(fmt.Sprintf("%s melebihi batas ukuran %d MB", jenis.label, jenis.maks>>20))
	}
	if err == nil {
		err = os.Rename(tmp, tujuan)
	}
	if err != nil {
		_ = os.Remove(tmp)
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{"ada": true, "ukuran": tertulis})
}

// GetBerkas: GET /api/master/pengajuan/{kode}/berkas/{jenis} → file (PDF atau MP4).
func (h *Handler) GetBerkas(w http.ResponseWriter, r *http.Request) {
	kode, ok := h.berkasPembuka(w, r)
	if !ok {
		return
	}
	kunci, jenis, ok := jenisDari(w, r)
	if !ok {
		return
	}
	tujuan := filepath.Join(folderBerkas(kode), kunci+jenis.ext)
	if _, err := os.Stat(tujuan); err != nil {
		auth.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Berkas belum diunggah"})
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s-%s%s"`, kode, kunci, jenis.ext))
	http.ServeFile(w, r, tujuan)
}

// FormOpsi: GET /api/pengajuan/opsi → unit pelayanan dan account officer yang aktif, untuk dropdown Form Pengajuan.
func (h *Handler) FormOpsi(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, pages["pengajuan"]) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke pengajuan"})
		return
	}
	units, err := h.store.List("unit-pelayanan")
	if err != nil {
		writeErr(w, err)
		return
	}
	aos, err := h.store.List("account-officer")
	if err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{
		"unit_pelayanan":  pilihAktif(units),
		"account_officer": pilihAktif(aos),
	})
}

// pilihAktif: baris dengan status aktif (ACTIVE untuk unit, Aktif/Cuti tidak termasuk untuk AO nonaktif).
func pilihAktif(rows []Row) []map[string]string {
	out := []map[string]string{}
	for _, r := range rows {
		s, _ := r["status"].(string)
		if s == "INACTIVE" || s == "Nonaktif" || s == "Cuti" {
			continue
		}
		kode, _ := r["kode"].(string)
		nama, _ := r["nama"].(string)
		out = append(out, map[string]string{"kode": kode, "nama": nama})
	}
	return out
}
