package master

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// setupBerkas: mux untuk Form Pengajuan dengan user admin, admin bisnis (ABS), dan keuangan (KEU).
func setupBerkas(t *testing.T) (*http.ServeMux, map[string]*http.Cookie) {
	t.Setenv("BERKAS_DIR", t.TempDir())
	users := auth.NewUserStore()
	users.Create("admin", "rahasia1", "Admin", auth.RoleAdmin)
	users.Create("abs1", "rahasia1", "Admin Bisnis", "ADMIN_BISNIS")
	users.Create("keu", "rahasia1", "Keu", "KEUANGAN")
	h := auth.NewHandler(users, auth.NewManager("s", time.Hour, false))
	mh := NewHandler(users, NewStore())
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", h.Login)
	mux.Handle("GET /api/master/{entity}", h.Protect(http.HandlerFunc(mh.List)))
	mux.Handle("POST /api/master/{entity}", h.Protect(http.HandlerFunc(mh.Create)))
	mux.Handle("PUT /api/master/{entity}/{kode}", h.Protect(http.HandlerFunc(mh.Update)))
	mux.Handle("GET /api/pengajuan/opsi", h.Protect(http.HandlerFunc(mh.FormOpsi)))
	mux.Handle("GET /api/master/pengajuan/{kode}/berkas", h.Protect(http.HandlerFunc(mh.ListBerkas)))
	mux.Handle("PUT /api/master/pengajuan/{kode}/berkas/{jenis}", h.Protect(http.HandlerFunc(mh.UploadBerkas)))
	mux.Handle("GET /api/master/pengajuan/{kode}/berkas/{jenis}", h.Protect(http.HandlerFunc(mh.GetBerkas)))
	cookies := map[string]*http.Cookie{}
	for _, u := range []string{"admin", "abs1", "keu"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest("POST", "/api/login", strings.NewReader(`{"username":"`+u+`","password":"rahasia1"}`)))
		cookies[u] = rec.Result().Cookies()[0]
	}
	return mux, cookies
}

// unggah: PUT berkas sebagai multipart dengan field "file".
func unggah(mux *http.ServeMux, c *http.Cookie, path, nama string, isi []byte) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, _ := w.CreateFormFile("file", nama)
	part.Write(isi)
	w.Close()
	req := httptest.NewRequest("PUT", path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.AddCookie(c)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

var pdfContoh = []byte("%PDF-1.4\n% contoh\n")
var mp4Contoh = append([]byte{0, 0, 0, 0x18}, []byte("ftypmp42 isi video")...)

func TestBerkasPengajuan(t *testing.T) {
	mux, c := setupBerkas(t)
	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", `{"nopen":"123","nama_pensiunan":"Siti"}`)
	if rec.Code != 201 {
		t.Fatalf("buat pengajuan harus 201, dapat %d %s", rec.Code, rec.Body)
	}
	kode := regexp.MustCompile(`"kode":"(PGJ-[0-9]+)"`).FindStringSubmatch(rec.Body.String())
	if kode == nil {
		t.Fatalf("kode pengajuan tidak ada: %s", rec.Body)
	}
	base := "/api/master/pengajuan/" + kode[1] + "/berkas/"

	if r := unggah(mux, c["abs1"], base+"slik", "slik.pdf", pdfContoh); r.Code != 200 {
		t.Fatalf("unggah PDF slik oleh ABS harus 200, dapat %d %s", r.Code, r.Body)
	}
	if r := unggah(mux, c["abs1"], base+"wawancara", "wawancara.mp4", mp4Contoh); r.Code != 200 {
		t.Fatalf("unggah MP4 wawancara harus 200, dapat %d %s", r.Code, r.Body)
	}
	if r := unggah(mux, c["abs1"], base+"slik", "palsu.pdf", []byte("bukan pdf sama sekali")); r.Code != 400 {
		t.Errorf("isi bukan PDF harus 400, dapat %d", r.Code)
	}
	if r := unggah(mux, c["abs1"], base+"slik", "slik.mp4", pdfContoh); r.Code != 400 {
		t.Errorf("ekstensi salah harus 400, dapat %d", r.Code)
	}
	if r := unggah(mux, c["abs1"], base+"asuransi", "a.mp4", pdfContoh); r.Code != 400 {
		t.Errorf("MP4 dengan isi PDF harus 400, dapat %d", r.Code)
	}
	if r := unggah(mux, c["keu"], base+"slik", "slik.pdf", pdfContoh); r.Code != 403 {
		t.Errorf("KEUANGAN tidak boleh mengunggah berkas pengajuan, dapat %d", r.Code)
	}
	if r := unggah(mux, c["abs1"], "/api/master/pengajuan/PGJ-9999/berkas/slik", "slik.pdf", pdfContoh); r.Code != 404 {
		t.Errorf("pengajuan tidak ada harus 404, dapat %d", r.Code)
	}

	list := do(mux, c["abs1"], "GET", "/api/master/pengajuan/"+kode[1]+"/berkas", "")
	if list.Code != 200 || !strings.Contains(list.Body.String(), `"slik":{"ada":true`) || !strings.Contains(list.Body.String(), `"asuransi":{"ada":false`) {
		t.Errorf("daftar berkas tidak sesuai: %d %s", list.Code, list.Body)
	}

	get := do(mux, c["abs1"], "GET", base+"slik", "")
	if get.Code != 200 {
		t.Fatalf("unduh berkas harus 200, dapat %d", get.Code)
	}
	isi, _ := io.ReadAll(get.Body)
	if !bytes.HasPrefix(isi, []byte("%PDF-")) {
		t.Errorf("isi berkas yang diunduh salah: %q", isi)
	}
	if r := do(mux, c["abs1"], "GET", base+"asuransi", ""); r.Code != 404 {
		t.Errorf("berkas belum diunggah harus 404, dapat %d", r.Code)
	}
}

func TestPengajuanIsianFormPengajuan(t *testing.T) {
	mux, c := setupBerkas(t)
	rec := do(mux, c["admin"], "POST", "/api/master/pengajuan", `{"nopen":"123","nama_pensiunan":"Siti","jenis_pinjaman":"SK"}`)
	kode := regexp.MustCompile(`"kode":"(PGJ-[0-9]+)"`).FindStringSubmatch(rec.Body.String())
	if kode == nil {
		t.Fatalf("buat pengajuan gagal: %d %s", rec.Code, rec.Body)
	}
	path := "/api/master/pengajuan/" + kode[1]
	ok := `{"nopen":"123","nama_pensiunan":"Siti","jenis_akad":"Syariah","jenis_margin":"Flat","kantor_bayar":"BRI","provinsi_ktp":"Jawa Barat","jenis_kelamin":"Perempuan","status_perkawinan":"Cerai Mati","tanggal_lahir_ktp":"1960-02-03"}`
	if r := do(mux, c["abs1"], "PUT", path, ok); r.Code != 200 {
		t.Fatalf("ubah form pengajuan oleh ABS harus 200, dapat %d %s", r.Code, r.Body)
	}
	for _, body := range []string{
		`{"nopen":"123","nama_pensiunan":"Siti","jenis_akad":"Konvensional"}`,
		`{"nopen":"123","nama_pensiunan":"Siti","provinsi_ktp":"Atlantis"}`,
		`{"nopen":"123","nama_pensiunan":"Siti","tanggal_skep":"03-02-1960"}`,
		`{"nopen":"123","nama_pensiunan":"Siti","ao":"AO-999"}`,
	} {
		if r := do(mux, c["abs1"], "PUT", path, body); r.Code != 400 {
			t.Errorf("isian tidak valid harus 400: %s → %d", body, r.Code)
		}
	}
	if r := do(mux, c["keu"], "PUT", path, ok); r.Code != 403 {
		t.Errorf("KEUANGAN tidak boleh mengubah pengajuan, dapat %d", r.Code)
	}
	opsi := do(mux, c["abs1"], "GET", "/api/pengajuan/opsi", "")
	if opsi.Code != 200 || !strings.Contains(opsi.Body.String(), `"unit_pelayanan"`) {
		t.Errorf("opsi form pengajuan harus 200: %d %s", opsi.Code, opsi.Body)
	}
}
