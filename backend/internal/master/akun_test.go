package master

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

func TestAkunKaryawan(t *testing.T) { forEachStore(t, testAkunKaryawan) }

func testAkunKaryawan(t *testing.T, users auth.Users, store Repo) {
	users.Create("admin", "rahasia1", "Admin", auth.RoleAdmin)
	users.Create("sdm1", "rahasia1", "Admin SDM", "ADMIN_SDM")
	users.Create("keu", "rahasia1", "Keu", "KEUANGAN")
	h := auth.NewHandler(users, auth.NewManager("s", time.Hour, false))
	mh := NewHandler(users, store)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", h.Login)
	mux.Handle("POST /api/master/{entity}", h.Protect(http.HandlerFunc(mh.Create)))
	mux.Handle("PUT /api/master/{entity}/{kode}", h.Protect(http.HandlerFunc(mh.Update)))
	mux.Handle("DELETE /api/master/{entity}/{kode}", h.Protect(http.HandlerFunc(mh.Delete)))
	mux.Handle("POST /api/master/karyawan/{kode}/akun", h.Protect(http.HandlerFunc(mh.BuatAkun)))
	mux.Handle("GET /api/master/{entity}", h.Protect(http.HandlerFunc(mh.List)))
	cookie := func(u string) *http.Cookie {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/login", strings.NewReader(`{"username":"`+u+`","password":"rahasia1"}`)))
		return rec.Result().Cookies()[0]
	}
	admin, sdm, keu := cookie("admin"), cookie("sdm1"), cookie("keu")

	// Karyawan cabang wajib punya unit.
	if rec := do(mux, admin, "POST", "/api/master/karyawan", `{"nama":"Cabang Tanpa Unit","penempatan":"Cabang"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("cabang tanpa unit: %d %s", rec.Code, rec.Body)
	}
	rec := do(mux, admin, "POST", "/api/master/karyawan", `{"nama":"Rina Pusat","jabatan":"Staf","penempatan":"Pusat","unit":"UP-0101"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("buat karyawan pusat: %d %s", rec.Code, rec.Body)
	}
	var k Row
	json.Unmarshal(rec.Body.Bytes(), &k)
	kode := k["kode"].(string)
	if _, ada := k["unit"]; ada {
		t.Errorf("karyawan pusat tidak boleh menyimpan unit: %v", k["unit"])
	}

	// Akun dibuat oleh Admin SDM; role Administrator tidak boleh diberikan oleh Admin SDM.
	akun := `{"username":"rina.k","password":"kataSandi1","role":"SDM"}`
	if rec := do(mux, keu, "POST", "/api/master/karyawan/"+kode+"/akun", akun); rec.Code != http.StatusForbidden {
		t.Errorf("keuangan membuat akun: %d", rec.Code)
	}
	if rec := do(mux, sdm, "POST", "/api/master/karyawan/"+kode+"/akun", `{"username":"x.adm","password":"kataSandi1","role":"ADMIN"}`); rec.Code != http.StatusForbidden {
		t.Errorf("admin sdm memberi role Administrator: %d", rec.Code)
	}
	if rec := do(mux, sdm, "POST", "/api/master/karyawan/"+kode+"/akun", akun); rec.Code != http.StatusCreated {
		t.Fatalf("buat akun: %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, sdm, "POST", "/api/master/karyawan/"+kode+"/akun", `{"username":"rina.2","password":"kataSandi1","role":"SDM"}`); rec.Code != http.StatusConflict {
		t.Errorf("akun kedua untuk karyawan yang sama: %d", rec.Code)
	}

	// Akun terhubung: karyawan tidak bisa dipindah ke cabang atau dihapus.
	if rec := do(mux, admin, "PUT", "/api/master/karyawan/"+kode, `{"nama":"Rina Pusat","penempatan":"Cabang","unit":"UP-0101"}`); rec.Code != http.StatusBadRequest {
		t.Errorf("pindah cabang saat punya akun: %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, admin, "DELETE", "/api/master/karyawan/"+kode, ""); rec.Code != http.StatusConflict {
		t.Errorf("hapus karyawan saat punya akun: %d %s", rec.Code, rec.Body)
	}

	// Daftar karyawan menampilkan role akun.
	rec = do(mux, admin, "GET", "/api/master/karyawan", "")
	if !strings.Contains(rec.Body.String(), `"akun_role":"SDM"`) {
		t.Errorf("daftar karyawan tidak memuat akun_role: %s", rec.Body)
	}
}
