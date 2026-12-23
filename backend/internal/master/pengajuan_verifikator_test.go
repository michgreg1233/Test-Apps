package master

import "testing"

// Akun Staff Verifikator (operasional/daftar-verifikasi) boleh MEMBACA daftar pengajuan,
// tetapi tidak boleh menulis. Akun lain tanpa kunci itu tetap ditolak.
func TestVerifikatorBacaPengajuanTidakTulis(t *testing.T) {
	mux, c := setupBerkas(t)

	if rec := do(mux, c["verif"], "GET", "/api/master/pengajuan", ""); rec.Code != 200 {
		t.Errorf("verifikator harus bisa membaca pengajuan (200), dapat %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, c["verif"], "POST", "/api/master/pengajuan", `{"nopen":"1","nama_pensiunan":"A"}`); rec.Code != 403 {
		t.Errorf("verifikator tidak boleh menambah pengajuan (403), dapat %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, c["verif"], "PUT", "/api/master/pengajuan/PGJ-0001", `{"nopen":"2","nama_pensiunan":"B"}`); rec.Code != 403 {
		t.Errorf("verifikator tidak boleh mengubah pengajuan (403), dapat %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, c["verif"], "DELETE", "/api/master/pengajuan/PGJ-0001", ""); rec.Code != 403 {
		t.Errorf("verifikator tidak boleh menghapus pengajuan (403), dapat %d %s", rec.Code, rec.Body)
	}
	// Verifikator tidak mendapat akses ke entity lain.
	if rec := do(mux, c["verif"], "GET", "/api/master/bank", ""); rec.Code != 403 {
		t.Errorf("verifikator tidak boleh membaca bank (403), dapat %d", rec.Code)
	}
}

// Role lain yang tidak punya kunci pengajuan maupun Daftar Verifikasi tetap ditolak.
func TestRoleTanpaKunciTetapDitolak(t *testing.T) {
	mux, c := setupBerkas(t)
	for _, u := range []string{"keu", "ubank"} {
		if rec := do(mux, c[u], "GET", "/api/master/pengajuan", ""); rec.Code != 403 {
			t.Errorf("%s harus ditolak membaca pengajuan (403), dapat %d", u, rec.Code)
		}
	}
	// Admin Bisnis (punya pelayanan/*) tetap bisa membaca dan menulis seperti sebelumnya.
	if rec := do(mux, c["abs1"], "GET", "/api/master/pengajuan", ""); rec.Code != 200 {
		t.Errorf("admin bisnis harus bisa membaca pengajuan (200), dapat %d", rec.Code)
	}
}
