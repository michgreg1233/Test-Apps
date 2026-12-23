package master

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"unicode"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// Berkas Form Pengajuan disimpan sebagai file di folder BERKAS_DIR (bawaan ./berkas-pengajuan/<kode>/),
// bukan di database, karena video bisa besar. Nama file di disk mengikuti jenis berkas, mis. slik.pdf.
// Nama yang tampil di website adalah nama file asli saat diunggah (Mich, 2026-12-21), disimpan di nama-berkas.json
// di folder yang sama. User boleh mengganti nama tampilan (tetap dengan ekstensi yang sama).
// shortcut: satu file per jenis (unggah ulang mengganti), tanpa riwayat versi; cukup untuk tim pusat.

type jenisBerkas struct {
	label string
	ext   string
	maks  int64
	cocok func([]byte) bool // cek tanda awal file, supaya nama file tidak menipu
}

var jenisBerkasList = map[string]jenisBerkas{
	"slik":       {"Berkas Slik", ".pdf", 10 << 20, adalahPDF},
	"pengajuan":  {"Berkas Pengajuan", ".pdf", 10 << 20, adalahPDF},
	"wawancara":  {"Video Wawancara", ".mp4", 300 << 20, adalahMP4},
	"asuransi":   {"Video Asuransi", ".mp4", 300 << 20, adalahMP4},
	"hasil_slik": {"Berkas Hasil SLIK", ".pdf", 10 << 20, adalahPDF}, // file hasil pemeriksaan SLIK, terpisah dari berkas SLIK pengajuan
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

const namaBerkasFile = "nama-berkas.json"

var berkasNamaMu sync.Mutex // satu penulisan nama-berkas.json dalam satu waktu

// bacaNamaBerkas: nama tampilan per jenis berkas. Jenis yang belum punya nama tidak ada di peta.
func bacaNamaBerkas(kode string) map[string]string {
	out := map[string]string{}
	if b, err := os.ReadFile(filepath.Join(folderBerkas(kode), namaBerkasFile)); err == nil {
		_ = json.Unmarshal(b, &out)
	}
	return out
}

// ubahNamaBerkas menyimpan (atau menghapus bila hapus = true) nama tampilan satu jenis berkas.
// Penulisan lewat file sementara lalu diganti, supaya file tidak rusak bila server berhenti di tengah.
func ubahNamaBerkas(kode, kunci, nama string, hapus bool) error {
	berkasNamaMu.Lock()
	defer berkasNamaMu.Unlock()
	peta := bacaNamaBerkas(kode)
	if hapus {
		delete(peta, kunci)
	} else {
		peta[kunci] = nama
	}
	dir := folderBerkas(kode)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.Marshal(peta)
	if err != nil {
		return err
	}
	tujuan := filepath.Join(dir, namaBerkasFile)
	tmp := tujuan + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, tujuan)
}

// namaTampil: nama yang tampil di website. Bila belum ada nama tersimpan, dipakai nama file di disk.
func namaTampil(peta map[string]string, kunci string, jenis jenisBerkas) string {
	if n := peta[kunci]; n != "" {
		return n
	}
	return kunci + jenis.ext
}

// namaFileAman: nama file dari unggahan atau dari ganti nama. Hanya nama file (tanpa folder), tanpa karakter
// kontrol dan tanda kutip, maksimal 150 karakter.
func namaFileAman(s string) (string, error) {
	s = strings.ReplaceAll(strings.TrimSpace(s), "\\", "/")
	if i := strings.LastIndex(s, "/"); i >= 0 {
		s = s[i+1:]
	}
	var b strings.Builder
	for _, c := range s {
		if unicode.IsControl(c) || c == '"' {
			continue
		}
		b.WriteRune(c)
	}
	out := strings.TrimSpace(b.String())
	if out == "" || out == "." || out == ".." {
		return "", InputError("Nama file tidak valid")
	}
	if len([]rune(out)) > 150 {
		return "", InputError("Nama file terlalu panjang (maksimal 150 karakter)")
	}
	return out, nil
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

// halamanDaftarSlik: halaman Pembiayaan › Daftar SLIK, untuk User Bank dan Admin Bank.
const halamanDaftarSlik = "pembiayaan/daftar-slik"

// bolehBerkas: berkas SLIK boleh dibuka pemegang Daftar SLIK; jenis lain hanya pemegang Pengajuan.
func bolehBerkas(u auth.User, kunci string) bool {
	if (kunci == "slik" || kunci == "hasil_slik") && auth.CanView(u, halamanDaftarSlik) {
		return true
	}
	return auth.CanView(u, pages["pengajuan"])
}

// bolehBacaBerkas: membuka (daftar, lihat, unduh) berkas. Akun Daftar Verifikasi boleh membaca semua berkas pengajuan
// (popup Periksa, Mich 2026-12-22), tetapi tidak boleh menulis: unggah, ganti nama, dan hapus tetap memakai bolehBerkas.
func bolehBacaBerkas(u auth.User, kunci string) bool {
	return bolehBerkas(u, kunci) || punyaBacaVerifikasi(u)
}

// berkasPembuka memeriksa hak dasar (pengajuan, Daftar SLIK, atau Daftar Verifikasi), format kode, dan keberadaan pengajuan.
// Hak per jenis dicek pemanggil lewat bolehBerkas. Bila gagal, respons sudah ditulis.
func (h *Handler) berkasPembuka(w http.ResponseWriter, r *http.Request) (string, bool) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, pages["pengajuan"]) && !auth.CanView(u, halamanDaftarSlik) && !punyaBacaVerifikasi(u) {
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
	u, _ := auth.CurrentUser(r)
	nama := bacaNamaBerkas(kode)
	out := map[string]map[string]any{}
	for kunci, jenis := range jenisBerkasList {
		if !bolehBacaBerkas(u, kunci) {
			continue
		}
		info := map[string]any{"ada": false, "ukuran": int64(0), "nama": ""}
		if fi, err := os.Stat(filepath.Join(folderBerkas(kode), kunci+jenis.ext)); err == nil {
			info["ada"] = true
			info["ukuran"] = fi.Size()
			info["nama"] = namaTampil(nama, kunci, jenis)
		}
		out[kunci] = info
	}
	// Berkas tambahan (Mich, 2026-12-21): setiap entri tambahan yang ada di disk ikut tampil dengan nama aslinya.
	for kunci := range nama {
		if !strings.HasPrefix(kunci, prefixTambahan) || !bolehBacaBerkas(u, kunci) {
			continue
		}
		jenis, ada := jenisTambahan(kode, kunci)
		if !ada {
			continue
		}
		fi, err := os.Stat(filepath.Join(folderBerkas(kode), kunci+jenis.ext))
		if err != nil {
			continue
		}
		out[kunci] = map[string]any{
			"ada": true, "ukuran": fi.Size(), "nama": nama[kunci], "tambahan": true,
			"format": strings.ToUpper(strings.TrimPrefix(jenis.ext, ".")), "maks": jenis.maks >> 20,
		}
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
	if u, _ := auth.CurrentUser(r); !bolehBerkas(u, kunci) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke berkas ini"})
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
	namaAsli, err := namaFileAman(hdr.Filename) // nama yang tampil di website: nama file asli
	if err != nil {
		writeErr(w, err)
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
	if err := ubahNamaBerkas(kode, kunci, namaAsli, false); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{"ada": true, "ukuran": tertulis, "nama": namaAsli})
}

// GetBerkas: GET /api/master/pengajuan/{kode}/berkas/{jenis} → file (PDF atau MP4).
func (h *Handler) GetBerkas(w http.ResponseWriter, r *http.Request) {
	kode, ok := h.berkasPembuka(w, r)
	if !ok {
		return
	}
	kunci, jenis, ok := jenisDariKode(w, r, kode)
	if !ok {
		return
	}
	if u, _ := auth.CurrentUser(r); !bolehBacaBerkas(u, kunci) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke berkas ini"})
		return
	}
	tujuan := filepath.Join(folderBerkas(kode), kunci+jenis.ext)
	if _, err := os.Stat(tujuan); err != nil {
		auth.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Berkas belum diunggah"})
		return
	}
	nama := namaTampil(bacaNamaBerkas(kode), kunci, jenis)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": nama}))
	w.Header().Set("X-Frame-Options", "SAMEORIGIN") // pratinjau di iframe pada halaman yang sama; respons lain tetap DENY
	http.ServeFile(w, r, tujuan)
}

// HapusBerkas: DELETE /api/master/pengajuan/{kode}/berkas/{jenis} → berkas dihapus dari folder.
// Yang boleh mengunggah jenis itu juga boleh menghapusnya. Berkas yang belum ada → 404.
func (h *Handler) HapusBerkas(w http.ResponseWriter, r *http.Request) {
	kode, ok := h.berkasPembuka(w, r)
	if !ok {
		return
	}
	kunci, jenis, ok := jenisDariKode(w, r, kode)
	if !ok {
		return
	}
	if u, _ := auth.CurrentUser(r); !bolehBerkas(u, kunci) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke berkas ini"})
		return
	}
	if err := os.Remove(filepath.Join(folderBerkas(kode), kunci+jenis.ext)); err != nil {
		if os.IsNotExist(err) {
			auth.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Berkas belum diunggah"})
			return
		}
		writeErr(w, err)
		return
	}
	if err := ubahNamaBerkas(kode, kunci, "", true); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{"ada": false})
}

// GantiNamaBerkas: PUT /api/master/pengajuan/{kode}/berkas/{jenis}/nama (JSON {"nama": "..."}).
// Nama tampilan diganti; file di disk tidak berubah. Ekstensi harus sama dengan jenis berkas.
func (h *Handler) GantiNamaBerkas(w http.ResponseWriter, r *http.Request) {
	kode, ok := h.berkasPembuka(w, r)
	if !ok {
		return
	}
	kunci, jenis, ok := jenisDariKode(w, r, kode)
	if !ok {
		return
	}
	if u, _ := auth.CurrentUser(r); !bolehBerkas(u, kunci) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke berkas ini"})
		return
	}
	var in struct {
		Nama string `json:"nama"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&in); err != nil {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Nama file wajib diisi"})
		return
	}
	nama, err := namaFileAman(in.Nama)
	if err != nil {
		writeErr(w, err)
		return
	}
	if !strings.EqualFold(filepath.Ext(nama), jenis.ext) {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("Nama file harus berakhiran %s", jenis.ext)})
		return
	}
	if _, err := os.Stat(filepath.Join(folderBerkas(kode), kunci+jenis.ext)); err != nil {
		auth.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Berkas belum diunggah"})
		return
	}
	if err := ubahNamaBerkas(kode, kunci, nama, false); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]string{"nama": nama})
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
	areas, err := h.store.List("area-pelayanan")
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
		"unit_pelayanan":  pilihCabang(units),
		"account_officer": pilihAO(aos),
		"area_pelayanan":  pilihAktif(areas),
	})
}

// pilihCabang: cabang yang aktif, dengan area-nya (kosong bila belum dipetakan ke area).
func pilihCabang(rows []Row) []map[string]any {
	out := []map[string]any{}
	for _, r := range rows {
		s, _ := r["status"].(string)
		if s == "INACTIVE" || s == "Nonaktif" || s == "Cuti" {
			continue
		}
		kode, _ := r["kode"].(string)
		nama, _ := r["nama"].(string)
		area, _ := r["area"].(string)
		out = append(out, map[string]any{"kode": kode, "nama": nama, "area": area})
	}
	return out
}

// pilihAO: AO yang aktif, dengan daftar cabangnya.
func pilihAO(rows []Row) []map[string]any {
	out := []map[string]any{}
	for _, r := range rows {
		s, _ := r["status"].(string)
		if s == "INACTIVE" || s == "Nonaktif" || s == "Cuti" {
			continue
		}
		kode, _ := r["kode"].(string)
		nama, _ := r["nama"].(string)
		cabang, _ := r["cabang"].([]string)
		if cabang == nil {
			cabang = []string{}
		}
		out = append(out, map[string]any{"kode": kode, "nama": nama, "cabang": cabang})
	}
	return out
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
