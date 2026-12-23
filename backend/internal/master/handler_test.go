package master

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/db"
)

// forEachStore: memori, dan PostgreSQL bila TEST_DATABASE_URL diisi
// (isi tabel akan DIHAPUS, pakai database khusus tes).
func forEachStore(t *testing.T, fn func(t *testing.T, users auth.Users, store Repo)) {
	t.Run("memori", func(t *testing.T) { fn(t, auth.NewUserStore(), NewStore()) })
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
		if _, err := pool.Exec(context.Background(), `TRUNCATE users, kode_urut, bank, bank_produk, area_pelayanan, unit_pelayanan, mitra, account_officer, karyawan, absensi, lokasi_absensi, gaji_karyawan, pengajuan_izin, perjalanan_dinas, perjalanan_dinas_bukti, data_impor`); err != nil {
			t.Fatal(err)
		}
		if ok, err := SeedPG(pool); !ok || err != nil {
			t.Fatalf("seed gagal: %v", err)
		}
		fn(t, auth.NewPGUsers(pool), NewPGStore(pool))
	})
}

func setup(t *testing.T, users auth.Users, store Repo) (*http.ServeMux, map[string]*http.Cookie) {
	users.Create("admin", "rahasia1", "Admin", auth.RoleAdmin)
	users.Create("manajer", "rahasia1", "Manajer", "MANAJER")
	users.Create("keu", "rahasia1", "Keu", "KEUANGAN")
	users.Create("sdm1", "rahasia1", "Admin SDM", "ADMIN_SDM")
	if err := ImportAreaSekali(store); err != nil { // daftar area dari Mich (sama seperti saat server mulai)
		t.Fatal(err)
	}
	h := auth.NewHandler(users, auth.NewManager("s", time.Hour, false))
	mh := NewHandler(users, store)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", h.Login)
	mux.Handle("GET /api/master/{entity}", h.Protect(http.HandlerFunc(mh.List)))
	mux.Handle("POST /api/master/{entity}", h.Protect(http.HandlerFunc(mh.Create)))
	mux.Handle("PUT /api/master/{entity}/{kode}", h.Protect(http.HandlerFunc(mh.Update)))
	mux.Handle("DELETE /api/master/{entity}/{kode}", h.Protect(http.HandlerFunc(mh.Delete)))
	cookies := map[string]*http.Cookie{}
	for _, u := range []string{"admin", "manajer", "keu", "sdm1"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/login", strings.NewReader(`{"username":"`+u+`","password":"rahasia1"}`)))
		cookies[u] = rec.Result().Cookies()[0]
	}
	return mux, cookies
}

func do(mux *http.ServeMux, c *http.Cookie, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.AddCookie(c)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestList(t *testing.T) { forEachStore(t, testList) }

func testList(t *testing.T, users auth.Users, store Repo) {
	mux, c := setup(t, users, store)
	for _, e := range []string{"users", "roles", "bank", "area-pelayanan", "unit-pelayanan", "mitra"} {
		rec := do(mux, c["admin"], "GET", "/api/master/"+e, "")
		var body struct{ Rows []map[string]any }
		if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &body) != nil || len(body.Rows) == 0 {
			t.Errorf("%s: status %d, body %s", e, rec.Code, rec.Body)
		}
		// Daftar pelayanan boleh dilihat semua karyawan; User dan Role tetap terbatas.
		want := 200
		if e == "users" || e == "roles" {
			want = 403
		}
		if rec := do(mux, c["keu"], "GET", "/api/master/"+e, ""); rec.Code != want {
			t.Errorf("keuangan membuka %s harus %d, dapat %d", e, want, rec.Code)
		}
		if rec := do(mux, c["keu"], "POST", "/api/master/"+e, `{"nama":"Coba"}`); rec.Code == 200 || rec.Code == 201 {
			t.Errorf("keuangan tidak boleh menambah %s, dapat %d", e, rec.Code)
		}
	}
	if rec := do(mux, c["admin"], "GET", "/api/master/tidak-ada", ""); rec.Code != 404 {
		t.Errorf("entity tak dikenal harus 404, dapat %d", rec.Code)
	}
	rec := do(mux, c["admin"], "GET", "/api/master/bank", "")
	if strings.Contains(rec.Body.String(), "deviasi_bop") || strings.Contains(rec.Body.String(), "total_bop") || strings.Contains(rec.Body.String(), "extra_bop") {
		t.Errorf("Deviasi BOP, Total BOP, dan Extra BOP tidak lagi ada di data bank: %s", rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"bop":2,`) || !strings.Contains(rec.Body.String(), `"maks_plafon":350000000`) ||
		!strings.Contains(rec.Body.String(), `{"produk":"Platinum","usia_masuk":70,"usia_lunas":85,"maks_tenor":120,"rate_cbd":21,"rate_bank":10.5,"asuransi":3.2}`) {
		t.Errorf("angka bank harus tampil sebagai angka: %s", rec.Body)
	}
}

func TestCreateDelete(t *testing.T) { forEachStore(t, testCreateDelete) }

func testCreateDelete(t *testing.T, users auth.Users, store Repo) {
	mux, c := setup(t, users, store)
	admin := c["admin"]
	kodeOf := func(rec *httptest.ResponseRecorder) string {
		var row map[string]any
		json.Unmarshal(rec.Body.Bytes(), &row)
		return fmt.Sprint(row["kode"])
	}

	if rec := do(mux, c["manajer"], "POST", "/api/master/mitra", `{"nama":"X"}`); rec.Code != 403 {
		t.Fatalf("manajer tambah harus 403, dapat %d", rec.Code)
	}
	if rec := do(mux, admin, "POST", "/api/master/mitra", `{"nama":""}`); rec.Code != 400 {
		t.Fatalf("nama kosong harus 400, dapat %d", rec.Code)
	}
	for _, body := range []string{
		`{"nama_bank":"B"}`,             // tanpa produk
		`{"nama_bank":"B","produk":[]}`, // tanpa produk
		`{"nama_bank":"B","produk":[{"produk":"Emas","usia_masuk":40,"usia_lunas":70,"rate_cbd":21,"rate_bank":10,"asuransi":3}]}`,
		`{"nama_bank":"B","produk":[{"produk":"Reguler","usia_masuk":75,"usia_lunas":40,"rate_cbd":21,"rate_bank":10,"asuransi":3}]}`,
		`{"nama_bank":"B","produk":[{"produk":"Reguler","usia_lunas":70,"rate_cbd":21,"rate_bank":10,"asuransi":3}]}`,
		`{"nama_bank":"B","produk":[{"produk":"Reguler","usia_masuk":40,"usia_lunas":70,"rate_cbd":21,"rate_bank":10,"asuransi":3},{"produk":"Reguler","usia_masuk":41,"usia_lunas":70,"rate_cbd":21,"rate_bank":10,"asuransi":3}]}`,
		`{"nama_bank":"B","produk":[{"produk":"Reguler","usia_masuk":40,"usia_lunas":70,"rate_cbd":21,"rate_bank":10,"asuransi":3}],"admin":"150"}`,
		`{"nama_bank":"B","produk":[{"produk":"Reguler","usia_masuk":40,"usia_lunas":70,"rate_cbd":21,"rate_bank":10,"asuransi":3}],"kantor_bayar":["POS","BCA"]}`,
		`{"nama_bank":"B","produk":[{"produk":"Reguler","usia_masuk":40,"usia_lunas":70,"rate_cbd":21,"rate_bank":10,"asuransi":3}],"bop":"7,5"}`, // BOP bank > 7%
	} {
		if rec := do(mux, admin, "POST", "/api/master/bank", body); rec.Code != 400 {
			t.Errorf("%s: harus 400, dapat %d %s", body, rec.Code, rec.Body)
		}
	}
	if rec := do(mux, admin, "POST", "/api/master/area-pelayanan", `{"nama":"X","status":"AKTIF"}`); rec.Code != 400 {
		t.Fatalf("status area tidak dikenal harus 400, dapat %d", rec.Code)
	}

	// Kode dibuat otomatis melanjutkan nomor terakhir; kode dari pengguna diabaikan.
	rec := do(mux, admin, "POST", "/api/master/bank", `{"kode":"NGAWUR","nama_bank":"Bank Baru",
		"produk":[{"produk":"Yatim","usia_masuk":"12","usia_lunas":"17","maks_tenor":"60","rate_cbd":21,"rate_bank":10,"asuransi":3},{"produk":"Reguler","usia_masuk":45,"usia_lunas":72,"maks_tenor":180,"rate_cbd":21,"rate_bank":10,"asuransi":3}],
		"bop":"2,5","deviasi_bop":"0,75","extra_bop":"100000","maks_plafon":"Rp 150.000.000","kantor_bayar":["BTN","POS"],"limit_bank":"2.000.000.000"}`)
	if rec.Code != 201 || kodeOf(rec) != "BNK-004" {
		t.Fatalf("tambah bank harus 201 dengan BNK-004, dapat %d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), "deviasi_bop") || strings.Contains(rec.Body.String(), "extra_bop") || strings.Contains(rec.Body.String(), "total_bop") {
		t.Errorf("isian BOP lama harus diabaikan: %s", rec.Body)
	}
	for _, want := range []string{`"bop":2.5`, `"maks_plafon":150000000`, `"kantor_bayar":["POS","BTN"]`, `"limit_bank":2000000000`,
		`"produk":[{"produk":"Reguler","usia_masuk":45,"usia_lunas":72,"maks_tenor":180,"rate_cbd":21,"rate_bank":10,"asuransi":3},{"produk":"Yatim","usia_masuk":12,"usia_lunas":17,"maks_tenor":60,"rate_cbd":21,"rate_bank":10,"asuransi":3}]`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("hasil tambah bank harus memuat %s: %s", want, rec.Body)
		}
	}
	list := do(mux, admin, "GET", "/api/master/bank", "").Body.String()
	if !strings.Contains(list, `"produk":[{"produk":"Reguler","usia_masuk":45,"usia_lunas":72,"maks_tenor":180,"rate_cbd":21,"rate_bank":10,"asuransi":3},{"produk":"Yatim"`) {
		t.Errorf("produk bank baru harus tersimpan: %s", list)
	}
	// Ubah bank: isian diganti, kode tetap, produk diganti seluruhnya.
	if rec := do(mux, c["manajer"], "PUT", "/api/master/bank/BNK-004", `{"nama_bank":"X"}`); rec.Code != 403 {
		t.Fatalf("manajer ubah bank harus 403, dapat %d", rec.Code)
	}
	if rec := do(mux, admin, "PUT", "/api/master/bank/BNK-004", `{"nama_bank":"X","produk":[{"produk":"Plus","usia_masuk":80,"usia_lunas":85,"rate_cbd":21,"rate_bank":10,"asuransi":3}],"bop":"7,1"}`); rec.Code != 400 {
		t.Fatalf("ubah dengan BOP > 7%% harus 400, dapat %d %s", rec.Code, rec.Body)
	}
	rec = do(mux, admin, "PUT", "/api/master/bank/bnk-004", `{"nama_bank":"Bank Diubah","produk":[{"produk":"Plus","usia_masuk":80,"usia_lunas":85,"maks_tenor":48,"rate_cbd":21,"rate_bank":10,"asuransi":3}],"bop":"7","kantor_bayar":["BRI"]}`)
	if rec.Code != 200 {
		t.Fatalf("ubah bank harus 200, dapat %d %s", rec.Code, rec.Body)
	}
	list = do(mux, admin, "GET", "/api/master/bank", "").Body.String()
	for _, want := range []string{`"nama_bank":"Bank Diubah"`, `"produk":[{"produk":"Plus","usia_masuk":80,"usia_lunas":85,"maks_tenor":48,"rate_cbd":21,"rate_bank":10,"asuransi":3}]`, `"bop":7,`, `"kantor_bayar":["BRI"]`} {
		if !strings.Contains(list, want) {
			t.Errorf("setelah ubah harus memuat %s: %s", want, list)
		}
	}
	if !strings.Contains(list, `"kode":"BNK-004","nama_bank":"Bank Diubah"`) {
		t.Errorf("isian yang dikosongkan saat ubah harus terhapus: %s", list)
	}
	if rec := do(mux, admin, "PUT", "/api/master/bank/BNK-999", `{"nama_bank":"X","produk":[{"produk":"Plus","usia_masuk":80,"usia_lunas":85,"rate_cbd":21,"rate_bank":10,"asuransi":3}]}`); rec.Code != 404 {
		t.Fatalf("ubah bank tak ada harus 404, dapat %d", rec.Code)
	}
	if rec := do(mux, admin, "PUT", "/api/master/mitra/MT-001", `{"nama":"X"}`); rec.Code != 400 {
		t.Fatalf("mitra belum bisa diubah, harus 400, dapat %d", rec.Code)
	}

	for entity, body := range map[string]string{
		"area-pelayanan":  `{"nama":"Area Baru","bank":"bnk-004"}`,
		"unit-pelayanan":  `{"nama":"Unit Baru","status":"INACTIVE"}`,
		"mitra":           `{"nama":"Mitra Baru"}`,
		"account-officer": `{"nama":"AO Baru","cabang":"UP-0101"}`,
	} {
		want := map[string]string{"area-pelayanan": "AR-23", "unit-pelayanan": "UP-0402", "mitra": "MT-005", "account-officer": "AO-001"}[entity]
		if rec := do(mux, admin, "POST", "/api/master/"+entity, body); rec.Code != 201 || kodeOf(rec) != want {
			t.Errorf("%s: mau 201 %s, dapat %d %s", entity, want, rec.Code, rec.Body)
		}
	}

	if rec := do(mux, admin, "DELETE", "/api/master/area-pelayanan/AR-05", ""); rec.Code != 204 {
		t.Fatalf("hapus area harus 204, dapat %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, admin, "DELETE", "/api/master/bank/BNK-004", ""); rec.Code != 204 {
		t.Fatalf("hapus bank harus 204, dapat %d", rec.Code)
	}
	if rec := do(mux, admin, "DELETE", "/api/master/bank/BNK-004", ""); rec.Code != 404 {
		t.Fatalf("hapus lagi harus 404, dapat %d", rec.Code)
	}
	// Nomor yang sudah dihapus tidak dipakai ulang.
	if rec := do(mux, admin, "POST", "/api/master/bank", `{"nama_bank":"Lagi","produk":[{"produk":"Plus","usia_masuk":80,"usia_lunas":85,"rate_cbd":21,"rate_bank":10,"asuransi":3}]}`); kodeOf(rec) != "BNK-005" {
		t.Fatalf("kode berikutnya harus BNK-005, dapat %s", rec.Body)
	}
	if rec := do(mux, admin, "DELETE", "/api/master/unit-pelayanan/UP-0101", ""); rec.Code != 409 {
		t.Fatalf("unit yang punya AO harus 409, dapat %d", rec.Code)
	}
	if rec := do(mux, admin, "DELETE", "/api/master/account-officer/AO-001", ""); rec.Code != 204 {
		t.Fatalf("hapus AO harus 204, dapat %d", rec.Code)
	}
}

func TestCocokProduk(t *testing.T) {
	list := []Produk{{"Reguler", 40, 75, 180, 21, 9, 3, 0}, {"Platinum", 70, 85, 120, 21, 11, 3, 0}, {"Plus", 80, 85, 60, 21, 11, 3, 0}}
	got := CocokProduk(list, 72, 84)
	if len(got) != 1 || got[0].Produk != "Platinum" {
		t.Errorf("usia 72–84 harus Platinum, dapat %+v", got)
	}
	if got := CocokProduk(list, 81, 85); len(got) != 2 {
		t.Errorf("usia 81–85 cocok dengan Platinum dan Plus, dapat %+v", got)
	}
	if got := CocokProduk(list, 30, 60); len(got) != 0 {
		t.Errorf("usia 30–60 tidak cocok produk apa pun, dapat %+v", got)
	}
}

// Admin SDM hanya boleh mengelola karyawan (dan membuka menu SDM); data lain tetap dilarang.
func TestKaryawanAdminSDM(t *testing.T) { forEachStore(t, testKaryawanAdminSDM) }

func testKaryawanAdminSDM(t *testing.T, users auth.Users, store Repo) {
	mux, c := setup(t, users, store)
	sdm := c["sdm1"]
	if rec := do(mux, sdm, "GET", "/api/master/karyawan", ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"bisa_kelola":true`) {
		t.Fatalf("admin SDM harus bisa melihat dan mengelola karyawan, dapat %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, sdm, "POST", "/api/master/karyawan", `{"nama":"Rina","jabatan":"Staf","tanggal_masuk":"2020-03-01","status":"Aktif"}`); rec.Code != 201 || !strings.Contains(rec.Body.String(), `"kode":"KRY-001"`) {
		t.Fatalf("tambah karyawan harus 201 dengan KRY-001, dapat %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, sdm, "POST", "/api/master/karyawan", `{"nama":""}`); rec.Code != 400 {
		t.Errorf("nama karyawan kosong harus 400, dapat %d", rec.Code)
	}
	if rec := do(mux, sdm, "POST", "/api/master/mitra", `{"nama":"X"}`); rec.Code != 403 {
		t.Errorf("admin SDM menambah mitra harus 403, dapat %d", rec.Code)
	}
	if rec := do(mux, sdm, "GET", "/api/master/bank", ""); rec.Code != 200 {
		t.Errorf("admin SDM membuka daftar bank (baca saja) harus 200, dapat %d", rec.Code)
	}
	if rec := do(mux, sdm, "POST", "/api/master/bank", `{"nama_bank":"X"}`); rec.Code == 200 || rec.Code == 201 {
		t.Errorf("admin SDM tidak boleh menambah bank, dapat %d", rec.Code)
	}
	if rec := do(mux, sdm, "PUT", "/api/master/karyawan/KRY-001", `{"nama":"Rina Lestari","status":"Cuti"}`); rec.Code != 200 {
		t.Errorf("admin SDM mengubah karyawan harus 200, dapat %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, c["keu"], "POST", "/api/master/karyawan", `{"nama":"Budi"}`); rec.Code != 403 {
		t.Errorf("keuangan menambah karyawan harus 403, dapat %d", rec.Code)
	}
}
