package sdmdata

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/koperasi-cempaka/backend/internal/absensi"
	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/master"
)

func TestGajiBersih(t *testing.T) {
	g := Gaji{GajiPokok: 5000000, Tunjangan: 500000}
	tb := Tambahan{Bonus: 200000, Lembur: 100000, Potongan: 300000}
	if got := GajiBersih(g, tb); got != 5500000 {
		t.Fatalf("gaji bersih = %d, mau 5500000", got)
	}
	if got := GajiBersih(g, Tambahan{}); got != 5500000 {
		t.Fatalf("tanpa tambahan = %d, mau 5500000", got)
	}
}

func TestPeriodeGajiAkses(t *testing.T) {
	forEachStore(t, testPeriodeGajiAkses)
}

func testPeriodeGajiAkses(t *testing.T, users auth.Users, store Store, mstore master.Repo) {
	e := setup(t, users, store, mstore)
	bukaPeriodeGaji(t, e, `{"tahun":2026,"bulan":12}`)
	for _, u := range []string{"keu", "mgr"} {
		expect(t, e.do(u, "GET", "/api/sdm/periode-gaji?periode=2026-12", ""), http.StatusForbidden, u+" lihat periode gaji")
	}
	expect(t, e.do("sdm1", "GET", "/api/sdm/periode-gaji?periode=2026-12", ""), http.StatusForbidden, "admin sdm tidak boleh lihat periode gaji (Mich, 2026-12-19)")
	expect(t, e.do("msdm", "GET", "/api/sdm/periode-gaji?periode=2026-12", ""), http.StatusOK, "manajer sdm lihat periode (boleh)")
	expect(t, e.do("keu", "PUT", "/api/sdm/periode-gaji/"+e.kode["keu"]+"?periode=2026-12", `{"bonus":1}`), http.StatusForbidden, "keu ubah periode")
}

func TestPeriodeGajiHitung(t *testing.T) {
	forEachStore(t, testPeriodeGajiHitung)
}

func testPeriodeGajiHitung(t *testing.T, users auth.Users, store Store, mstore master.Repo) {
	e := setup(t, users, store, mstore)
	bukaPeriodeGaji(t, e, `{"tahun":2026,"bulan":12}`)
	budi := e.kode["keu"]
	expect(t, e.do("msdm", "PUT", "/api/sdm/gaji/"+budi, `{"total":5500000}`), http.StatusOK, "set gaji")

	// Kesalahan isian ditolak.
	expect(t, e.do("msdm", "GET", "/api/sdm/periode-gaji?periode=2026-13", ""), http.StatusBadRequest, "periode salah")
	expect(t, e.do("msdm", "PUT", "/api/sdm/periode-gaji/KRY-999?periode=2026-12", `{"bonus":1}`), http.StatusNotFound, "karyawan tidak ada")

	expect(t, e.do("msdm", "PUT", "/api/sdm/periode-gaji/"+budi+"?periode=2026-12",
		`{"bonus":200000,"lembur":100000,"potongan":300000}`), http.StatusOK, "simpan tambahan")

	rec := e.do("msdm", "GET", "/api/sdm/periode-gaji?periode=2026-12", "")
	expect(t, rec, http.StatusOK, "lihat periode")
	var out struct {
		Rows []struct {
			Kode       string `json:"kode"`
			Bonus      int64  `json:"bonus"`
			Lembur     int64  `json:"lembur"`
			Potongan   int64  `json:"potongan"`
			GajiBersih int64  `json:"gaji_bersih"`
		} `json:"rows"`
		Total struct {
			GajiPokok  int64 `json:"gaji_pokok"`
			GajiBersih int64 `json:"gaji_bersih"`
			Potongan   int64 `json:"potongan"`
		} `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Rows) != 3 {
		t.Fatalf("jumlah baris = %d, mau 3 (semua karyawan)", len(out.Rows))
	}
	for _, r := range out.Rows {
		if r.Kode == budi && (r.Bonus != 200000 || r.Lembur != 100000 || r.Potongan != 300000 || r.GajiBersih != 5500000) {
			t.Fatalf("baris Budi salah: %+v", r)
		}
	}
	if out.Total.GajiBersih != 5500000 || out.Total.GajiPokok != 3575000 || out.Total.Potongan != 300000 {
		t.Fatalf("total salah: %+v", out.Total)
	}

	// Periode lain tidak ikut berubah: bonus, lembur, potongan kosong.
	bukaPeriodeGaji(t, e, `{"tahun":2027,"bulan":1}`)
	rec = e.do("msdm", "GET", "/api/sdm/periode-gaji?periode=2027-01", "")
	expect(t, rec, http.StatusOK, "lihat periode lain")
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Total.GajiBersih != 5500000 || out.Total.Potongan != 0 {
		t.Fatalf("periode 2027-01 terpengaruh: %+v", out.Total)
	}
}

func TestPotonganTerlambat(t *testing.T) {
	cases := []struct {
		pokok  int64
		jumlah int
		want   int64
	}{
		{5000000, 0, 0},
		{5000000, 3, 0},     // 3 kali atau kurang: tidak dipotong
		{5000000, 4, 19048}, // 1 hari: 5.000.000 × 8% ÷ 21 = 19.047,6 → 19.048
		{5000000, 5, 38095}, // akumulatif: 2 hari, 38.095,2 dibulatkan
		{5000000, 6, 57143}, // 3 hari, 57.142,9 dibulatkan
		{0, 10, 0},
	}
	for _, c := range cases {
		if got := PotonganTerlambat(c.pokok, c.jumlah); got != c.want {
			t.Fatalf("PotonganTerlambat(%d, %d) = %d, mau %d", c.pokok, c.jumlah, got, c.want)
		}
	}
}

func TestPeriodeGajiTerlambat(t *testing.T) {
	forEachStore(t, testPeriodeGajiTerlambat)
}

func testPeriodeGajiTerlambat(t *testing.T, users auth.Users, store Store, mstore master.Repo) {
	e := setup(t, users, store, mstore)
	bukaPeriodeGaji(t, e, `{"tahun":2026,"bulan":12}`)
	budi, siti := e.kode["keu"], e.kode["siti"]
	expect(t, e.do("msdm", "PUT", "/api/sdm/gaji/"+budi, `{"total":5500000}`), http.StatusOK, "set gaji budi")
	// Budi terlambat 4 kali, Siti 3 kali, pada Desember 2026. Siti tidak dipotong.
	for i, tgl := range []string{"2026-12-01", "2026-12-02", "2026-12-03", "2026-12-04"} {
		if err := e.absen.Masuk(absensi.Record{Karyawan: budi, Tanggal: tgl, Terlambat: true}); err != nil {
			t.Fatal(err)
		}
		_ = i
	}
	for _, tgl := range []string{"2026-12-01", "2026-12-02", "2026-12-03"} {
		if err := e.absen.Masuk(absensi.Record{Karyawan: siti, Tanggal: tgl, Terlambat: true}); err != nil {
			t.Fatal(err)
		}
	}
	rec := e.do("msdm", "GET", "/api/sdm/periode-gaji?periode=2026-12", "")
	expect(t, rec, http.StatusOK, "lihat periode")
	var out struct {
		Rows []struct {
			Kode              string `json:"kode"`
			Terlambat         int    `json:"terlambat"`
			PotonganTerlambat int64  `json:"potongan_terlambat"`
			Potongan          int64  `json:"potongan"`
			GajiBersih        int64  `json:"gaji_bersih"`
		} `json:"rows"`
		Total struct {
			Potongan int64 `json:"potongan"`
		} `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	for _, r := range out.Rows {
		switch r.Kode {
		case budi:
			if r.Terlambat != 4 || r.PotonganTerlambat != 13619 || r.Potongan != 13619 || r.GajiBersih != 5500000-13619 {
				t.Fatalf("baris Budi salah: %+v", r)
			}
		case siti:
			if r.Terlambat != 3 || r.PotonganTerlambat != 0 {
				t.Fatalf("baris Siti salah: %+v", r)
			}
		}
	}
	if out.Total.Potongan != 13619 {
		t.Fatalf("total potongan = %d, mau 13619", out.Total.Potongan)
	}
}

// Bonus, lembur, dan potongan manual boleh minus: mengurangi nilai otomatis di Periode Gaji.
func TestPeriodeGajiMinus(t *testing.T) {
	forEachStore(t, testPeriodeGajiMinus)
}

func testPeriodeGajiMinus(t *testing.T, users auth.Users, store Store, mstore master.Repo) {
	e := setup(t, users, store, mstore)
	bukaPeriodeGaji(t, e, `{"tahun":2026,"bulan":12}`)
	budi := e.kode["keu"]
	expect(t, e.do("msdm", "PUT", "/api/sdm/gaji/"+budi, `{"total":5500000}`), http.StatusOK, "set gaji")
	expect(t, e.do("msdm", "PUT", "/api/sdm/periode-gaji/"+budi+"?periode=2026-12",
		`{"bonus":-100000,"lembur":0,"potongan":-50000}`), http.StatusOK, "simpan minus")
	rec := e.do("msdm", "GET", "/api/sdm/periode-gaji?periode=2026-12", "")
	expect(t, rec, http.StatusOK, "lihat periode")
	var out struct {
		Rows []struct {
			Kode       string `json:"kode"`
			Bonus      int64  `json:"bonus"`
			Potongan   int64  `json:"potongan"`
			GajiBersih int64  `json:"gaji_bersih"`
		} `json:"rows"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	for _, r := range out.Rows {
		if r.Kode == budi && (r.Bonus != -100000 || r.Potongan != -50000 || r.GajiBersih != 5450000) {
			t.Fatalf("baris Budi salah: %+v (mau bonus -100000, potongan -50000, gaji bersih 5450000)", r)
		}
	}
}

func TestBagikanTotal(t *testing.T) {
	cases := []struct {
		total int64
		want  BagianGaji
	}{
		{10000000, BagianGaji{GajiPokok: 6500000, TunjJabatan: 2000000, TunjMakan: 800000, TunjTransport: 700000}},
		// Pembulatan: transport = sisa supaya jumlah bagian selalu sama dengan total.
		{1234567, BagianGaji{GajiPokok: 802469, TunjJabatan: 246913, TunjMakan: 98765, TunjTransport: 86420}},
		{0, BagianGaji{}},
	}
	for _, c := range cases {
		got := BagikanTotal(c.total)
		if got != c.want {
			t.Fatalf("BagikanTotal(%d) = %+v, mau %+v", c.total, got, c.want)
		}
		if sum := got.GajiPokok + got.TunjJabatan + got.TunjMakan + got.TunjTransport; sum != c.total {
			t.Fatalf("jumlah bagian %d ≠ total %d", sum, c.total)
		}
	}
}

// bukaPeriodeGaji membuat periode di daftar periode gaji (wajib sebelum periode bisa diisi).
func bukaPeriodeGaji(t *testing.T, e env, body string) {
	t.Helper()
	expect(t, e.do("msdm", "POST", "/api/sdm/periode", body), http.StatusOK, "buat periode "+body)
}

func TestGajiBersihLengkap(t *testing.T) {
	g := Gaji{GajiPokok: 5000000, Tunjangan: 500000}
	tb := Tambahan{TunjKomunikasi: 150000, Bonus: 200000, Lembur: 100000, Potongan: 300000,
		BPJSKesehatan: 100000, BPJSKetenagakerjaan: 200000, PPh: 250000, Iuran: 50000, PotonganPinjaman: 150000}
	// Tunjangan dan bonus: 5.950.000. Potongan: 1.050.000. Gaji bersih: 4.900.000.
	if got := GajiBersih(g, tb); got != 4900000 {
		t.Fatalf("gaji bersih lengkap = %d, mau 4900000", got)
	}
	if err := ValidasiTambahan(tb); err != nil {
		t.Fatalf("isian wajar ditolak: %v", err)
	}
	if err := ValidasiTambahan(Tambahan{PPh: -1}); err == nil {
		t.Fatal("PPh negatif harus ditolak")
	}
}

func TestPeriodeGajiTunjanganPotongan(t *testing.T) {
	forEachStore(t, testPeriodeGajiTunjanganPotongan)
}

func testPeriodeGajiTunjanganPotongan(t *testing.T, users auth.Users, store Store, mstore master.Repo) {
	e := setup(t, users, store, mstore)
	bukaPeriodeGaji(t, e, `{"tahun":2026,"bulan":12}`)
	budi := e.kode["keu"]
	expect(t, e.do("msdm", "PUT", "/api/sdm/gaji/"+budi, `{"total":5500000}`), http.StatusOK, "set gaji")
	expect(t, e.do("msdm", "PUT", "/api/sdm/periode-gaji/"+budi+"?periode=2026-12", `{"pph":-1}`), http.StatusBadRequest, "pph negatif ditolak")
	expect(t, e.do("msdm", "PUT", "/api/sdm/periode-gaji/"+budi+"?periode=2026-12",
		`{"tunj_komunikasi":150000,"bpjs_kesehatan":100000,"bpjs_ketenagakerjaan":200000,"pph":250000,"iuran":50000,"potongan_pinjaman":150000}`),
		http.StatusOK, "simpan tunjangan dan potongan")

	rec := e.do("msdm", "GET", "/api/sdm/periode-gaji?periode=2026-12", "")
	expect(t, rec, http.StatusOK, "lihat periode")
	var out struct {
		Rows []struct {
			Kode                string `json:"kode"`
			TunjKomunikasi      int64  `json:"tunj_komunikasi"`
			BPJSKesehatan       int64  `json:"bpjs_kesehatan"`
			BPJSKetenagakerjaan int64  `json:"bpjs_ketenagakerjaan"`
			PPh                 int64  `json:"pph"`
			Iuran               int64  `json:"iuran"`
			PotonganPinjaman    int64  `json:"potongan_pinjaman"`
			GajiBersih          int64  `json:"gaji_bersih"`
		} `json:"rows"`
		Total struct {
			TunjKomunikasi int64 `json:"tunj_komunikasi"`
			PPh            int64 `json:"pph"`
			GajiBersih     int64 `json:"gaji_bersih"`
		} `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	for _, r := range out.Rows {
		if r.Kode == budi && (r.TunjKomunikasi != 150000 || r.BPJSKesehatan != 100000 || r.BPJSKetenagakerjaan != 200000 ||
			r.PPh != 250000 || r.Iuran != 50000 || r.PotonganPinjaman != 150000 || r.GajiBersih != 4900000) {
			t.Fatalf("baris Budi salah: %+v", r)
		}
	}
	if out.Total.TunjKomunikasi != 150000 || out.Total.PPh != 250000 {
		t.Fatalf("total salah: %+v", out.Total)
	}
}
