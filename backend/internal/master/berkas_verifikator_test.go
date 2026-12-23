package master

import (
	"strings"
	"testing"
)

// Akun Staff Verifikator boleh MEMBACA daftar dan berkas pengajuan (popup Periksa),
// tetapi tidak boleh mengunggah, mengganti nama, atau menghapus berkas.
func TestVerifikatorBacaBerkasTidakTulis(t *testing.T) {
	mux, c := setupBerkas(t)
	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", `{"nopen":"777","nama_pensiunan":"Berkas Uji"}`)
	kode := regexpKodePengajuan(t, rec.Body.String())

	daftar := do(mux, c["verif"], "GET", "/api/master/pengajuan/"+kode+"/berkas", "")
	if daftar.Code != 200 {
		t.Fatalf("verifikator harus bisa membaca daftar berkas (200), dapat %d %s", daftar.Code, daftar.Body)
	}
	if !strings.Contains(daftar.Body.String(), `"slik"`) {
		t.Errorf("daftar berkas untuk verifikator harus memuat entri slik: %s", daftar.Body)
	}

	if rec := do(mux, c["verif"], "PUT", "/api/master/pengajuan/"+kode+"/berkas/slik", ""); rec.Code != 403 {
		t.Errorf("verifikator tidak boleh mengunggah berkas (403), dapat %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, c["verif"], "DELETE", "/api/master/pengajuan/"+kode+"/berkas/slik", ""); rec.Code != 403 {
		t.Errorf("verifikator tidak boleh menghapus berkas (403), dapat %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, c["verif"], "PUT", "/api/master/pengajuan/"+kode+"/berkas/slik/nama", `{"nama":"baru.pdf"}`); rec.Code != 403 {
		t.Errorf("verifikator tidak boleh mengganti nama berkas (403), dapat %d %s", rec.Code, rec.Body)
	}
}

// Role lain yang tidak punya kunci pengajuan, Daftar SLIK, atau Daftar Verifikasi tetap ditolak.
func TestRoleTanpaKunciTidakBisaBacaBerkas(t *testing.T) {
	mux, c := setupBerkas(t)
	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", `{"nopen":"778","nama_pensiunan":"Uji Akses"}`)
	kode := regexpKodePengajuan(t, rec.Body.String())
	if rec := do(mux, c["keu"], "GET", "/api/master/pengajuan/"+kode+"/berkas", ""); rec.Code != 403 {
		t.Errorf("keu harus ditolak membaca daftar berkas (403), dapat %d", rec.Code)
	}
	// User Bank hanya melihat berkas SLIK (pembiayaan/daftar-slik), bukan berkas pengajuan.
	ubank := do(mux, c["ubank"], "GET", "/api/master/pengajuan/"+kode+"/berkas", "")
	if ubank.Code != 200 {
		t.Fatalf("user bank harus bisa membaca daftar SLIK (200), dapat %d", ubank.Code)
	}
	if strings.Contains(ubank.Body.String(), `"wawancara"`) {
		t.Errorf("user bank tidak boleh melihat berkas pengajuan: %s", ubank.Body)
	}
}
