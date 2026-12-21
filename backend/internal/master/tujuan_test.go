package master

import (
	"os"
	"strings"
	"testing"
)

// Tujuan Penggunaan: teks bebas di section Data Pinjaman pengajuan (permintaan Mich, 2026-12-19).
func TestTujuanPenggunaan(t *testing.T) {
	mux, c := setupBerkas(t)
	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", `{"nopen":"777","nama_pensiunan":"Tuti","tujuan_penggunaan":"Renovasi rumah"}`)
	kode := regexpKodePengajuan(t, rec.Body.String())
	baris, _ := testStoreDari(mux, c["admin"], kode)
	if baris["tujuan_penggunaan"] != "Renovasi rumah" {
		t.Errorf("tujuan penggunaan tidak tersimpan: %v", baris["tujuan_penggunaan"])
	}
	skema, err := os.ReadFile("../db/schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(skema), "ADD COLUMN IF NOT EXISTS tujuan_penggunaan TEXT") {
		t.Error("kolom tujuan_penggunaan belum ada di schema.sql")
	}
}
