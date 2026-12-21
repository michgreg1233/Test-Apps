package sdmdata

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/koperasi-cempaka/backend/internal/absensi"
	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/db"
	"github.com/koperasi-cempaka/backend/internal/master"
)

// forEachStore: memori, dan PostgreSQL bila TEST_DATABASE_URL diisi
// (isi tabel akan DIHAPUS, pakai database khusus tes).
func forEachStore(t *testing.T, fn func(t *testing.T, users auth.Users, store Store, mstore master.Repo)) {
	t.Run("memori", func(t *testing.T) { fn(t, auth.NewUserStore(), NewMemStore(), master.NewStore()) })
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		return
	}
	t.Run("postgres", func(t *testing.T) {
		pool, err := db.Open(url)
		if err != nil {
			t.Fatal(err)
		}
		defer pool.Close()
		if err := db.Migrate(pool); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(context.Background(), `TRUNCATE users, kode_urut, karyawan, absensi, lokasi_absensi, gaji_karyawan, gaji_periode, pengajuan_izin, perjalanan_dinas, perjalanan_dinas_bukti, gaji_periode_master, slip_gaji CASCADE`); err != nil {
			t.Fatal(err)
		}
		fn(t, auth.NewPGUsers(pool), NewPGStore(pool), master.NewPGStore(pool))
	})
}

type env struct {
	mux     *http.ServeMux
	cookies map[string]*http.Cookie
	kode    map[string]string // username karyawan -> kode karyawan
	absen   absensi.Store
}

func setup(t *testing.T, users auth.Users, store Store, mstore master.Repo) env {
	users.Create("admin", "rahasia1", "Admin", auth.RoleAdmin)
	users.Create("sdm1", "rahasia1", "Admin SDM", "ADMIN_SDM")
	users.Create("mgr", "rahasia1", "Manajer", "MANAJER")
	users.Create("keu", "rahasia1", "Keuangan", "KEUANGAN")
	users.Create("msdm", "rahasia1", "Manajer SDM", "MANAJER_SDM")

	// Karyawan: Budi (akun keu), Siti (tanpa akun), dan Ani (akun sdm1).
	kode := map[string]string{}
	for _, k := range []struct{ akun, nama string }{{"keu", "Budi"}, {"", "Siti"}, {"sdm1", "Ani"}} {
		row, err := mstore.Create("karyawan", map[string]string{
			"nama": k.nama, "nip": "NIP-" + k.nama, "jabatan": "Staf", "penempatan": "Pusat",
			"tanggal_masuk": "2025-01-01", "status": "Aktif",
		})
		if err != nil {
			t.Fatal(err)
		}
		id, _ := row["kode"].(string)
		if k.akun != "" {
			if err := mstore.SetAkun(id, k.akun); err != nil {
				t.Fatal(err)
			}
			kode[k.akun] = id
		}
		if k.nama == "Siti" {
			kode["siti"] = id
		}
	}

	h := auth.NewHandler(users, auth.NewManager("s", time.Hour, false))
	ab := absensi.NewMemStore()
	sh := NewHandler(store, mstore, ab)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", h.Login)
	mux.Handle("GET /api/sdm/gaji", h.Protect(http.HandlerFunc(sh.ListGaji)))
	mux.Handle("PUT /api/sdm/gaji/{kode}", h.Protect(http.HandlerFunc(sh.SetGaji)))
	mux.Handle("GET /api/sdm/gaji/{kode}/keterlambatan", h.Protect(http.HandlerFunc(sh.Keterlambatan)))
	mux.Handle("GET /api/sdm/periode-gaji", h.Protect(http.HandlerFunc(sh.ListPeriode)))
	mux.Handle("PUT /api/sdm/periode-gaji/{kode}", h.Protect(http.HandlerFunc(sh.SetPeriode)))
	mux.Handle("GET /api/sdm/periode", h.Protect(http.HandlerFunc(sh.ListPeriodeMaster)))
	mux.Handle("POST /api/sdm/periode", h.Protect(http.HandlerFunc(sh.CreatePeriodeMaster)))
	mux.Handle("POST /api/sdm/periode/{periode}/submit", h.Protect(http.HandlerFunc(sh.SubmitPeriode)))
	mux.Handle("GET /api/sdm/slip", h.Protect(http.HandlerFunc(sh.ListSlip)))
	mux.Handle("GET /api/slip/saya", h.Protect(http.HandlerFunc(sh.ListSlipSaya)))
	mux.Handle("GET /api/sdm/izin", h.Protect(http.HandlerFunc(sh.ListIzin)))
	mux.Handle("POST /api/sdm/izin", h.Protect(http.HandlerFunc(sh.CreateIzin)))
	mux.Handle("PUT /api/sdm/izin/{kode}/keputusan", h.Protect(http.HandlerFunc(sh.PutusIzin)))
	mux.Handle("GET /api/sdm/perjadin", h.Protect(http.HandlerFunc(sh.ListPerjadin)))
	mux.Handle("POST /api/sdm/perjadin", h.Protect(http.HandlerFunc(sh.CreatePerjadin)))
	mux.Handle("PUT /api/sdm/perjadin/{kode}/keputusan", h.Protect(http.HandlerFunc(sh.PutusPerjadin)))
	mux.Handle("POST /api/sdm/perjadin/{kode}/bukti", h.Protect(http.HandlerFunc(sh.UploadBukti)))
	mux.Handle("GET /api/sdm/perjadin/{kode}/bukti/{id}", h.Protect(http.HandlerFunc(sh.Bukti)))
	mux.Handle("GET /api/sdm/perjadin/{kode}/bukti.zip", h.Protect(http.HandlerFunc(sh.BuktiZip)))

	cookies := map[string]*http.Cookie{}
	for _, u := range []string{"admin", "sdm1", "mgr", "keu", "msdm"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/login", strings.NewReader(`{"username":"`+u+`","password":"rahasia1"}`)))
		cookies[u] = rec.Result().Cookies()[0]
	}
	return env{mux: mux, cookies: cookies, kode: kode, absen: ab}
}

func (e env) do(user, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.AddCookie(e.cookies[user])
	rec := httptest.NewRecorder()
	e.mux.ServeHTTP(rec, req)
	return rec
}

func expect(t *testing.T, rec *httptest.ResponseRecorder, want int, what string) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("%s: status %d, mau %d. body: %s", what, rec.Code, want, rec.Body.String())
	}
}

func TestGajiAkses(t *testing.T) {
	forEachStore(t, testGajiAkses)
}

func testGajiAkses(t *testing.T, users auth.Users, store Store, mstore master.Repo) {
	e := setup(t, users, store, mstore)
	for _, u := range []string{"keu", "mgr"} {
		expect(t, e.do(u, "GET", "/api/sdm/gaji", ""), http.StatusForbidden, u+" lihat gaji")
	}
	expect(t, e.do("keu", "PUT", "/api/sdm/gaji/"+e.kode["keu"], `{"gaji_pokok":1}`), http.StatusForbidden, "keu ubah gaji")

	rec := e.do("msdm", "GET", "/api/sdm/gaji", "")
	expect(t, rec, http.StatusOK, "admin sdm lihat gaji")
	var list struct {
		Rows []struct {
			Kode        string `json:"kode"`
			StatusKerja string `json:"status_kerja"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Rows) != 3 {
		t.Fatalf("daftar gaji harus memuat seluruh karyawan terdaftar (3), dapat %d", len(list.Rows))
	}
	for _, r := range list.Rows {
		if r.StatusKerja != "PKWT" {
			t.Fatalf("karyawan baru harus berstatus kerja PKWT secara default, dapat %q", r.StatusKerja)
		}
	}

	body := `{"total":5750000,"pkwt_awal":"2026-01-01","pkwt_akhir":"2026-12-31"}`
	expect(t, e.do("msdm", "PUT", "/api/sdm/gaji/"+e.kode["keu"], body), http.StatusOK, "manajer sdm ubah gaji (boleh)")
	expect(t, e.do("msdm", "PUT", "/api/sdm/gaji/"+e.kode["keu"], `{"total":-1}`), http.StatusBadRequest, "gaji negatif")
}

func TestKeterlambatanAkses(t *testing.T) {
	forEachStore(t, testKeterlambatanAkses)
}

func testKeterlambatanAkses(t *testing.T, users auth.Users, store Store, mstore master.Repo) {
	e := setup(t, users, store, mstore)
	path := "/api/sdm/gaji/" + e.kode["keu"] + "/keterlambatan?periode=2026-12"
	expect(t, e.do("keu", "GET", path, ""), http.StatusForbidden, "keu lihat keterlambatan")
	expect(t, e.do("msdm", "GET", "/api/sdm/gaji/"+e.kode["keu"]+"/keterlambatan?periode=2026-13", ""), http.StatusBadRequest, "periode salah")
	rec := e.do("msdm", "GET", path, "")
	expect(t, rec, http.StatusOK, "admin sdm lihat keterlambatan")
	var hasil struct {
		Dari            string `json:"dari"`
		Sampai          string `json:"sampai"`
		JumlahTerlambat int    `json:"jumlah_terlambat"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &hasil); err != nil {
		t.Fatal(err)
	}
	if hasil.Dari != "2026-12-01" || hasil.Sampai != "2026-12-31" {
		t.Fatalf("rentang periode 2026-12 salah: %s s/d %s", hasil.Dari, hasil.Sampai)
	}
}

func TestRentangPeriode(t *testing.T) {
	dari, sampai, err := RentangPeriode("2026-02")
	if err != nil || dari != "2026-02-01" || sampai != "2026-02-28" {
		t.Fatalf("Februari 2026: %s s/d %s, err %v", dari, sampai, err)
	}
	if _, _, err := RentangPeriode("12-2026"); err == nil {
		t.Fatal("format periode salah harus ditolak")
	}
}

func TestIzinAkses(t *testing.T) {
	forEachStore(t, testIzinAkses)
}

func testIzinAkses(t *testing.T, users auth.Users, store Store, mstore master.Repo) {
	e := setup(t, users, store, mstore)
	const body = `{"jenis":"Cuti","mulai":"2026-12-20","selesai":"2026-12-22","alasan":"Liburan keluarga"}`

	// Karyawan membuat pengajuan untuk dirinya sendiri.
	rec := e.do("keu", "POST", "/api/sdm/izin", body)
	expect(t, rec, http.StatusCreated, "keu buat izin")
	var dibuat struct {
		Kode string `json:"kode"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dibuat)
	if dibuat.Kode == "" {
		t.Fatalf("kode pengajuan kosong: %s", rec.Body.String())
	}
	expect(t, e.do("keu", "POST", "/api/sdm/izin", `{"jenis":"Liburan","mulai":"2026-12-20","selesai":"2026-12-21"}`), http.StatusBadRequest, "jenis tidak dikenal")
	expect(t, e.do("keu", "POST", "/api/sdm/izin", `{"jenis":"Sakit","mulai":"2026-12-22","selesai":"2026-12-20"}`), http.StatusBadRequest, "selesai sebelum mulai")

	// Admin SDM mengajukan untuk Siti (karyawan lain).
	expect(t, e.do("sdm1", "POST", "/api/sdm/izin", `{"karyawan":"`+e.kode["siti"]+`","jenis":"Sakit","mulai":"2026-12-16","selesai":"2026-12-16","alasan":"Demam"}`), http.StatusCreated, "sdm1 buat izin untuk Siti")
	// Admin SDM tanpa akun karyawan yang tidak memilih karyawan tidak bisa membuat pengajuan.
	expect(t, e.do("admin", "POST", "/api/sdm/izin", body), http.StatusBadRequest, "admin tanpa karyawan")

	// Karyawan hanya melihat pengajuannya sendiri; Admin SDM melihat semuanya.
	if n := countRows(t, e.do("keu", "GET", "/api/sdm/izin", "")); n != 1 {
		t.Fatalf("keu harus melihat 1 pengajuan miliknya, dapat %d", n)
	}
	if n := countRows(t, e.do("sdm1", "GET", "/api/sdm/izin", "")); n != 2 {
		t.Fatalf("admin sdm harus melihat 2 pengajuan, dapat %d", n)
	}

	// Yang tidak berwenang tidak bisa memutus; Admin SDM bisa, sekali saja.
	expect(t, e.do("keu", "PUT", "/api/sdm/izin/"+dibuat.Kode+"/keputusan", `{"status":"Disetujui"}`), http.StatusForbidden, "keu memutus")
	expect(t, e.do("mgr", "PUT", "/api/sdm/izin/"+dibuat.Kode+"/keputusan", `{"status":"Disetujui"}`), http.StatusForbidden, "manajer memutus")
	expect(t, e.do("sdm1", "PUT", "/api/sdm/izin/"+dibuat.Kode+"/keputusan", `{"status":"Disetujui"}`), http.StatusOK, "admin sdm setujui")
	expect(t, e.do("msdm", "PUT", "/api/sdm/izin/"+dibuat.Kode+"/keputusan", `{"status":"Ditolak"}`), http.StatusConflict, "putus dua kali")

	// Pengajuan sendiri tidak bisa diputus sendiri.
	self := e.do("sdm1", "POST", "/api/sdm/izin", `{"jenis":"Izin","mulai":"2026-12-28","selesai":"2026-12-28","alasan":"Urusan pribadi"}`)
	expect(t, self, http.StatusCreated, "sdm1 buat izin sendiri")
	var milik struct {
		Kode string `json:"kode"`
	}
	_ = json.Unmarshal(self.Body.Bytes(), &milik)
	expect(t, e.do("sdm1", "PUT", "/api/sdm/izin/"+milik.Kode+"/keputusan", `{"status":"Disetujui"}`), http.StatusForbidden, "putus pengajuan sendiri")
}

func TestPerjadinAkses(t *testing.T) {
	forEachStore(t, testPerjadinAkses)
}

func testPerjadinAkses(t *testing.T, users auth.Users, store Store, mstore master.Repo) {
	e := setup(t, users, store, mstore)
	const body = `{"tujuan":"Kantor Cabang Garut","berangkat":"2026-12-21","kembali":"2026-12-23","keperluan":"Audit","nominal":1500000}`

	rec := e.do("keu", "POST", "/api/sdm/perjadin", body)
	expect(t, rec, http.StatusCreated, "keu buat perjadin")
	var dibuat struct {
		Kode string `json:"kode"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dibuat)

	// Pemilik mengunggah bukti; bukti hanya boleh berupa gambar atau PDF.
	bukti := e.do("keu", "POST", "/api/sdm/perjadin/"+dibuat.Kode+"/bukti", `{"nama":"struk.pdf","data":"data:application/pdf;base64,JVBERi0="}`)
	expect(t, bukti, http.StatusCreated, "unggah bukti pdf")
	expect(t, e.do("keu", "POST", "/api/sdm/perjadin/"+dibuat.Kode+"/bukti", `{"nama":"x.html","data":"data:text/html;base64,PGh0bWw+"}`), http.StatusBadRequest, "bukti html ditolak")

	var up struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(bukti.Body.Bytes(), &up)
	rb := e.do("keu", "GET", fmt.Sprintf("/api/sdm/perjadin/%s/bukti/%d", dibuat.Kode, up.ID), "")
	expect(t, rb, http.StatusOK, "unduh bukti")
	if !strings.Contains(rb.Body.String(), "JVBERi0=") {
		t.Fatalf("isi bukti tidak ikut dikirim: %s", rb.Body.String())
	}

	// Hanya pemilik pengajuan yang bisa mengunggah bukti; Manajer dan Admin SDM tidak bisa.
	expect(t, e.do("mgr", "POST", "/api/sdm/perjadin/"+dibuat.Kode+"/bukti", `{"nama":"a.pdf","data":"data:application/pdf;base64,AAAA"}`), http.StatusForbidden, "manajer unggah bukti")
	expect(t, e.do("sdm1", "POST", "/api/sdm/perjadin/"+dibuat.Kode+"/bukti", `{"nama":"a.pdf","data":"data:application/pdf;base64,AAAA"}`), http.StatusForbidden, "admin sdm unggah bukti")

	// Riwayat karyawan hanya berisi pengajuannya sendiri, lengkap dengan daftar bukti.
	if n := countRows(t, e.do("keu", "GET", "/api/sdm/perjadin", "")); n != 1 {
		t.Fatalf("keu harus melihat 1 perjadin miliknya, dapat %d", n)
	}
	// Unduh zip: seluruh bukti dalam satu berkas, dinamai NamaKaryawan-Tujuan-TanggalBerangkat.
	zrec := e.do("keu", "GET", "/api/sdm/perjadin/"+dibuat.Kode+"/bukti.zip", "")
	expect(t, zrec, http.StatusOK, "unduh zip")
	if ct := zrec.Header().Get("Content-Type"); ct != "application/zip" {
		t.Fatalf("content-type zip: %s", ct)
	}
	if cd := zrec.Header().Get("Content-Disposition"); !strings.Contains(cd, "Budi-Kantor Cabang Garut-2026-12-21.zip") {
		t.Fatalf("nama berkas zip salah: %s", cd)
	}
	zr, err := zip.NewReader(bytes.NewReader(zrec.Body.Bytes()), int64(zrec.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(zr.File) != 1 {
		t.Fatalf("zip harus memuat 1 bukti, dapat %d", len(zr.File))
	}
	expect(t, e.do("mgr", "GET", "/api/sdm/perjadin/"+dibuat.Kode+"/bukti.zip", ""), http.StatusForbidden, "zip oleh bukan pemilik")
	expect(t, e.do("mgr", "PUT", "/api/sdm/perjadin/"+dibuat.Kode+"/keputusan", `{"status":"Disetujui"}`), http.StatusForbidden, "manajer memutus perjadin")
	expect(t, e.do("msdm", "PUT", "/api/sdm/perjadin/"+dibuat.Kode+"/keputusan", `{"status":"Disetujui"}`), http.StatusOK, "manajer sdm setujui perjadin")
	// Penolakan wajib menyertakan alasan.
	expect(t, e.do("msdm", "PUT", "/api/sdm/perjadin/"+dibuat.Kode+"/keputusan", `{"status":"Ditolak","catatan":"  "}`), http.StatusBadRequest, "tolak tanpa alasan")
}

func countRows(t *testing.T, rec *httptest.ResponseRecorder) int {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var out struct {
		Rows []json.RawMessage `json:"rows"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return len(out.Rows)
}
