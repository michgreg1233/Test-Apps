package simulasi

import (
	"strings"
	"testing"
	"time"

	"github.com/koperasi-cempaka/backend/internal/master"
)

var bank = master.Row{
	"kode": "BNK-001", "nama_bank": "Bank Uji", "kantor_bayar": []string{"POS", "BRI"},
	"produk": []master.Produk{
		{Produk: "Reguler", UsiaMasuk: 40, UsiaLunas: 75, MaksTenor: 180, RateCBD: 21, RateBank: 16, Asuransi: 3},
		{Produk: "Platinum", UsiaMasuk: 70, UsiaLunas: 85, MaksTenor: 120, RateCBD: 21, RateBank: 16, Asuransi: 3},
	},
	"maks_plafon": int64(300000000), "limit_bank": int64(1000000000),
	"admin": 1.5, "provisi": 1.0, "provisi_asabri": 0.5, "asuransi": 3.0, "bop": 2.0,
	"simpanan_koperasi": int64(100000), "tatalaksana": int64(250000), "mutasi": int64(150000),
}

func base() Input {
	return Input{JenisPinjaman: "SK", Nopen: "123", NamaPensiunan: "Budi", TanggalInput: "2026-12-14", JenisPensiunan: "Sendiri",
		KelompokPensiun: "Taspen", TanggalLahir: "1966-06-20", StatusPembiayaan: "SK Ditangan", SumberDana: "BNK-001",
		Tenor: "120", Plafon: "100.000.000", Deviasi: "1", KantorBayar: "POS"}
}

func TestHitung(t *testing.T) {
	h, err := Hitung(base(), bank)
	if err != nil {
		t.Fatal(err)
	}
	// Lahir 20 Jun 1966, input 14 Des 2026 → 60 th 5 bln; +120 bln → 70 th 5 bln.
	if h.UsiaMasuk != (Usia{Tahun: 60, Bulan: 5}) || h.UsiaLunas != (Usia{Tahun: 70, Bulan: 5}) {
		t.Fatalf("usia salah: %+v %+v", h.UsiaMasuk, h.UsiaLunas)
	}
	if len(h.Produk) != 1 || h.Produk[0].Produk != "Reguler" {
		t.Fatalf("produk harus Reguler: %+v", h.Produk)
	}
	if h.TotalBOP != 1 {
		t.Errorf("total BOP = BOP bank 2 − deviasi 1 = 1, dapat %v", h.TotalBOP)
	}
	if h.Usia != (Usia{60, 5, 24}) {
		t.Errorf("usia 20 Jun 1966 → 14 Des 2026 = 60 th 5 bln 24 hr, dapat %+v", h.Usia)
	}
	// Administrasi 1,5% + provisi 1% = 2,5jt. Asuransi (satu baris) = 3% × 100jt + BOP (2% − 1%) × 100jt
	// + tatalaksana 250rb = 4,25jt. Total 6,75jt. Angsuran =-PMT(21%/12;120;100jt) = 1.999.317; dimuka 0.
	if h.Angsuran != 1999317 || h.TotalPotongan != 6750000 || h.TerimaBersih != 93250000 {
		t.Errorf("angsuran %v potongan %v terima %v", h.Angsuran, h.TotalPotongan, h.TerimaBersih)
	}
	if len(h.Peringatan) != 0 {
		t.Errorf("tidak boleh ada peringatan: %v", h.Peringatan)
	}

	in := base()
	in.KelompokPensiun, in.StatusPembiayaan = "Asabri", "Mutasi Take Over"
	h, _ = Hitung(in, bank)
	// Asabri menambah provisi ASABRI 0,5% (500rb); mutasi 150rb masuk baris Asuransi.
	if h.TotalPotongan != 6750000+500000+150000 {
		t.Errorf("Asabri + mutasi harus menambah provisi ASABRI dan mutasi: %v", h.TotalPotongan)
	}
}

// Susunan seperti contoh tampilan pengajuan: plafon 128,4jt, tenor 144, admin 4%, provisi 2%,
// Kop+Tab 150rb, 2× angsuran di muka, pelunasan 25jt, gaji 2,5jt.
func TestContohPengajuan(t *testing.T) {
	b := master.Row{"kantor_bayar": []string{"POS"}, "admin": 4.0, "provisi": 2.0,
		"simpanan_koperasi": int64(100000), "keanggotaan_koperasi": int64(50000),
		"produk": []master.Produk{{Produk: "Reguler", UsiaMasuk: 40, UsiaLunas: 75, RateCBD: 21, RateBank: 16}}}
	in := base()
	in.TanggalLahir, in.Tenor, in.Plafon, in.GajiBersih = "1970-11-25", "144", "Rp 128.400.000", "2.500.000"
	in.PotonganDimuka, in.PelunasanTakeOver, in.Deviasi = "2", "25.000.000", ""
	h, err := Hitung(in, b)
	if err != nil {
		t.Fatal(err)
	}
	if h.Usia != (Usia{56, 0, 19}) {
		t.Errorf("usia harus 56 th 0 bln 19 hr: %+v", h.Usia)
	}
	ang := Angsuran(128400000, 144, 21) // -PMT(1,75%;144;128.400.000) = 2.448.332,67
	if ang != 2448333 || h.Angsuran != ang || h.SisaGaji != 2500000-ang {
		t.Errorf("angsuran %v sisa %v", h.Angsuran, h.SisaGaji)
	}
	// Administrasi 4% + provisi 2% + Kop+Tab (keanggotaan 50rb; tanpa pembukaan rekening di data ini).
	if h.TotalPotongan != 5136000+2568000+50000 || h.AngsuranDimuka != 2*ang {
		t.Errorf("potongan %v dimuka %v", h.TotalPotongan, h.AngsuranDimuka)
	}
	if h.TerimaBersih != 128400000-7754000-2*ang-25000000 {
		t.Errorf("terima bersih %v", h.TerimaBersih)
	}
}

// Total BOP = BOP bank − deviasi + (Extra BOP ÷ plafon × 100%); Extra BOP dan pelunasan
// take over memotong terima bersih.
func TestBOP(t *testing.T) {
	in := base()
	in.ExtraBOP, in.PelunasanTakeOver = "1.000.000", "10.000.000"
	h, err := Hitung(in, bank)
	if err != nil {
		t.Fatal(err)
	}
	if h.TotalBOP != 2 || h.ExtraBOPPersen != 1 || h.ExtraBOP != 1000000 {
		t.Errorf("2 − 1 + 1jt/100jt = 2%%, dapat total %v extra %v%% %v", h.TotalBOP, h.ExtraBOPPersen, h.ExtraBOP)
	}
	// Extra BOP 1jt ikut baris Asuransi (BOP 1jt + extra 1jt): 100jt − 7,75jt − pelunasan 10jt.
	if h.TerimaBersih != 82250000 {
		t.Errorf("terima bersih harus dikurangi Extra BOP (lewat Asuransi) dan pelunasan: %v", h.TerimaBersih)
	}

	// Extra BOP maksimal 2% plafon: 2,5jt (2,5%) ditolak.
	in.ExtraBOP = "2.500.000"
	if _, err := Hitung(in, bank); err == nil || !strings.Contains(err.Error(), "2%") {
		t.Errorf("Extra BOP 2,5%% harus ditolak: %v", err)
	}
	// BOP bank 6,5% + Extra BOP 1,5% = 8% > 7%: ditolak.
	bop65 := master.Row{}
	for k, v := range bank {
		bop65[k] = v
	}
	bop65["bop"] = 6.5
	in.Deviasi, in.ExtraBOP = "0", "1.500.000"
	if _, err := Hitung(in, bop65); err == nil || !strings.Contains(err.Error(), "7%") {
		t.Errorf("Total BOP 8%% harus ditolak: %v", err)
	}
	// BOP bank 6% + Extra BOP 1% = 7%: tepat batas, boleh.
	bop6 := master.Row{}
	for k, v := range bank {
		bop6[k] = v
	}
	bop6["bop"] = 6.0
	in.ExtraBOP = "1.000.000"
	if h, err := Hitung(in, bop6); err != nil || h.TotalBOP != 7 {
		t.Errorf("Total BOP tepat 7%% harus diterima: %v %v", h.TotalBOP, err)
	}
	in.Deviasi, in.ExtraBOP = "2", "" // BOP bank 1 − 2 < 0
	bopKecil := master.Row{}
	for k, v := range bank {
		bopKecil[k] = v
	}
	bopKecil["bop"] = 1.0
	if _, err := Hitung(in, bopKecil); err == nil {
		t.Error("deviasi lebih besar dari BOP harus ditolak")
	}
}

// Asuransi = (asuransi bank + 3% bila bukan pensiunan Sendiri + 2% bila usia lunas di atas 85 th) × plafon.
func TestAsuransi(t *testing.T) {
	tanpaAsuransi := master.Row{
		"kode": "BNK-002", "nama_bank": "Bank Tanpa Asuransi", "kantor_bayar": []string{"POS"},
		"produk":      []master.Produk{{Produk: "Reguler", UsiaMasuk: 40, UsiaLunas: 75, MaksTenor: 180, RateCBD: 21, RateBank: 16, Asuransi: 0}},
		"maks_plafon": int64(300000000), "limit_bank": int64(1000000000),
		"admin": 1.5, "provisi": 1.0, "provisi_asabri": 0.5, "asuransi": 0.0, "bop": 2.0,
		"simpanan_koperasi": int64(100000), "tatalaksana": int64(250000), "mutasi": int64(150000),
	}
	asuransi := func(h Hasil) Potongan {
		for _, p := range h.Potongan {
			if p.Nama == "Asuransi" {
				return p
			}
		}
		return Potongan{}
	}
	for _, c := range []struct {
		nama, jenis, lahir string
		bank               master.Row
		persen             float64
	}{
		{"sendiri", "Sendiri", "1966-06-20", bank, 3},
		{"janda", "Janda", "1966-06-20", bank, 6},
		{"yatim", "Yatim", "1966-06-20", bank, 6},
		{"duda", "Duda", "1966-06-20", bank, 6},
		{"sendiri lunas 90 th", "Sendiri", "1946-06-20", bank, 5},
		{"duda lunas 90 th", "Duda", "1946-06-20", bank, 8},
		{"lunas tepat 85 th", "Sendiri", "1951-12-14", bank, 3},
		{"asuransi produk kosong, janda", "Janda", "1966-06-20", tanpaAsuransi, 3},
	} {
		in := base()
		in.JenisPensiunan, in.TanggalLahir, in.Deviasi = c.jenis, c.lahir, "0"
		h, err := Hitung(in, c.bank)
		if err != nil {
			t.Fatalf("%s: %v", c.nama, err)
		}
		p := asuransi(h)
		// Baris Asuransi memuat persen × plafon (persen dihitung dari produk + jenis + usia).
		if h.AsuransiPersen != c.persen || p.Nama == "" || p.Jumlah < 100000000*c.persen/100 {
			t.Errorf("%s: asuransi harus %v%% × 100jt di dalam baris Asuransi, dapat %v%% %v (%s)", c.nama, c.persen, h.AsuransiPersen, p.Jumlah, p.Dasar)
		}
	}
}

func TestPeringatan(t *testing.T) {
	in := base()
	in.Tenor, in.Plafon = "200", "400.000.000"
	h, err := Hitung(in, bank)
	if err != nil {
		t.Fatal(err)
	}
	all := strings.Join(h.Peringatan, " | ")
	// 60 th 5 bln + 200 bln = 77 th 1 bln → di luar Reguler (maks 75), di bawah Platinum (min 70 masuk).
	for _, want := range []string{"tidak masuk produk", "maksimum plafon"} {
		if !strings.Contains(all, want) {
			t.Errorf("peringatan harus memuat %q: %s", want, all)
		}
	}
	in = base()
	in.Tenor, in.TanggalLahir = "190", "1976-06-20"
	h, _ = Hitung(in, bank)
	if !strings.Contains(strings.Join(h.Peringatan, " "), "maksimum tenor produk Reguler") {
		t.Errorf("tenor 190 > 180 harus diperingatkan: %v", h.Peringatan)
	}
}

func TestValidasi(t *testing.T) {
	for name, mod := range map[string]func(*Input){
		"kantor bayar bukan milik bank": func(i *Input) { i.KantorBayar = "BTN" },
		"potongan dimuka 6":             func(i *Input) { i.PotonganDimuka = "6" },
		"tanpa plafon":                  func(i *Input) { i.Plafon = "" },
		"jenis pensiunan salah":         func(i *Input) { i.JenisPensiunan = "Anak" },
		"lahir setelah input":           func(i *Input) { i.TanggalLahir = "2027-01-01" },
		"jenis pinjaman salah":          func(i *Input) { i.JenisPinjaman = "KUR" },
		"deviasi di luar 0/1/2":         func(i *Input) { i.Deviasi = "0,5" },
		"tenor nol":                     func(i *Input) { i.Tenor = "0" },
	} {
		in := base()
		mod(&in)
		if _, err := Hitung(in, bank); err == nil {
			t.Errorf("%s: harus ditolak", name)
		}
	}
}

// Angsuran net = PMT(CBD) − simpanan; angsuran eff = PMT(rate bank produk); BAA = angsuran net − angsuran eff.
func TestAngsuranEffBAA(t *testing.T) {
	h, err := Hitung(base(), bank)
	if err != nil {
		t.Fatal(err)
	}
	// Total = PMT 21%/12, 120 bln, 100jt = 1.999.317; simpanan 100.000 → net 1.899.317.
	// Eff = PMT 16%/12 (rate bank Reguler) = 1.675.131; BAA = 1.899.317 − 1.675.131 = 224.186.
	if h.Angsuran != 1999317 || h.Simpanan != 100000 || h.AngsuranNet != 1899317 {
		t.Fatalf("angsuran %v simpanan %v net %v", h.Angsuran, h.Simpanan, h.AngsuranNet)
	}
	if h.AngsuranEff != 1675131 || h.BAA != 224186 {
		t.Errorf("eff %v BAA %v", h.AngsuranEff, h.BAA)
	}
	if h.ProdukDipakai.Produk != "Reguler" || h.RateBank != 16 || h.SukuBunga != 21 {
		t.Errorf("produk dipakai %+v rate bank %v cbd %v", h.ProdukDipakai, h.RateBank, h.SukuBunga)
	}
	if want := 100000000 - h.TotalPotongan - h.AngsuranDimuka; h.TerimaBersih != want {
		t.Errorf("BAA tidak boleh masuk terima bersih: dapat %v, harus %v", h.TerimaBersih, want)
	}
}

// Tenor rekomendasi = bulan dari tanggal input ke tanggal usia lunas produk, dibatasi maks tenor produk.
func TestTenorRekomendasi(t *testing.T) {
	lahir, _ := time.Parse("2006-01-02", "1966-06-20")
	tgl, _ := time.Parse("2006-01-02", "2026-12-14")
	reg := bank["produk"].([]master.Produk)[0] // Reguler: usia masuk 40, lunas 75, maks tenor 180
	if got := TenorRekomendasi(lahir, tgl, reg); got != 174 {
		t.Errorf("tenor Reguler harus 174 bln (lunas 20/06/2041), dapat %d", got)
	}
	plat := bank["produk"].([]master.Produk)[1] // Platinum: usia masuk 70, belum terpenuhi
	if got := TenorRekomendasi(lahir, tgl, plat); got != 0 {
		t.Errorf("Platinum belum masuk usia, harus 0, dapat %d", got)
	}
	cap := reg
	cap.MaksTenor = 120
	if got := TenorRekomendasi(lahir, tgl, cap); got != 120 {
		t.Errorf("harus dibatasi maks tenor bank 120, dapat %d", got)
	}
}
