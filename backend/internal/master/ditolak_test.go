package master

import "testing"

// Filter tahap: SLIK ditolak = status SLIK Reject; Approval ditolak = ditolak_tahap approval.
func TestSaringDitolak(t *testing.T) {
	rows := []Row{
		{"kode": "PGJ-0001", "status_slik": "Reject"},
		{"kode": "PGJ-0002", "status_slik": "OKE"},
		{"kode": "PGJ-0003", "ditolak_tahap": "approval"},
		{"kode": "PGJ-0004", "ditolak_tahap": "verifikasi"},
		{"kode": "PGJ-0005"},
	}
	kodeOf := func(out []Row) []string {
		var k []string
		for _, r := range out {
			k = append(k, teksBaris(r, "kode"))
		}
		return k
	}
	if got := kodeOf(saringDitolak(rows, "slik")); len(got) != 1 || got[0] != "PGJ-0001" {
		t.Errorf("slik: %v, seharusnya [PGJ-0001]", got)
	}
	if got := kodeOf(saringDitolak(rows, "approval")); len(got) != 1 || got[0] != "PGJ-0003" {
		t.Errorf("approval: %v, seharusnya [PGJ-0003]", got)
	}
	if got := saringDitolak(rows, "lain"); len(got) != 0 {
		t.Errorf("tahap tidak dikenal harus kosong, dapat %d", len(got))
	}
}

// Lewat HTTP: Role Bank ditolak di kedua endpoint; role yang punya submenu Pelayanan diizinkan.
func TestDaftarDitolakAksesPerSubmenu(t *testing.T) {
	mux, c := setupBerkas(t)
	for _, tahap := range []string{"slik", "approval"} {
		url := "/api/pengajuan/ditolak?tahap=" + tahap
		for _, bank := range []string{"bank", "ubank"} {
			if rec := do(mux, c[bank], "GET", url, ""); rec.Code != 403 {
				t.Errorf("%s (%s) harus ditolak 403, dapat %d %s", bank, tahap, rec.Code, rec.Body)
			}
		}
		for _, boleh := range []string{"admin", "abs1"} {
			if rec := do(mux, c[boleh], "GET", url, ""); rec.Code != 200 {
				t.Errorf("%s (%s) harus diizinkan 200, dapat %d %s", boleh, tahap, rec.Code, rec.Body)
			}
		}
	}
	if rec := do(mux, c["admin"], "GET", "/api/pengajuan/ditolak?tahap=xxx", ""); rec.Code != 400 {
		t.Errorf("tahap tidak dikenal harus 400, dapat %d", rec.Code)
	}
}
