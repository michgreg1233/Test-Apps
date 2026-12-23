package master

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
)

// regexpKodePengajuan mengambil kode PGJ-xxxx dari respons buat pengajuan.
func regexpKodePengajuan(t *testing.T, body string) string {
	t.Helper()
	m := regexp.MustCompile(`"kode":"(PGJ-[0-9]+)"`).FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("kode pengajuan tidak ada: %s", body)
	}
	return m[1]
}

// approveTes menandai pengajuan lengkap (Pelengkapan Data / Berkas) supaya masuk Daftar SLIK.
func approveTes(t *testing.T, mux *http.ServeMux, c *http.Cookie, kode string) {
	t.Helper()
	rec := do(mux, c, "POST", "/api/pelengkapan/"+kode+"/approve", `{"catatan":"Berkas lengkap (tes)"}`)
	if rec.Code != 200 {
		t.Fatalf("approve pengajuan harus 200, dapat %d %s", rec.Code, rec.Body)
	}
}

// testStoreDari membaca baris pengajuan dari daftar master (sebagai admin) untuk memeriksa hasilnya.
func testStoreDari(mux *http.ServeMux, c *http.Cookie, kode string) (map[string]any, error) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/master/pengajuan", nil)
	req.AddCookie(c)
	mux.ServeHTTP(rec, req)
	var hasil struct {
		Rows []map[string]any `json:"rows"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &hasil); err != nil {
		return nil, err
	}
	for _, r := range hasil.Rows {
		if r["kode"] == kode {
			return r, nil
		}
	}
	return nil, nil
}

// Aturan hasil SLIK (Mich, 2026-12-19): Pass masuk approval bank dan menunggu komite koperasi;
// Reject menunggu pilihan Direvisi atau Dihapus di Daftar Pengajuan (Mich yang memilih).
func TestRencanaSlikPass(t *testing.T) {
	pada := time.Date(2026, 12, 19, 4, 0, 0, 0, time.UTC)
	ubahan, riwayat, err := rencanaSlik(HasilSlik{Status: "Pass", Keterangan: "Lolos", Pemeriksa: "bank1", Pada: pada}, "slik.pdf")
	if err != nil {
		t.Fatalf("Pass harus valid: %v", err)
	}
	if ubahan.StatusSlik != "Pass" || ubahan.TaskAktif != "approval.bank" || ubahan.StatusTask != "Menunggu komite" {
		t.Fatalf("Pass harus masuk approval.bank menunggu komite: %+v", ubahan)
	}
	if ubahan.TanggalTaskMasuk == nil || !ubahan.TanggalTaskMasuk.Equal(pada) {
		t.Fatalf("tanggal task masuk harus sama dengan waktu pemeriksaan")
	}
	if len(riwayat) != 2 {
		t.Fatalf("Pass harus menulis 2 baris riwayat (SLIK selesai dan approval bank), dapat %d", len(riwayat))
	}
	if riwayat[0].Action != "slik" || riwayat[0].CompletedAt == nil {
		t.Errorf("baris pertama harus pemeriksaan SLIK yang selesai: %+v", riwayat[0])
	}
	if riwayat[1].Action != "approval.bank" || riwayat[1].CompletedAt != nil || riwayat[1].Status != "Menunggu komite" {
		t.Errorf("baris kedua harus approval bank yang belum selesai: %+v", riwayat[1])
	}
}

func TestRencanaSlikReject(t *testing.T) {
	pada := time.Date(2026, 12, 19, 4, 0, 0, 0, time.UTC)
	ubahan, riwayat, err := rencanaSlik(HasilSlik{Status: "Reject", Keterangan: "Ada tunggakan", Pemeriksa: "bank1", Pada: pada}, "slik.pdf")
	if err != nil {
		t.Fatalf("Reject harus valid: %v", err)
	}
	if ubahan.TaskAktif != "" || ubahan.TanggalTaskMasuk != nil {
		t.Errorf("Reject tidak boleh masuk approval bank: %+v", ubahan)
	}
	if ubahan.StatusTask != "Menunggu keputusan" {
		t.Errorf("Reject harus menunggu keputusan Direvisi atau Dihapus, dapat %q", ubahan.StatusTask)
	}
	if len(riwayat) != 1 || riwayat[0].CompletedAt == nil {
		t.Errorf("Reject harus menulis 1 baris riwayat SLIK yang selesai: %+v", riwayat)
	}
}

func TestRencanaSlikTidakValid(t *testing.T) {
	pada := time.Now()
	if _, _, err := rencanaSlik(HasilSlik{Status: "Ragu", Keterangan: "x", Pada: pada}, "slik.pdf"); err == nil {
		t.Error("status selain Pass dan Reject harus ditolak")
	}
	if _, _, err := rencanaSlik(HasilSlik{Status: "Pass", Keterangan: "  ", Pada: pada}, "slik.pdf"); err == nil {
		t.Error("keterangan wajib diisi")
	}
}

func TestSimpanSlikHttp(t *testing.T) {
	mux, c := setupBerkas(t)
	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", `{"nopen":"123","nama_pensiunan":"Siti"}`)
	kode := regexpKodePengajuan(t, rec.Body.String())
	approveTes(t, mux, c["admin"], kode) // pengajuan baru masuk Pelengkapan dulu; Approve mengirimnya ke Daftar SLIK
	path := "/api/slik/pengajuan/" + kode

	// Tanpa berkas hasil SLIK, simpan ditolak.
	if r := do(mux, c["bank"], "PUT", path, `{"status":"Pass","keterangan":"Lolos"}`); r.Code != 400 {
		t.Errorf("simpan tanpa berkas SLIK harus 400, dapat %d %s", r.Code, r.Body)
	}
	if r := unggah(mux, c["bank"], "/api/master/pengajuan/"+kode+"/berkas/hasil_slik", "hasil_slik.pdf", pdfContoh); r.Code != 200 {
		t.Fatalf("unggah SLIK harus 200, dapat %d", r.Code)
	}

	if r := do(mux, c["keu"], "PUT", path, `{"status":"Pass","keterangan":"Lolos"}`); r.Code != 403 {
		t.Errorf("KEUANGAN tidak boleh menyimpan hasil SLIK, dapat %d", r.Code)
	}
	if r := do(mux, c["bank"], "PUT", path, `{"status":"Ragu","keterangan":"Lolos"}`); r.Code != 400 {
		t.Errorf("status tidak valid harus 400, dapat %d", r.Code)
	}

	daftar := do(mux, c["bank"], "GET", "/api/slik/pengajuan", "")
	if daftar.Code != 200 || !strings.Contains(daftar.Body.String(), kode) {
		t.Fatalf("daftar SLIK untuk Admin Bank harus memuat pengajuan yang belum diperiksa: %d %s", daftar.Code, daftar.Body)
	}
	if r := do(mux, c["keu"], "GET", "/api/slik/pengajuan", ""); r.Code != 403 {
		t.Errorf("KEUANGAN tidak boleh melihat daftar SLIK, dapat %d", r.Code)
	}

	if r := do(mux, c["bank"], "PUT", path, `{"status":"Pass","keterangan":"Lolos"}`); r.Code != 200 {
		t.Fatalf("simpan Pass harus 200, dapat %d %s", r.Code, r.Body)
	}
	if r := do(mux, c["bank"], "PUT", path, `{"status":"Reject","keterangan":"Ubah"}`); r.Code != 409 {
		t.Errorf("pengajuan yang sudah diperiksa harus 409, dapat %d", r.Code)
	}
	// Pengajuan yang sudah punya hasil SLIK keluar dari daftar SLIK (permintaan Mich, 2026-12-19).
	daftar = do(mux, c["bank"], "GET", "/api/slik/pengajuan", "")
	if cariBarisSlik(t, daftar.Body.String(), kode) != nil {
		t.Errorf("pengajuan yang sudah punya hasil SLIK tidak boleh tampil di daftar SLIK: %s", daftar.Body)
	}
}

// cariBarisSlik mengambil satu baris dari respons daftar SLIK (array JSON), atau nil bila tidak ada.
func cariBarisSlik(t *testing.T, body, kode string) map[string]any {
	t.Helper()
	var rows []map[string]any
	if err := json.Unmarshal([]byte(body), &rows); err != nil {
		t.Fatalf("respons daftar SLIK bukan array JSON: %v %s", err, body)
	}
	for _, r := range rows {
		if r["kode"] == kode {
			return r
		}
	}
	return nil
}

// Kolom Unit Pelayanan di daftar SLIK menampilkan nama unit, bukan kodenya (permintaan Mich, 2026-12-19).
func TestDaftarSlikNamaUnit(t *testing.T) {
	mux, c := setupBerkas(t)
	unit := do(mux, c["admin"], "POST", "/api/master/unit-pelayanan", `{"nama":"Unit Cempaka Pusat","status":"INACTIVE"}`)
	kodeUnit := regexp.MustCompile(`"kode":"([A-Z0-9-]+)"`).FindStringSubmatch(unit.Body.String())
	if unit.Code != 201 || kodeUnit == nil {
		t.Fatalf("buat unit harus 201 dengan kode, dapat %d %s", unit.Code, unit.Body)
	}
	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", `{"nopen":"321","nama_pensiunan":"Eka","unit_pelayanan":"`+kodeUnit[1]+`"}`)
	kode := regexpKodePengajuan(t, rec.Body.String())
	approveTes(t, mux, c["admin"], kode) // pengajuan baru masuk Pelengkapan dulu; Approve mengirimnya ke Daftar SLIK
	baris := cariBarisSlik(t, do(mux, c["bank"], "GET", "/api/slik/pengajuan", "").Body.String(), kode)
	if baris == nil || baris["unit_pelayanan"] != "Unit Cempaka Pusat" {
		t.Errorf("unit pelayanan harus berupa nama unit, dapat %v", baris)
	}
}

// Kolom daftar SLIK: tanggal akad, status permohonan, dan kolom flagging ikut dikirim (kosong bila belum ada datanya).
func TestDaftarSlikKolom(t *testing.T) {
	mux, c := setupBerkas(t)
	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", `{"nopen":"789","nama_pensiunan":"Dewi","tanggal_akad":"2026-12-20"}`)
	kode := regexpKodePengajuan(t, rec.Body.String())
	approveTes(t, mux, c["admin"], kode) // pengajuan baru masuk Pelengkapan dulu; Approve mengirimnya ke Daftar SLIK
	daftar := do(mux, c["bank"], "GET", "/api/slik/pengajuan", "")
	baris := cariBarisSlik(t, daftar.Body.String(), kode)
	if baris == nil {
		t.Fatalf("pengajuan baru harus tampil di daftar SLIK: %s", daftar.Body)
	}
	if baris["tanggal_akad"] != "2026-12-20" {
		t.Errorf("tanggal akad tidak terkirim: %v", baris["tanggal_akad"])
	}
	if baris["status"] != "Diajukan" {
		t.Errorf("status permohonan harus Diajukan, dapat %v", baris["status"])
	}
	for _, k := range []string{"alur_terakhir", "riwayat_task", "sudah_diperiksa", "status_flagging", "tanggal_update_flagging", "unit_pelayanan", "tenor", "status_task"} {
		if _, ada := baris[k]; !ada {
			t.Errorf("kolom %s harus ada di respons daftar SLIK", k)
		}
	}
	if baris["sudah_diperiksa"] != false || baris["alur_terakhir"] != "" {
		t.Errorf("pengajuan baru belum punya hasil SLIK dan alur: %v", baris)
	}
}

func TestSimpanSlikRejectHttp(t *testing.T) {
	mux, c := setupBerkas(t)
	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", `{"nopen":"456","nama_pensiunan":"Budi"}`)
	kode := regexpKodePengajuan(t, rec.Body.String())
	approveTes(t, mux, c["admin"], kode) // pengajuan baru masuk Pelengkapan dulu; Approve mengirimnya ke Daftar SLIK
	unggah(mux, c["bank"], "/api/master/pengajuan/"+kode+"/berkas/hasil_slik", "hasil_slik.pdf", pdfContoh)
	if r := do(mux, c["bank"], "PUT", "/api/slik/pengajuan/"+kode, `{"status":"Reject","keterangan":"Ada tunggakan"}`); r.Code != 200 {
		t.Fatalf("simpan Reject harus 200, dapat %d %s", r.Code, r.Body)
	}
	list, _ := testStoreDari(mux, c["admin"], kode)
	if list["status_slik"] != "Reject" || list["status_task"] != "Menunggu keputusan" {
		t.Errorf("baris pengajuan setelah Reject tidak sesuai: %v", list)
	}
}

// Created At pengajuan berisi tanggal dan jam pembuatan (permintaan Mich, 2026-12-19).
func TestCreatedAtPengajuan(t *testing.T) {
	mux, c := setupBerkas(t)
	awal := time.Now().Add(-time.Second)
	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", `{"nopen":"654","nama_pensiunan":"Gita"}`)
	kode := regexpKodePengajuan(t, rec.Body.String())
	approveTes(t, mux, c["admin"], kode) // pengajuan baru masuk Pelengkapan dulu; Approve mengirimnya ke Daftar SLIK
	baris, _ := testStoreDari(mux, c["admin"], kode)
	s, ok := baris["created_at"].(string)
	if !ok || s == "" {
		t.Fatalf("created_at harus terisi saat pengajuan dibuat, dapat %v", baris["created_at"])
	}
	waktu, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatalf("created_at harus berformat RFC3339 (dengan jam), dapat %q: %v", s, err)
	}
	if waktu.Before(awal) {
		t.Errorf("created_at terlalu lama: %v", waktu)
	}
	daftar := cariBarisSlik(t, do(mux, c["bank"], "GET", "/api/slik/pengajuan", "").Body.String(), kode)
	if daftar == nil || daftar["created_at"] != s {
		t.Errorf("daftar SLIK harus memuat created_at yang sama: %v", daftar)
	}
}

// Berkas SLIK dari pengajuan (slik) dan file hasil SLIK (hasil_slik) disimpan terpisah (permintaan Mich, 2026-12-19).
// Menyimpan hasil tidak boleh menimpa berkas SLIK pengajuan.
func TestHasilSlikTerpisahDariBerkasSlik(t *testing.T) {
	mux, c := setupBerkas(t)
	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", `{"nopen":"777","nama_pensiunan":"Hana"}`)
	kode := regexpKodePengajuan(t, rec.Body.String())
	approveTes(t, mux, c["admin"], kode) // pengajuan baru masuk Pelengkapan dulu; Approve mengirimnya ke Daftar SLIK
	base := "/api/master/pengajuan/" + kode + "/berkas/"
	simpan := "/api/slik/pengajuan/" + kode
	if r := unggah(mux, c["bank"], base+"slik", "slik.pdf", pdfContoh); r.Code != 200 {
		t.Fatalf("unggah berkas SLIK pengajuan harus 200, dapat %d", r.Code)
	}
	// Berkas SLIK pengajuan saja belum cukup untuk menyimpan hasil.
	if r := do(mux, c["bank"], "PUT", simpan, `{"status":"Pass","keterangan":"Lolos"}`); r.Code != 400 {
		t.Errorf("tanpa file hasil SLIK, simpan harus 400, dapat %d", r.Code)
	}
	hasil := []byte("%PDF-1.4\n% hasil\n")
	if r := unggah(mux, c["bank"], base+"hasil_slik", "hasil.pdf", hasil); r.Code != 200 {
		t.Fatalf("unggah file hasil SLIK harus 200, dapat %d", r.Code)
	}
	if r := do(mux, c["bank"], "PUT", simpan, `{"status":"Pass","keterangan":"Lolos"}`); r.Code != 200 {
		t.Fatalf("simpan hasil harus 200, dapat %d %s", r.Code, r.Body)
	}
	slik := do(mux, c["bank"], "GET", base+"slik", "")
	if !strings.Contains(slik.Body.String(), "% contoh") {
		t.Errorf("berkas SLIK pengajuan tertimpa oleh hasil: %q", slik.Body.String())
	}
	baris, _ := testStoreDari(mux, c["admin"], kode)
	if baris["file_hasil_slik"] != "hasil_slik.pdf" {
		t.Errorf("file_hasil_slik harus menunjuk file hasil, dapat %v", baris["file_hasil_slik"])
	}
}

// Nama Debitur di daftar SLIK memakai Nama Sesuai KTP (nama_ktp), sama dengan Daftar Pengajuan.
func TestDaftarSlikNamaKtp(t *testing.T) {
	mux, c := setupBerkas(t)
	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", `{"nopen":"111","nama_pensiunan":"Pensiun Nama","nama_ktp":"Nama Di KTP"}`)
	kode := regexpKodePengajuan(t, rec.Body.String())
	approveTes(t, mux, c["admin"], kode) // pengajuan baru masuk Pelengkapan dulu; Approve mengirimnya ke Daftar SLIK
	baris := cariBarisSlik(t, do(mux, c["bank"], "GET", "/api/slik/pengajuan", "").Body.String(), kode)
	if baris == nil || baris["nama_ktp"] != "Nama Di KTP" {
		t.Errorf("daftar SLIK harus memuat nama_ktp, dapat %v", baris)
	}
}
