package sdmdata

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"log"
	"mime"
	"net/http"
	"regexp"
	"strings"
)

var (
	karakterTerlarang = regexp.MustCompile(`[\\/:*?"<>|\x00-\x1f]+`)
	spasiBerlebih     = regexp.MustCompile(`\s+`)
)

// bersihkan membuang karakter yang tidak boleh ada di nama berkas Windows.
func bersihkan(s string) string {
	return strings.TrimSpace(spasiBerlebih.ReplaceAllString(karakterTerlarang.ReplaceAllString(s, ""), " "))
}

// namaBerkasZip: NamaKaryawan-Tujuan-TanggalBerangkat.zip
func namaBerkasZip(nama, tujuan, berangkat string) string {
	bagian := []string{}
	for _, b := range []string{nama, tujuan, berangkat} {
		if b = bersihkan(b); b != "" {
			bagian = append(bagian, b)
		}
	}
	if len(bagian) == 0 {
		return "Bukti Perjalanan Dinas.zip"
	}
	return strings.Join(bagian, "-") + ".zip"
}

// BuktiZip: GET /api/sdm/perjadin/{kode}/bukti.zip → seluruh bukti dalam satu berkas zip.
func (h *Handler) BuktiZip(w http.ResponseWriter, r *http.Request) {
	kode, ok := h.bolehBukti(w, r, false)
	if !ok {
		return
	}
	list, err := h.store.ListPerjadin()
	if err != nil {
		writeErr(w, err)
		return
	}
	var p *Perjadin
	for i := range list {
		if list[i].Kode == kode {
			p = &list[i]
			break
		}
	}
	if p == nil {
		writeErr(w, ErrNotFound)
		return
	}
	if len(p.Bukti) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Belum ada bukti yang diunggah"})
		return
	}
	nama := p.Nama
	if nama == "" {
		// Penyimpanan memori tidak menyimpan nama karyawan; ambil dari data master.
		if k, err := h.master.Karyawan(p.Karyawan); err == nil {
			nama, _ = k["nama"].(string)
		}
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for i, meta := range p.Bukti {
		b, err := h.store.GetBukti(kode, meta.ID)
		if err != nil {
			writeErr(w, err)
			return
		}
		_, isi, found := strings.Cut(b.Data, ",")
		data, decErr := base64.StdEncoding.DecodeString(isi)
		if !found || decErr != nil {
			log.Printf("kesalahan sdmdata: bukti %s/%d tidak bisa dibaca", kode, meta.ID)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Terjadi kesalahan di server. Coba lagi nanti."})
			return
		}
		fw, err := zw.Create(fmt.Sprintf("%02d %s", i+1, bersihkan(b.Nama)))
		if err != nil {
			writeErr(w, err)
			return
		}
		if _, err := fw.Write(data); err != nil {
			writeErr(w, err)
			return
		}
	}
	if err := zw.Close(); err != nil {
		writeErr(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": namaBerkasZip(nama, p.Tujuan, p.Berangkat)}))
	w.Write(buf.Bytes())
}
