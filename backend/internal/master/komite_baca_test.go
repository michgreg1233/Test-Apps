package master

import (
	"testing"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// Popup Periksa di Daftar Komite memakai data dan berkas pengajuan yang sama dengan Daftar Verifikasi.
// Akun komite (operasional/daftar-komite) boleh MEMBACA; tulis tetap dicek dengan kuncinya masing-masing.
func TestPunyaBacaVerifikasiUntukKomite(t *testing.T) {
	kustom, err := auth.TambahRoleKustom("Komite Baca Uji", "KEUANGAN")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = auth.HapusRoleKustom(kustom.Kode) })
	if err := auth.UbahAkses(kustom.Kode, []string{"profile/profil-saya", "operasional/daftar-komite"}); err != nil {
		t.Fatal(err)
	}
	komite := auth.User{Username: "komite", Role: kustom.Kode}

	if !punyaBacaVerifikasi(komite) {
		t.Error("akun komite harus boleh membaca data pengajuan untuk popup Periksa")
	}
	if !bolehBacaPengajuanVerifikator("pengajuan", komite) {
		t.Error("akun komite harus boleh membaca daftar pengajuan (GET /api/master/pengajuan)")
	}
	if bolehBacaPengajuanVerifikator("bank", komite) {
		t.Error("akun komite tidak boleh membaca entity lain (bank)")
	}
	if !bolehBacaBerkas(komite, "slik") {
		t.Error("akun komite harus boleh membaca berkas pengajuan")
	}
	// Tulis berkas tetap dicek dengan bolehBerkas (kunci pengajuan atau SLIK), bukan kunci baca.
	if bolehBerkas(komite, "slik") {
		t.Error("akun komite tidak boleh menulis berkas")
	}
}

// Role tanpa kunci Daftar Verifikasi maupun Daftar Komite tidak mendapat akses baca tambahan.
func TestTanpaKunciVerifikasiKomiteTidakBisaBaca(t *testing.T) {
	keu := auth.User{Username: "keu", Role: "KEUANGAN"}
	if punyaBacaVerifikasi(keu) {
		t.Error("KEUANGAN tidak boleh mendapat akses baca Daftar Verifikasi/Komite")
	}
	if bolehBacaBerkas(keu, "slik") {
		t.Error("KEUANGAN tidak boleh membaca berkas pengajuan melalui jalur verifikasi")
	}
}
