package master

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Hasil simulasi disimpan di pengajuan sebagai kolom sim_ (keputusan Mich, 2026-12-19).
// Tes ini memastikan semua kolom sim_ bisa disimpan dan dibaca lagi, dan sesuai dengan schema.sql.
func TestSimulasiTersimpanDiPengajuan(t *testing.T) {
	mux, c := setupBerkas(t)
	isi := map[string]any{"nopen": "555", "nama_pensiunan": "Ratna"}
	harapan := map[string]string{}
	for _, k := range kolomSimulasi {
		nilai := "nilai " + k
		if k == "sim_rekomendasi" {
			nilai = strings.Repeat("r", 1000) // daftar JSON bisa lebih panjang dari isian teks biasa
		}
		isi[k] = nilai
		harapan[k] = nilai
	}
	body, err := json.Marshal(isi)
	if err != nil {
		t.Fatal(err)
	}
	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", string(body))
	if rec.Code != 201 {
		t.Fatalf("buat pengajuan dengan snapshot simulasi harus 201, dapat %d %s", rec.Code, rec.Body)
	}
	kode := regexpKodePengajuan(t, rec.Body.String())
	baris, err := testStoreDari(mux, c["admin"], kode)
	if err != nil || baris == nil {
		t.Fatalf("pengajuan tidak terbaca: %v", err)
	}
	for k, want := range harapan {
		if baris[k] != want {
			t.Errorf("%s tidak tersimpan: dapat %v", k, baris[k])
		}
	}
}

// Pengajuan tanpa snapshot simulasi: kolom sim_ dibiarkan kosong.
func TestSimulasiKosongTanpaSnapshot(t *testing.T) {
	mux, c := setupBerkas(t)
	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", `{"nopen":"556","nama_pensiunan":"Yuli"}`)
	kode := regexpKodePengajuan(t, rec.Body.String())
	baris, _ := testStoreDari(mux, c["admin"], kode)
	for _, k := range kolomSimulasi {
		if v, ada := baris[k]; ada && v != nil && v != "" {
			t.Errorf("%s harus kosong tanpa snapshot, dapat %v", k, v)
		}
	}
}

// Setiap kolom sim_ harus ada di schema.sql, supaya database yang sudah berjalan ikut menambah kolomnya.
func TestKolomSimulasiAdaDiSkema(t *testing.T) {
	skema, err := os.ReadFile("../db/schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range kolomSimulasi {
		if !strings.Contains(string(skema), "ADD COLUMN IF NOT EXISTS "+k+" TEXT") {
			t.Errorf("kolom %s belum ada di schema.sql", k)
		}
	}
}
