package master

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// Berkas tambahan (Mich, 2026-12-21): jenis "Tambah Berkas Baru" di Form Pengajuan. Setiap unggahan menjadi entri
// berkas baru dengan kunci unik (tambahan-<16 hex>), tidak menimpa berkas yang sudah ada. Nama tampil = nama file asli.
// File disimpan di folder pengajuan yang sama, dengan nama <kunci><ekstensi>. Ekstensi harus PDF atau MP4.

const prefixTambahan = "tambahan-"

var kunciTambahanValid = regexp.MustCompile(`^tambahan-[0-9a-f]{16}$`)

var (
	jenisTambahanPDF = jenisBerkas{"Berkas Tambahan", ".pdf", 10 << 20, adalahPDF}
	jenisTambahanMP4 = jenisBerkas{"Video Tambahan", ".mp4", 300 << 20, adalahMP4}
)

// jenisTambahan mencari entri berkas tambahan di disk. Ekstensinya diambil dari file yang ada (PDF atau MP4).
func jenisTambahan(kode, kunci string) (jenisBerkas, bool) {
	if !kunciTambahanValid.MatchString(kunci) {
		return jenisBerkas{}, false
	}
	for _, j := range []jenisBerkas{jenisTambahanPDF, jenisTambahanMP4} {
		if _, err := os.Stat(filepath.Join(folderBerkas(kode), kunci+j.ext)); err == nil {
			return j, true
		}
	}
	return jenisBerkas{}, false
}

// jenisDariKode: seperti jenisDari, tetapi juga mengenali berkas tambahan dari folder pengajuan.
func jenisDariKode(w http.ResponseWriter, r *http.Request, kode string) (string, jenisBerkas, bool) {
	kunci := r.PathValue("jenis")
	if jenis, ada := jenisBerkasList[kunci]; ada {
		return kunci, jenis, true
	}
	if jenis, ada := jenisTambahan(kode, kunci); ada {
		return kunci, jenis, true
	}
	auth.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "Jenis berkas tidak dikenal"})
	return "", jenisBerkas{}, false
}

// kunciTambahanBaru membuat kunci unik untuk satu berkas tambahan.
func kunciTambahanBaru() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefixTambahan + hex.EncodeToString(b), nil
}

// UploadBerkasTambahan: POST /api/master/pengajuan/{kode}/berkas-tambahan (form-data, field "file").
// Selalu membuat entri baru; berkas yang sudah ada tidak ditimpa.
func (h *Handler) UploadBerkasTambahan(w http.ResponseWriter, r *http.Request) {
	kode, ok := h.berkasPembuka(w, r)
	if !ok {
		return
	}
	if u, _ := auth.CurrentUser(r); !bolehBerkas(u, "pengajuan") {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke berkas ini"})
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, jenisTambahanMP4.maks+1<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Berkas melebihi batas ukuran"})
		return
	}
	berkas, hdr, err := r.FormFile("file")
	if err != nil {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Pilih berkas terlebih dahulu"})
		return
	}
	defer berkas.Close()

	var jenis jenisBerkas
	switch strings.ToLower(filepath.Ext(hdr.Filename)) {
	case ".pdf":
		jenis = jenisTambahanPDF
	case ".mp4":
		jenis = jenisTambahanMP4
	default:
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Berkas tambahan harus berformat PDF atau MP4"})
		return
	}
	if hdr.Size > jenis.maks {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("%s melebihi batas ukuran %d MB", jenis.label, jenis.maks>>20)})
		return
	}
	awal := make([]byte, 8)
	n, _ := io.ReadFull(berkas, awal)
	if !jenis.cocok(awal[:n]) {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Isi berkas tidak sesuai formatnya"})
		return
	}
	if _, err := berkas.Seek(0, io.SeekStart); err != nil {
		writeErr(w, err)
		return
	}
	nama, err := namaFileAman(hdr.Filename)
	if err != nil {
		writeErr(w, err)
		return
	}
	kunci, err := kunciTambahanBaru()
	if err != nil {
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
	if err := ubahNamaBerkas(kode, kunci, nama, false); err != nil {
		writeErr(w, err)
		return
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{
		"kunci": kunci, "ada": true, "ukuran": tertulis, "nama": nama,
		"format": strings.ToUpper(strings.TrimPrefix(jenis.ext, ".")), "maks": jenis.maks >> 20, "tambahan": true,
	})
}
