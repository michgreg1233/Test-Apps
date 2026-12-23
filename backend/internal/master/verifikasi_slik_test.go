package master

import (
	"os"
	"path/filepath"
	"testing"
)

// Siapkan folder berkas pengajuan dengan file kosong untuk tiap kunci berkas yang diberikan.
func siapkanBerkasUji(t *testing.T, kode string, kunci ...string) {
	t.Helper()
	t.Setenv("BERKAS_DIR", t.TempDir())
	if err := os.MkdirAll(folderBerkas(kode), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, k := range kunci {
		if err := os.WriteFile(filepath.Join(folderBerkas(kode), k+jenisBerkasList[k].ext), []byte("%PDF-1.4 uji"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// (a) Hanya Berkas Slik (slik.pdf) yang ada: status ANTRI, walau status tersimpan OKE.
func TestStatusSlikHanyaBerkasSlikANTRI(t *testing.T) {
	kode := "PGJ-9101"
	siapkanBerkasUji(t, kode, "slik")
	if got := statusSlikVerifikasi(kode, ""); got != "ANTRI" {
		t.Errorf("hanya slik.pdf, status kosong: %q, seharusnya ANTRI", got)
	}
	if got := statusSlikVerifikasi(kode, "OKE"); got != "ANTRI" {
		t.Errorf("hanya slik.pdf, status tersimpan OKE: %q, seharusnya ANTRI (hasil SLIK belum ada)", got)
	}
	if !adaBerkasSlik(kode) {
		t.Error("adaBerkasSlik harus true bila slik.pdf ada")
	}
}

// (b) Hasil SLIK ada dan status tersimpan OKE: status OKE.
func TestStatusSlikHasilOKE(t *testing.T) {
	kode := "PGJ-9102"
	siapkanBerkasUji(t, kode, "slik", "hasil_slik")
	if got := statusSlikVerifikasi(kode, "OKE"); got != "OKE" {
		t.Errorf("hasil SLIK ada dan OKE: %q, seharusnya OKE", got)
	}
}

// (c) Hasil SLIK ada dengan status selain OKE: bukan OKE, tampil status tersimpan.
// Hasil ada tetapi status belum tersimpan: ANTRI.
func TestStatusSlikHasilSelainOKE(t *testing.T) {
	kode := "PGJ-9103"
	siapkanBerkasUji(t, kode, "slik", "hasil_slik")
	if got := statusSlikVerifikasi(kode, "Reject"); got == "OKE" || got != "Reject" {
		t.Errorf("hasil SLIK ada dengan status Reject: %q, seharusnya Reject", got)
	}
	if got := statusSlikVerifikasi(kode, ""); got != "ANTRI" {
		t.Errorf("hasil SLIK ada tanpa status tersimpan: %q, seharusnya ANTRI", got)
	}
}

// Tanpa berkas sama sekali: ANTRI, dan Berkas Slik belum ada.
func TestStatusSlikTanpaBerkas(t *testing.T) {
	kode := "PGJ-9104"
	siapkanBerkasUji(t, kode)
	if got := statusSlikVerifikasi(kode, "OKE"); got != "ANTRI" {
		t.Errorf("tanpa berkas: %q, seharusnya ANTRI", got)
	}
	if adaBerkasSlik(kode) {
		t.Error("adaBerkasSlik harus false bila slik.pdf belum ada")
	}
}
