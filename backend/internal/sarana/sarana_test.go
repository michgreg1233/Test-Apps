package sarana

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

func TestValidasi(t *testing.T) {
	if b, err := ValidasiBarang(Barang{Kode: " prt ", Nama: "Printer", Departemen: "Sekretariatan", Satuan: "PCS"}); err != nil || b.Kode != "PRT" {
		t.Errorf("kode dirapikan: %+v, %v", b, err)
	}
	for _, kode := range []string{"", "PRT PRT", "_X", strings.Repeat("A", 21)} {
		if _, err := ValidasiBarang(Barang{Kode: kode, Nama: "x"}); err == nil {
			t.Errorf("kode %q harus ditolak", kode)
		}
	}
	if _, err := ValidasiBarang(Barang{Kode: "PRT"}); err == nil {
		t.Error("nama kosong harus ditolak")
	}
	if _, err := ValidasiLokasi("  "); err == nil {
		t.Error("lokasi kosong harus ditolak")
	}
	if k := kodeUnit("PRT", 2, "7K2MX9QA"); k != "PRT-002-7K2MX9QA" {
		t.Errorf("kode unit = %s", k)
	}
	if a, _ := kodeAcak(8); !regexp.MustCompile(`^[A-Z0-9]{8}$`).MatchString(a) {
		t.Errorf("kode acak = %q", a)
	}
}

func TestMemStore(t *testing.T) {
	s := NewMemStore()
	if err := s.CreateBarang(Barang{Kode: "PRT", Nama: "Printer", Departemen: "Sekretariatan", Satuan: "PCS"}); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateBarang(Barang{Kode: "PRT", Nama: "Lain"}); err != ErrDuplikat {
		t.Errorf("duplikat: %v", err)
	}
	u1, _ := s.AddUnit("PRT", "Lantai 2, Sekretariatan")
	u2, _ := s.AddUnit("PRT", "Lantai 3, Ruang Rapat")
	pola := regexp.MustCompile(`^PRT-00[123]-[A-Z0-9]{8}$`)
	if !pola.MatchString(u1.Kode) || !pola.MatchString(u2.Kode) || u1.Kode == u2.Kode {
		t.Fatalf("kode unit: %s, %s", u1.Kode, u2.Kode)
	}
	if err := s.DeleteUnit(u2.Kode); err != nil {
		t.Fatal(err)
	}
	u3, _ := s.AddUnit("PRT", "Gudang")
	if !strings.HasPrefix(u3.Kode, "PRT-003-") {
		t.Errorf("nomor tidak boleh dipakai ulang, dapat %s", u3.Kode)
	}
	b, _ := s.GetBarang("PRT")
	if b.Jumlah != 2 {
		t.Errorf("jumlah = %d, mau 2", b.Jumlah)
	}
	if err := s.DeleteBarang("PRT"); err != ErrMasihDipakai {
		t.Errorf("barang berunit harus ditolak: %v", err)
	}
	if _, err := s.AddUnit("TIDAK", "x"); err != ErrNotFound {
		t.Errorf("unit untuk barang tak dikenal: %v", err)
	}
}

func setup(t *testing.T) (*http.ServeMux, map[string]*http.Cookie) {
	users := auth.NewUserStore()
	users.Create("admin", "rahasia1", "Admin", auth.RoleAdmin)
	users.Create("sdm1", "rahasia1", "Admin SDM", "ADMIN_SDM")
	users.Create("staf", "rahasia1", "Staf SDM", "SDM")
	users.Create("asp", "rahasia1", "Admin Sarana", "ADMIN_SARANA_PRASARANA")
	users.Create("msd", "rahasia1", "Manajer SDM", "MANAJER_SDM")
	users.Create("keu", "rahasia1", "Keu", "KEUANGAN")
	h := auth.NewHandler(users, auth.NewManager("s", time.Hour, false))
	sh := NewHandler(NewMemStore(), "http://192.168.1.10:8080/")
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", h.Login)
	p := func(f http.HandlerFunc) http.Handler { return h.Protect(f) }
	mux.Handle("GET /api/sarana/barang", p(sh.ListBarang))
	mux.Handle("POST /api/sarana/barang", p(sh.CreateBarang))
	mux.Handle("PUT /api/sarana/barang/{kode}", p(sh.UpdateBarang))
	mux.Handle("DELETE /api/sarana/barang/{kode}", p(sh.DeleteBarang))
	mux.Handle("GET /api/sarana/barang/{kode}/unit", p(sh.ListUnit))
	mux.Handle("POST /api/sarana/barang/{kode}/unit", p(sh.AddUnit))
	mux.Handle("GET /api/sarana/unit/{kode}", p(sh.GetUnit))
	mux.Handle("PUT /api/sarana/unit/{kode}", p(sh.UpdateUnit))
	mux.Handle("DELETE /api/sarana/unit/{kode}", p(sh.DeleteUnit))
	mux.Handle("GET /api/sarana/unit/{kode}/qr", p(sh.QR))
	mux.Handle("GET /api/sarana/unit/{kode}/foto", p(sh.GetFoto))
	mux.Handle("PUT /api/sarana/unit/{kode}/foto", p(sh.SetFoto))
	mux.Handle("DELETE /api/sarana/unit/{kode}/foto", p(sh.DeleteFoto))
	cookies := map[string]*http.Cookie{}
	for _, u := range []string{"admin", "sdm1", "staf", "keu", "asp", "msd"} {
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

func TestHandler(t *testing.T) {
	mux, c := setup(t)

	// Staf SDM biasa tidak boleh melihat maupun mengubah sarana prasarana.
	if rec := do(mux, c["staf"], "GET", "/api/sarana/barang", ""); rec.Code != 403 {
		t.Errorf("staf lihat harus 403, dapat %d", rec.Code)
	}
	if rec := do(mux, c["staf"], "POST", "/api/sarana/barang", `{"kode":"PRT","nama":"Printer"}`); rec.Code != 403 {
		t.Errorf("staf ubah harus 403, dapat %d", rec.Code)
	}
	// Admin Sarana Prasarana dan Manajer SDM boleh melihat dan mengubah.
	if rec := do(mux, c["asp"], "GET", "/api/sarana/barang", ""); rec.Code != 200 {
		t.Fatalf("admin sarana lihat: %d", rec.Code)
	}
	if rec := do(mux, c["msd"], "GET", "/api/sarana/barang", ""); rec.Code != 200 {
		t.Fatalf("manajer SDM lihat: %d", rec.Code)
	}
	if rec := do(mux, c["keu"], "GET", "/api/sarana/barang", ""); rec.Code != 403 {
		t.Errorf("keuangan harus 403, dapat %d", rec.Code)
	}

	// Admin SDM menambah barang dan dua unit.
	if rec := do(mux, c["sdm1"], "POST", "/api/sarana/barang", `{"kode":"prt","nama":"Printer","departemen":"Sekretariatan","satuan":"PCS"}`); rec.Code != 201 {
		t.Fatalf("tambah barang: %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, c["sdm1"], "POST", "/api/sarana/barang", `{"kode":"PRT","nama":"Lain"}`); rec.Code != 409 {
		t.Errorf("kode ganda harus 409, dapat %d", rec.Code)
	}
	for _, lok := range []string{"Lantai 2, Sekretariatan", "Lantai 3, Ruang Rapat"} {
		if rec := do(mux, c["sdm1"], "POST", "/api/sarana/barang/PRT/unit", `{"lokasi":"`+lok+`"}`); rec.Code != 201 {
			t.Fatalf("tambah unit: %d %s", rec.Code, rec.Body)
		}
	}
	var list struct {
		Rows       []Barang `json:"rows"`
		BisaKelola bool     `json:"bisa_kelola"`
	}
	json.Unmarshal(do(mux, c["asp"], "GET", "/api/sarana/barang", "").Body.Bytes(), &list)
	if len(list.Rows) != 1 || list.Rows[0].Jumlah != 2 || !list.BisaKelola {
		t.Errorf("daftar barang (Admin Sarana, bisa kelola) = %+v", list)
	}

	// Unit berbeda punya QR berbeda; QR memuat alamat halaman unit.
	var daftar struct {
		Rows []Unit `json:"rows"`
	}
	json.Unmarshal(do(mux, c["asp"], "GET", "/api/sarana/barang/PRT/unit", "").Body.Bytes(), &daftar)
	if len(daftar.Rows) != 2 {
		t.Fatalf("unit = %+v", daftar.Rows)
	}
	k1, k2 := daftar.Rows[0].Kode, daftar.Rows[1].Kode
	qr1 := do(mux, c["asp"], "GET", "/api/sarana/unit/"+k1+"/qr", "")
	qr2 := do(mux, c["asp"], "GET", "/api/sarana/unit/"+k2+"/qr", "")
	if qr1.Code != 200 || qr1.Header().Get("Content-Type") != "image/svg+xml" || qr1.Body.String() == qr2.Body.String() {
		t.Errorf("QR unit: %d / %d", qr1.Code, qr2.Code)
	}
	if rec := do(mux, c["asp"], "GET", "/api/sarana/unit/PRT-999-ZZZZZZZZ/qr", ""); rec.Code != 404 {
		t.Errorf("QR unit tak ada harus 404, dapat %d", rec.Code)
	}

	// Scan QR → data unit lengkap dengan lokasi.
	var unit struct {
		Unit   Unit   `json:"unit"`
		Barang Barang `json:"barang"`
	}
	json.Unmarshal(do(mux, c["asp"], "GET", "/api/sarana/unit/"+k2, "").Body.Bytes(), &unit)
	if unit.Unit.Lokasi != "Lantai 3, Ruang Rapat" || unit.Barang.Nama != "Printer" {
		t.Errorf("unit = %+v", unit)
	}

	if rec := do(mux, c["sdm1"], "PUT", "/api/sarana/unit/"+k1, `{"lokasi":""}`); rec.Code != 400 {
		t.Errorf("lokasi kosong harus 400, dapat %d", rec.Code)
	}
	if rec := do(mux, c["sdm1"], "DELETE", "/api/sarana/barang/PRT", ""); rec.Code != 409 {
		t.Errorf("hapus barang berunit harus 409, dapat %d", rec.Code)
	}
	if rec := do(mux, c["sdm1"], "DELETE", "/api/sarana/unit/"+k1, ""); rec.Code != 204 {
		t.Errorf("hapus unit: %d", rec.Code)
	}
}

func TestFotoBukti(t *testing.T) {
	mux, c := setup(t)
	do(mux, c["sdm1"], "POST", "/api/sarana/barang", `{"kode":"PRT","nama":"Printer"}`)
	var u1 Unit
	json.Unmarshal(do(mux, c["sdm1"], "POST", "/api/sarana/barang/PRT/unit", `{"lokasi":"Lantai 2"}`).Body.Bytes(), &u1)
	k := u1.Kode
	foto := `{"foto":"data:image/jpeg;base64,AAAA"}`
	if rec := do(mux, c["staf"], "PUT", "/api/sarana/unit/"+k+"/foto", foto); rec.Code != 403 {
		t.Errorf("staf unggah foto harus 403, dapat %d", rec.Code)
	}
	if rec := do(mux, c["sdm1"], "PUT", "/api/sarana/unit/"+k+"/foto", `{"foto":"data:text/html;base64,AAAA"}`); rec.Code != 400 {
		t.Errorf("file bukan gambar harus 400, dapat %d", rec.Code)
	}
	if rec := do(mux, c["sdm1"], "PUT", "/api/sarana/unit/"+k+"/foto", foto); rec.Code != 200 {
		t.Fatalf("unggah foto: %d %s", rec.Code, rec.Body)
	}
	var got struct {
		Foto string `json:"foto"`
	}
	json.Unmarshal(do(mux, c["asp"], "GET", "/api/sarana/unit/"+k+"/foto", "").Body.Bytes(), &got)
	if got.Foto != "data:image/jpeg;base64,AAAA" {
		t.Errorf("foto = %q", got.Foto)
	}
	if rec := do(mux, c["sdm1"], "DELETE", "/api/sarana/unit/"+k+"/foto", ""); rec.Code != 204 {
		t.Errorf("hapus foto: %d", rec.Code)
	}
	if rec := do(mux, c["asp"], "GET", "/api/sarana/unit/PRT-999-ZZZZZZZZ/foto", ""); rec.Code != 404 {
		t.Errorf("foto unit tak ada harus 404, dapat %d", rec.Code)
	}
}
