package master

import (
	"regexp"
	"strings"
	"testing"
)

// Unit pelayanan ditampilkan namanya (bukan kodenya) di daftar master: pengajuan dan account officer.
// Simpan tetap memakai kode unit (permintaan Mich, 2026-12-19).
func TestUnitNamaDiDaftarMaster(t *testing.T) {
	mux, c := setupBerkas(t)
	area := do(mux, c["admin"], "POST", "/api/master/area-pelayanan", `{"nama":"Area Namanya"}`)
	kodeArea := regexp.MustCompile(`"kode":"([A-Z0-9-]+)"`).FindStringSubmatch(area.Body.String())
	if area.Code != 201 || kodeArea == nil {
		t.Fatalf("buat area harus 201 dengan kode, dapat %d %s", area.Code, area.Body)
	}
	unit := do(mux, c["admin"], "POST", "/api/master/unit-pelayanan", `{"nama":"Unit Namanya","area":"`+kodeArea[1]+`","status":"ACTIVE"}`)
	m := regexp.MustCompile(`"kode":"([A-Z0-9-]+)"`).FindStringSubmatch(unit.Body.String())
	if unit.Code != 201 || m == nil {
		t.Fatalf("buat unit harus 201 dengan kode, dapat %d %s", unit.Code, unit.Body)
	}
	kodeUnit := m[1]

	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", `{"nopen":"1","nama_pensiunan":"A","unit_pelayanan":"`+kodeUnit+`"}`)
	kode := regexpKodePengajuan(t, rec.Body.String())
	baris, _ := testStoreDari(mux, c["admin"], kode)
	if baris["unit_pelayanan"] != kodeUnit {
		t.Errorf("unit_pelayanan harus tetap kode unit, dapat %v", baris["unit_pelayanan"])
	}
	if baris["unit_pelayanan_nama"] != "Unit Namanya" {
		t.Errorf("unit_pelayanan_nama harus nama unit, dapat %v", baris["unit_pelayanan_nama"])
	}

	ao := do(mux, c["admin"], "POST", "/api/master/account-officer", `{"nama":"AO Uji","cabang":"`+kodeUnit+`"}`)
	if ao.Code != 201 {
		t.Fatalf("buat AO harus 201, dapat %d %s", ao.Code, ao.Body)
	}
	daftarAO := do(mux, c["admin"], "GET", "/api/master/account-officer", "")
	if !strings.Contains(daftarAO.Body.String(), `"cabang_nama":["Unit Namanya"]`) {
		t.Errorf("daftar account officer harus memuat cabang_nama berisi nama cabang: %s", daftarAO.Body)
	}
}
