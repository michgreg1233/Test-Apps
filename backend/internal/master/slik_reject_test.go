package master

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Hasil SLIK masuk Riwayat pengajuan sekali per keputusan, dengan pelaku "Nama - Role" dan keterangannya.
func TestSimpanSlikRejectMasukRiwayat(t *testing.T) {
	mux, c := setupBerkas(t)
	kode := buatPengajuanSlik(t, mux, c["admin"], "905")
	rec := do(mux, c["bank"], "PUT", "/api/slik/pengajuan/"+kode, `{"status":"Reject","keterangan":"data tidak sesuai"}`)
	if rec.Code != 200 {
		t.Fatalf("simpan Reject: %d %s", rec.Code, rec.Body)
	}
	riwayat := do(mux, c["admin"], "GET", "/api/riwayat/"+kode, "")
	if riwayat.Code != 200 {
		t.Fatalf("baca riwayat: %d %s", riwayat.Code, riwayat.Body)
	}
	body := riwayat.Body.String()
	for _, want := range []string{`"tahap":"slik"`, `"aksi":"reject"`, `"catatan":"data tidak sesuai"`, `"pelaku":"Admin Bank - Admin Bank"`} {
		if !strings.Contains(body, want) {
			t.Errorf("riwayat harus memuat %s: %s", want, body)
		}
	}
	if n := strings.Count(body, `"tahap":"slik"`); n != 1 {
		t.Errorf("riwayat SLIK harus tercatat sekali, dapat %d", n)
	}
}

// Simpan Hasil SLIK: untuk Reject, file hasil SLIK tidak wajib (Mich, 2026-12-22).
// Untuk Pass, file hasil SLIK tetap wajib. File lama tidak terhapus saat Reject disimpan.

// buatPengajuanSlik membuat pengajuan baru (memori) dan mengembalikan kodenya.
func buatPengajuanSlik(t *testing.T, mux *http.ServeMux, admin *http.Cookie, nopen string) string {
	t.Helper()
	rec := do(mux, admin, "POST", "/api/master/pengajuan", `{"nopen":"`+nopen+`","nama_pensiunan":"Uji SLIK"}`)
	m := regexp.MustCompile(`"kode":"([A-Z0-9-]+)"`).FindStringSubmatch(rec.Body.String())
	if rec.Code != 201 || m == nil {
		t.Fatalf("buat pengajuan: %d %s", rec.Code, rec.Body)
	}
	return m[1]
}

func TestSimpanSlikRejectTanpaBerkas(t *testing.T) {
	mux, c := setupBerkas(t)
	kode := buatPengajuanSlik(t, mux, c["admin"], "901")
	rec := do(mux, c["bank"], "PUT", "/api/slik/pengajuan/"+kode, `{"status":"Reject","keterangan":"data tidak sesuai"}`)
	if rec.Code != 200 {
		t.Errorf("Reject tanpa berkas harus diterima (200), dapat %d %s", rec.Code, rec.Body)
	}
}

func TestSimpanSlikPassTanpaBerkasDitolak(t *testing.T) {
	mux, c := setupBerkas(t)
	kode := buatPengajuanSlik(t, mux, c["admin"], "902")
	rec := do(mux, c["bank"], "PUT", "/api/slik/pengajuan/"+kode, `{"status":"Pass","keterangan":"lolos"}`)
	if rec.Code != 400 {
		t.Errorf("Pass tanpa berkas harus ditolak (400), dapat %d %s", rec.Code, rec.Body)
	}
}

func TestSimpanSlikPassDenganBerkasDiterima(t *testing.T) {
	mux, c := setupBerkas(t)
	kode := buatPengajuanSlik(t, mux, c["admin"], "903")
	if err := os.MkdirAll(folderBerkas(kode), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folderBerkas(kode), "hasil_slik.pdf"), []byte("%PDF-1.4 uji"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec := do(mux, c["bank"], "PUT", "/api/slik/pengajuan/"+kode, `{"status":"Pass","keterangan":"lolos"}`)
	if rec.Code != 200 {
		t.Errorf("Pass dengan berkas harus diterima (200), dapat %d %s", rec.Code, rec.Body)
	}
}

func TestSimpanSlikRejectTidakMenghapusBerkasLama(t *testing.T) {
	mux, c := setupBerkas(t)
	kode := buatPengajuanSlik(t, mux, c["admin"], "904")
	if err := os.MkdirAll(folderBerkas(kode), 0o755); err != nil {
		t.Fatal(err)
	}
	berkas := filepath.Join(folderBerkas(kode), "hasil_slik.pdf")
	if err := os.WriteFile(berkas, []byte("%PDF-1.4 uji"), 0o644); err != nil {
		t.Fatal(err)
	}
	rec := do(mux, c["bank"], "PUT", "/api/slik/pengajuan/"+kode, `{"status":"Reject","keterangan":"tidak lolos"}`)
	if rec.Code != 200 {
		t.Fatalf("Reject dengan berkas lama harus diterima (200), dapat %d %s", rec.Code, rec.Body)
	}
	if _, err := os.Stat(berkas); err != nil {
		t.Errorf("berkas hasil SLIK lama terhapus saat Reject disimpan: %v", err)
	}
}
