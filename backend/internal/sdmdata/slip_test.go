package sdmdata

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/master"
)

func TestSubmitPeriodeGaji(t *testing.T) {
	forEachStore(t, testSubmitPeriodeGaji)
}

func testSubmitPeriodeGaji(t *testing.T, users auth.Users, store Store, mstore master.Repo) {
	e := setup(t, users, store, mstore)
	bukaPeriodeGaji(t, e, `{"tahun":2026,"bulan":12}`)
	// Periode yang sama tidak boleh dibuat dua kali.
	expect(t, e.do("msdm", "POST", "/api/sdm/periode", `{"tahun":2026,"bulan":12}`), http.StatusConflict, "periode ganda")
	expect(t, e.do("msdm", "POST", "/api/sdm/periode", `{"tahun":2026,"bulan":13}`), http.StatusBadRequest, "bulan salah")

	budi := e.kode["keu"]
	expect(t, e.do("msdm", "PUT", "/api/sdm/gaji/"+budi, `{"total":5500000}`), http.StatusOK, "set gaji")
	expect(t, e.do("msdm", "PUT", "/api/sdm/periode-gaji/"+budi+"?periode=2026-12", `{"bonus":100000}`), http.StatusOK, "set bonus")

	// Sebelum submit belum ada slip.
	var slipAwal struct {
		Status string `json:"status"`
		Rows   []Slip `json:"rows"`
	}
	rec := e.do("msdm", "GET", "/api/sdm/slip?periode=2026-12", "")
	expect(t, rec, http.StatusOK, "slip sebelum submit")
	if err := json.Unmarshal(rec.Body.Bytes(), &slipAwal); err != nil {
		t.Fatal(err)
	}
	if slipAwal.Status != StatusPeriodeDraf || len(slipAwal.Rows) != 0 {
		t.Fatalf("sebelum submit: status %q, slip %d; mau draf dan 0", slipAwal.Status, len(slipAwal.Rows))
	}

	expect(t, e.do("msdm", "POST", "/api/sdm/periode/2026-12/submit", ""), http.StatusOK, "submit")
	expect(t, e.do("msdm", "POST", "/api/sdm/periode/2026-12/submit", ""), http.StatusConflict, "submit kedua")
	expect(t, e.do("msdm", "PUT", "/api/sdm/periode-gaji/"+budi+"?periode=2026-12", `{"bonus":1}`), http.StatusConflict, "ubah setelah submit")

	// Gaji master boleh berubah, tetapi slip yang sudah dibuat tetap.
	expect(t, e.do("msdm", "PUT", "/api/sdm/gaji/"+budi, `{"total":9000000}`), http.StatusOK, "ubah gaji setelah submit")

	var slip struct {
		Status string `json:"status"`
		Rows   []Slip `json:"rows"`
	}
	rec = e.do("msdm", "GET", "/api/sdm/slip?periode=2026-12", "")
	expect(t, rec, http.StatusOK, "lihat slip")
	if err := json.Unmarshal(rec.Body.Bytes(), &slip); err != nil {
		t.Fatal(err)
	}
	if slip.Status != StatusPeriodeSubmit || len(slip.Rows) == 0 {
		t.Fatalf("setelah submit: status %q, slip %d", slip.Status, len(slip.Rows))
	}
	found := false
	for _, s := range slip.Rows {
		if s.Kode != budi {
			continue
		}
		found = true
		if s.GajiPokok != 3575000 || s.Bonus != 100000 || s.GajiBersih != 5600000 {
			t.Fatalf("slip keu salah: %+v (mau pokok 3575000, bonus 100000, bersih 5600000)", s)
		}
	}
	if !found {
		t.Fatalf("slip karyawan %s tidak ada", budi)
	}
}

func TestSlipSaya(t *testing.T) {
	forEachStore(t, testSlipSaya)
}

func testSlipSaya(t *testing.T, users auth.Users, store Store, mstore master.Repo) {
	e := setup(t, users, store, mstore)
	// Akun keu (terhubung ke Budi) mendapat sub-role Karyawan agar bisa melihat slipnya sendiri.
	if err := users.SetSubRole("keu", auth.SubRoleKaryawan); err != nil {
		t.Fatal(err)
	}
	bukaPeriodeGaji(t, e, `{"tahun":2026,"bulan":12}`)
	expect(t, e.do("msdm", "PUT", "/api/sdm/gaji/"+e.kode["keu"], `{"total":5500000}`), http.StatusOK, "set gaji keu")
	expect(t, e.do("msdm", "PUT", "/api/sdm/gaji/"+e.kode["sdm1"], `{"total":4000000}`), http.StatusOK, "set gaji sdm1")
	expect(t, e.do("msdm", "POST", "/api/sdm/periode/2026-12/submit", ""), http.StatusOK, "submit")

	// Karyawan hanya melihat slip miliknya sendiri.
	var out struct {
		Rows []Slip `json:"rows"`
	}
	rec := e.do("keu", "GET", "/api/slip/saya", "")
	expect(t, rec, http.StatusOK, "keu lihat slip")
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Rows) != 1 || out.Rows[0].Kode != e.kode["keu"] {
		t.Fatalf("slip keu: %+v; mau satu slip milik keu", out.Rows)
	}

	// Akun tanpa data karyawan tidak mendapat slip apa pun.
	expect(t, e.do("admin", "GET", "/api/slip/saya", ""), http.StatusNotFound, "admin tanpa karyawan")
}
