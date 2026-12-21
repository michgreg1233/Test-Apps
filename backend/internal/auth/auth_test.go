package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/koperasi-cempaka/backend/internal/db"
)

// forEachStore menjalankan tes dengan penyimpanan memori, dan juga PostgreSQL
// bila TEST_DATABASE_URL diisi (isi tabel akan DIHAPUS, pakai database khusus tes).
func forEachStore(t *testing.T, fn func(t *testing.T, users Users)) {
	t.Run("memori", func(t *testing.T) { fn(t, NewUserStore()) })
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
		if _, err := pool.Exec(context.Background(), `TRUNCATE users, kode_urut, karyawan, absensi, lokasi_absensi, gaji_karyawan, pengajuan_izin, perjalanan_dinas, perjalanan_dinas_bukti`); err != nil {
			t.Fatal(err)
		}
		fn(t, NewPGUsers(pool))
	})
}

func setup(t *testing.T, users Users) *http.ServeMux {
	if err := users.Create("admin", "rahasia1", "Admin", RoleAdmin); err != nil {
		t.Fatal(err)
	}
	if err := users.Create("keu", "rahasia1", "Staf Keuangan", "keuangan"); err != nil {
		t.Fatal(err)
	}
	m := NewManager("test-secret", time.Hour, false)
	h := NewHandler(users, m)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", h.Login)
	mux.Handle("GET /api/me", h.Protect(http.HandlerFunc(h.Me)))
	mux.Handle("POST /api/users", h.Protect(http.HandlerFunc(h.CreateUser)))
	mux.Handle("PUT /api/users/{username}", h.Protect(http.HandlerFunc(h.UpdateUser)))
	mux.Handle("DELETE /api/users/{username}", h.Protect(http.HandlerFunc(h.DeleteUser)))
	return mux
}

func login(t *testing.T, mux *http.ServeMux, user string) *http.Cookie {
	t.Helper()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/login", strings.NewReader(`{"username":"`+user+`","password":"rahasia1"}`)))
	if rec.Code != 200 {
		t.Fatalf("login %s: %d %s", user, rec.Code, rec.Body)
	}
	return rec.Result().Cookies()[0]
}

func do(mux *http.ServeMux, c *http.Cookie, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if c != nil {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestLoginFlow(t *testing.T) { forEachStore(t, testLoginFlow) }

func testLoginFlow(t *testing.T, users Users) {
	mux := setup(t, users)

	if rec := do(mux, nil, "GET", "/api/me", ""); rec.Code != 401 {
		t.Fatalf("tanpa login harus 401, dapat %d", rec.Code)
	}
	if rec := do(mux, nil, "POST", "/api/login", `{"username":"admin","password":"salah"}`); rec.Code != 401 {
		t.Fatalf("password salah harus 401, dapat %d", rec.Code)
	}
	cookie := login(t, mux, "Admin")

	rec := do(mux, cookie, "GET", "/api/me", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"akses":["*"]`) {
		t.Fatalf("/api/me dengan cookie harus 200 + akses, dapat %d %s", rec.Code, rec.Body)
	}

	bad := &http.Cookie{Name: cookieName, Value: cookie.Value + "x"}
	if rec := do(mux, bad, "GET", "/api/me", ""); rec.Code != 401 {
		t.Fatalf("cookie palsu harus 401, dapat %d", rec.Code)
	}
}

func TestAccess(t *testing.T) {
	cases := []struct {
		role, sub, path string
		want            bool
	}{
		{"ASDIR", "", "sdm/absensi", true},
		{"KEUANGAN", "", "keuangan/jurnal-umum", true},
		{"KEUANGAN", "", "dashboard/dashboard-keuangan", true},
		{"KEUANGAN", "", "profile/profil-saya", true},
		{"KEUANGAN", "", "profile/daftar-user", false},
		{"KEUANGAN", "", "dashboard/ringkasan", false},
		{"KEUANGAN", "", "sdm/absensi", true}, // absen sendiri, semua role karyawan
		{"KEUANGAN", "", "sdm/data-karyawan", false},
		{"KEUANGAN", "KARYAWAN", "sdm/absensi", true},
		{"KEUANGAN", "KARYAWAN", "sdm/data-karyawan", false},
		{"KEUANGAN", "KARYAWAN", "profile/daftar-user", false},
		{"MANAJER_SDM", "", "sdm/data-karyawan", true},
		{"ADMIN_SDM", "", "profile/daftar-user", false},
		{"ASDIR", "", "sdm/gaji", true},
		// Sarana Prasarana: hanya Manajer SDM, Admin SDM, Admin Sarana Prasarana (dan Asisten Direktur).
		{"ASDIR", "", "sdm/sarana-prasarana", true},
		{"ADMIN_SDM", "", "sdm/sarana-prasarana", true},
		{"MANAJER_SDM", "", "sdm/sarana-prasarana", true},
		{"ADMIN_SARANA_PRASARANA", "", "sdm/sarana-prasarana", true},
		{"ADMIN_SARANA_PRASARANA", "", "profile/profil-saya", true},
		{"ADMIN_SARANA_PRASARANA", "", "sdm/gaji", false},
		{"ADMIN_SARANA_PRASARANA", "", "sdm/data-karyawan", false},
		{"ADMIN_SARANA_PRASARANA", "", "sdm/absensi", true},
		{"MANAJER", "", "sdm/sarana-prasarana", false},
		{"SDM", "", "sdm/sarana-prasarana", false},
		{"KEUANGAN", "", "sdm/sarana-prasarana", false},
		{"KEUANGAN", SubRoleKaryawan, "sdm/sarana-prasarana", false},
		{"AO", "", "sdm/sarana-prasarana", false},
		{"OPERASIONAL", "", "sdm/sarana-prasarana", false},
		{"ADMIN_BISNIS", "", "sdm/sarana-prasarana", false},
		{"SDM", "", "sdm/data-karyawan", true},
		{"MANAJER_SDM", "", "sdm/gaji", true},
		{"ADMIN_SDM", "", "sdm/gaji", false},
		{"MANAJER", "", "sdm/gaji", false},
		{"SDM", "", "sdm/gaji", false},
		{"KEUANGAN", "KARYAWAN", "sdm/gaji", false},
		{"KEUANGAN", "", "sdm/gaji", false},
		{"KEUANGAN", "", "sdm/pengajuan-cuti-izin-sakit", true},
		{"KEUANGAN", "", "sdm/perjalanan-dinas", true},
		{"KEUANGAN", "KARYAWAN", "sdm/pengajuan-cuti-izin-sakit", true},
		{"KEUANGAN", "KARYAWAN", "sdm/perjalanan-dinas", true},
		{"MANAJER", "", "sdm/pengajuan-cuti-izin-sakit", true},
		{"SDM", "", "sdm/perjalanan-dinas", true},
		{"KEUANGAN", "KARYAWAN", "profile/daftar-bank", true},
		{"KEUANGAN", "KARYAWAN", "profile/daftar-unit-pelayanan", true},
		{"OPERASIONAL", "", "profile/daftar-mitra", true},
		{"MANAJER", "", "profile/daftar-area-pelayanan", true},
		{"KEUANGAN", "KARYAWAN", "profile/daftar-user", false},
		{"KEUANGAN", "KARYAWAN", "profile/daftar-role", false},
		{"KEUANGAN", "KARYAWAN", "sdm/data-karyawan", false},
		{"TIDAK-ADA", "", "profile/profil-saya", false},
	}
	for _, c := range cases {
		if got := CanView(User{Role: c.role, SubRole: c.sub}, c.path); got != c.want {
			t.Errorf("CanView(%s+%s, %s) = %v, mau %v", c.role, c.sub, c.path, got, c.want)
		}
	}
}

func TestManageUsers(t *testing.T) { forEachStore(t, testManageUsers) }

func testManageUsers(t *testing.T, users Users) {
	mux := setup(t, users)
	admin := login(t, mux, "admin")
	keu := login(t, mux, "keu")

	// Non-admin ditolak.
	if rec := do(mux, keu, "POST", "/api/users", `{"username":"baru","nama":"Baru","role":"SDM","password":"rahasia12"}`); rec.Code != 403 {
		t.Fatalf("keuangan tambah user harus 403, dapat %d", rec.Code)
	}
	// Validasi.
	for _, body := range []string{
		`{"username":"ab","nama":"X","role":"SDM","password":"rahasia12"}`,
		`{"username":"baru","nama":"","role":"SDM","password":"rahasia12"}`,
		`{"username":"baru","nama":"X","role":"RAJA","password":"rahasia12"}`,
		`{"username":"baru","nama":"X","role":"SDM","password":"pendek"}`,
		`{"username":"baru","nama":"X","role":"SDM","password":""}`,
	} {
		if rec := do(mux, admin, "POST", "/api/users", body); rec.Code != 400 {
			t.Errorf("%s: harus 400, dapat %d %s", body, rec.Code, rec.Body)
		}
	}
	// Tambah, duplikat, ubah, hapus.
	if rec := do(mux, admin, "POST", "/api/users", `{"username":"Baru","nama":"Baru","role":"sdm","password":"rahasia12"}`); rec.Code != 201 {
		t.Fatalf("tambah user harus 201, dapat %d %s", rec.Code, rec.Body)
	}
	if rec := do(mux, admin, "POST", "/api/users", `{"username":"baru","nama":"Lagi","role":"SDM","password":"rahasia12"}`); rec.Code != 409 {
		t.Fatalf("username duplikat harus 409, dapat %d", rec.Code)
	}
	if rec := do(mux, admin, "PUT", "/api/users/baru", `{"nama":"Baru Diubah","role":"KEUANGAN"}`); rec.Code != 200 {
		t.Fatalf("ubah user harus 200, dapat %d %s", rec.Code, rec.Body)
	}
	if u, _ := users.Get("baru"); u.Role != "KEUANGAN" || u.Name != "Baru Diubah" {
		t.Fatalf("user tidak berubah: %+v", u)
	}
	if _, err := users.Authenticate("baru", "rahasia12"); err != nil {
		t.Fatal("kata sandi lama harus tetap berlaku bila tidak diisi")
	}
	if rec := do(mux, admin, "DELETE", "/api/users/admin", ""); rec.Code != 400 {
		t.Fatalf("hapus diri sendiri harus 400, dapat %d", rec.Code)
	}
	if rec := do(mux, admin, "PUT", "/api/users/admin", `{"nama":"Admin","role":"SDM"}`); rec.Code != 400 {
		t.Fatalf("ubah role sendiri harus 400, dapat %d", rec.Code)
	}
	if rec := do(mux, admin, "DELETE", "/api/users/keu", ""); rec.Code != 204 {
		t.Fatalf("hapus user harus 204, dapat %d", rec.Code)
	}
	// Sesi user yang sudah dihapus tidak berlaku lagi.
	if rec := do(mux, keu, "GET", "/api/me", ""); rec.Code != 401 {
		t.Fatalf("user terhapus harus 401, dapat %d", rec.Code)
	}
	if rec := do(mux, admin, "DELETE", "/api/users/tidak-ada", ""); rec.Code != 404 {
		t.Fatalf("hapus user tak ada harus 404, dapat %d", rec.Code)
	}
}

func TestUserKode(t *testing.T) { forEachStore(t, testUserKode) }

func testUserKode(t *testing.T, s Users) {
	s.Create("admin", "x", "A", RoleAdmin)
	s.Create("keu1", "x", "K", "KEUANGAN")
	s.Create("keu2", "x", "K", "KEUANGAN")
	s.Create("ao1", "x", "A", "AO")
	want := map[string]string{"admin": "ADM-001", "keu1": "KEU-001", "keu2": "KEU-002", "ao1": "AO-001"}
	for u, k := range want {
		if got, _ := s.Get(u); got.Kode != k {
			t.Errorf("%s: kode %s, mau %s", u, got.Kode, k)
		}
	}
	s.Delete("keu2")
	s.Create("keu3", "x", "K", "KEUANGAN")
	if got, _ := s.Get("keu3"); got.Kode != "KEU-003" {
		t.Errorf("nomor tidak boleh dipakai ulang, dapat %s", got.Kode)
	}
	s.Update("keu1", "K", "AO", "")
	if got, _ := s.Get("keu1"); got.Kode != "AO-002" {
		t.Errorf("ganti role harus ganti kode, dapat %s", got.Kode)
	}
}

func TestLastAdmin(t *testing.T) { forEachStore(t, testLastAdmin) }

func testLastAdmin(t *testing.T, s Users) {
	s.Create("admin", "x", "A", RoleAdmin)
	if err := s.Delete("admin"); err != ErrLastAdmin {
		t.Fatalf("hapus admin terakhir harus ditolak, dapat %v", err)
	}
	if err := s.Update("admin", "A", "SDM", ""); err != ErrLastAdmin {
		t.Fatalf("turunkan admin terakhir harus ditolak, dapat %v", err)
	}
}

// Daftar master boleh dilihat semua karyawan, tetapi hanya Admin yang boleh mengubahnya.
func TestDaftarMasterBacaSaja(t *testing.T) {
	for _, role := range []string{"KEUANGAN", "AO", "OPERASIONAL", "ADMIN_BISNIS", "SDM", "MANAJER", "ADMIN_SDM", "MANAJER_SDM"} {
		for _, entity := range []string{"bank", "area-pelayanan", "unit-pelayanan", "mitra", "account-officer"} {
			if CanManageEntity(User{Role: role}, entity) {
				t.Errorf("%s tidak boleh mengubah %s", role, entity)
			}
		}
	}
	if !CanManageEntity(User{Role: RoleAdmin}, "bank") {
		t.Error("ADMIN harus bisa mengubah bank")
	}
}

// Sub-role Karyawan menambah akses ke role lain, tanpa mengubah Kelola.
func TestSubRoleKaryawan(t *testing.T) {
	if CanView(User{Role: "KEUANGAN"}, "sdm/absensi") != true {
		t.Fatal("KEUANGAN memang boleh absensi lewat pengajuanKaryawan")
	}
	if CanView(User{Role: "OPERASIONAL", SubRole: ""}, "sdm/data-karyawan") {
		t.Fatal("tanpa sub-role tidak boleh buka data karyawan")
	}
	if !CanView(User{Role: "OPERASIONAL", SubRole: SubRoleKaryawan}, "sdm/pengajuan-cuti-izin-sakit") {
		t.Fatal("sub-role Karyawan harus memberi pengajuan")
	}
	if CanManage(User{Role: "KEUANGAN", SubRole: SubRoleKaryawan}) {
		t.Fatal("sub-role Karyawan tidak boleh memberi Kelola")
	}
	if _, ok := RoleByKode("KARYAWAN"); ok {
		t.Fatal("KARYAWAN tidak lagi menjadi role utama")
	}
}

// Kelola sarana prasarana: hanya Admin, Admin SDM, Manajer SDM, dan Admin Sarana Prasarana.
func TestKelolaSarana(t *testing.T) {
	for _, role := range []string{"ASDIR", "ADMIN_SDM", "MANAJER_SDM", "ADMIN_SARANA_PRASARANA"} {
		if !CanManageEntity(User{Role: role}, "sarana") {
			t.Errorf("%s harus bisa mengelola sarana", role)
		}
	}
	for _, role := range []string{"MANAJER", "SDM", "KEUANGAN", "AO", "OPERASIONAL", "ADMIN_BISNIS"} {
		if CanManageEntity(User{Role: role}, "sarana") {
			t.Errorf("%s tidak boleh mengelola sarana", role)
		}
	}
	if CanManageEntity(User{Role: "ADMIN_SARANA_PRASARANA"}, "karyawan") {
		t.Error("Admin Sarana Prasarana tidak boleh mengelola karyawan")
	}
}
