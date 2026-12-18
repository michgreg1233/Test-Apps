// Package simulasi menghitung Simulasi Pinjaman (menu Pelayanan).
//
// Total angsuran memakai =-PMT(rate CBD/12; Tenor; Plafon), angsuran eff =-PMT(rate bank/12; Tenor; Plafon),
// rate dan asuransi per produk (ketentuan Mich).
// Terima bersih = plafon − jumlah biaya potongan − angsuran di muka − Extra BOP −
// pelunasan take over. Total BOP = BOP bank − deviasi + Extra BOP ÷ plafon, maks 7%.
package simulasi

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/koperasi-cempaka/backend/internal/master"
)

// Tambahan asuransi di atas baseline asuransi bank (ketentuan Mich):
// pensiunan Janda/Yatim/Duda +3%, usia lunas di atas 85 tahun +2%.
const (
	AsuransiBukanSendiri = 3.0
	AsuransiUsiaLanjut   = 2.0
	BatasUsiaLanjut      = 85 // tahun
)

var (
	JenisPinjaman    = []string{"SK", "Non SK", "Non SK FAS 2"}
	DeviasiBOP       = []string{"0", "1", "2"} // persen
	JenisPensiunan   = []string{"Sendiri", "Janda", "Yatim", "Duda"}
	KelompokPensiun  = []string{"Taspen", "Asabri"}
	StatusPembiayaan = []string{"SK Ditangan", "Mutasi", "Mutasi Take Over", "Take Over", "Lunas Jatuh Tempo", "Mutasi Lunas Jatuh Tempo"}
)

// Input adalah isian form simulasi.
type Input struct {
	JenisPinjaman        string `json:"jenis_pinjaman"`
	Nopen                string `json:"nopen"`
	NamaPensiunan        string `json:"nama_pensiunan"`
	TanggalInput         string `json:"tanggal_input"`
	JenisPensiunan       string `json:"jenis_pensiunan"`
	KelompokPensiun      string `json:"kelompok_pensiun"`
	TanggalLahir         string `json:"tanggal_lahir"`
	GajiBersih           string `json:"gaji_bersih"`
	StatusPembiayaan     string `json:"status_pembiayaan"`
	SumberDana           string `json:"sumber_dana"` // kode bank
	PembiayaanSebelumnya string `json:"pembiayaan_sebelumnya"`
	Tenor                string `json:"tenor"` // bulan
	Plafon               string `json:"plafon"`
	Deviasi              string `json:"deviasi"` // persen
	ExtraBOP             string `json:"extra_bop"`
	PelunasanTakeOver    string `json:"pelunasan_take_over"`
	PotonganDimuka       string `json:"potongan_dimuka"` // 0–5
	KantorBayarSebelum   string `json:"kantor_bayar_sebelum"`
	KantorBayar          string `json:"kantor_bayar"`
}

type Usia struct {
	Tahun int `json:"tahun"`
	Bulan int `json:"bulan"`
	Hari  int `json:"hari"`
}

func usiaDari(bulan int) Usia { return Usia{Tahun: bulan / 12, Bulan: bulan % 12} }

type Potongan struct {
	Nama   string  `json:"nama"`
	Dasar  string  `json:"dasar"` // mis. "2% × plafon" atau "nominal bank"
	Jumlah float64 `json:"jumlah"`
}

// Hasil adalah keluaran simulasi.
type Hasil struct {
	Usia           Usia            `json:"usia"` // usia tepat pada tanggal input
	UsiaMasuk      Usia            `json:"usia_masuk"`
	UsiaLunas      Usia            `json:"usia_lunas"`
	Produk         []master.Produk `json:"produk"` // produk bank yang cocok dengan usia
	BOPBank        float64         `json:"bop_bank"`
	Deviasi        float64         `json:"deviasi"`
	ExtraBOP       float64         `json:"extra_bop"`
	ExtraBOPPersen float64         `json:"extra_bop_persen"` // Extra BOP ÷ plafon × 100
	TotalBOP       float64         `json:"total_bop"`        // BOP bank − deviasi + ExtraBOPPersen
	SukuBunga      float64         `json:"suku_bunga"`       // rate CBD produk yang dipakai (%/tahun)
	RateBank       float64         `json:"rate_bank"`        // rate bank produk yang dipakai (%/tahun)
	ProdukDipakai  master.Produk   `json:"produk_dipakai"`
	Angsuran       float64         `json:"angsuran"` // total angsuran (PMT)
	Simpanan       float64         `json:"simpanan_koperasi"`
	AngsuranNet    float64         `json:"angsuran_net"` // total angsuran − simpanan koperasi
	BAA            float64         `json:"baa"`          // admin% + provisi% (× angsuran net) + keanggotaan + pembukaan rekening
	AngsuranEff    float64         `json:"angsuran_eff"` // angsuran net − BAA
	GajiBersih     float64         `json:"gaji_bersih"`
	SisaGaji       float64         `json:"sisa_gaji"`
	Potongan       []Potongan      `json:"potongan"`
	AsuransiPersen float64         `json:"asuransi_persen"` // baseline bank + jenis pensiun + usia lanjut
	TotalPotongan  float64         `json:"total_potongan"`  // jumlah biaya potongan
	PotonganDimuka int             `json:"potongan_dimuka"`
	AngsuranDimuka float64         `json:"angsuran_dimuka"`
	Pelunasan      float64         `json:"pelunasan"`
	TerimaBersih   float64         `json:"terima_bersih"`
	Tahap1         float64         `json:"pencairan_tahap1"` // 70% terima bersih
	Tahap2         float64         `json:"pencairan_tahap2"` // 30% terima bersih
	Peringatan     []string        `json:"peringatan"`
	Rekomendasi    []Rekomendasi   `json:"rekomendasi"` // tenor maksimal per produk yang masih cocok
}

// Angsuran = -PMT(bungaTahunan%/12; tenor; plafon), dibulatkan ke rupiah.
func Angsuran(plafon float64, tenor int, bungaTahunan float64) float64 {
	r := bungaTahunan / 100 / 12
	if r == 0 {
		return math.Round(plafon / float64(tenor))
	}
	return math.Round(plafon * r / (1 - math.Pow(1+r, -float64(tenor))))
}

// usiaTepat menghitung usia tahun-bulan-hari dari tanggal lahir a sampai b.
func usiaTepat(a, b time.Time) Usia {
	m := bulanAntara(a, b)
	anchor := a.AddDate(0, m, 0)
	// AddDate menormalkan 31 → tanggal 1 bulan berikutnya; mundurkan bila melewati b.
	for anchor.After(b) {
		m--
		anchor = a.AddDate(0, m, 0)
	}
	return Usia{m / 12, m % 12, int(b.Sub(anchor).Hours() / 24)}
}

type InputError string

func (e InputError) Error() string { return string(e) }

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// rupiah membaca nominal "1.500.000" / "Rp 1500000"; kosong = 0.
func rupiah(label, v string, required bool) (float64, error) {
	clean := strings.NewReplacer("Rp", "", "rp", "", " ", "", ".", "").Replace(v)
	if clean == "" {
		if required {
			return 0, InputError(label + " wajib diisi")
		}
		return 0, nil
	}
	n, err := strconv.ParseInt(clean, 10, 64)
	if err != nil || n < 0 {
		return 0, InputError(label + " harus nominal rupiah (mis. 1500000)")
	}
	return float64(n), nil
}

func tanggal(label, v string) (time.Time, error) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(v))
	if err != nil {
		return t, InputError(label + " wajib diisi dengan format tanggal")
	}
	return t, nil
}

// bulanAntara menghitung umur dalam bulan penuh dari a ke b.
func bulanAntara(a, b time.Time) int {
	m := (b.Year()-a.Year())*12 + int(b.Month()) - int(a.Month())
	if b.Day() < a.Day() {
		m--
	}
	return m
}

// Rekomendasi adalah tenor maksimal yang disarankan untuk satu produk bank.
type Rekomendasi struct {
	Produk string `json:"produk"`
	Tenor  int    `json:"tenor"` // bulan
}

// TenorRekomendasi: bulan dari tanggal input sampai tanggal usia lunas produk, dibatasi maks tenor
// produk (per bank). 0 bila usia masuk belum terpenuhi atau tanggal usia lunas sudah lewat.
func TenorRekomendasi(lahir, tglInput time.Time, p master.Produk) int {
	if bulanAntara(lahir, tglInput) < p.UsiaMasuk*12 {
		return 0
	}
	lunas := lahir.AddDate(p.UsiaLunas, 0, 0)
	t := bulanAntara(tglInput, lunas)
	if p.MaksTenor > 0 && t > p.MaksTenor {
		t = p.MaksTenor
	}
	if t < 0 {
		return 0
	}
	return t
}

func num(v any) float64 {
	switch x := v.(type) {
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case float64:
		return x
	}
	return 0
}

func rp(x float64) string {
	s := strconv.FormatInt(int64(math.Round(x)), 10)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return "Rp " + b.String()
}

func bulat4(x float64) float64 { return math.Round(x*10000) / 10000 }

func pct(x float64) string {
	return strings.Replace(strconv.FormatFloat(x, 'f', -1, 64), ".", ",", 1) + "%"
}

// Hitung memvalidasi isian lalu menghitung usia, produk yang cocok, batas, dan potongan.
func Hitung(in Input, bank master.Row) (Hasil, error) {
	var h Hasil
	if !contains(JenisPinjaman, in.JenisPinjaman) {
		return h, InputError("Pilih jenis pinjaman: " + strings.Join(JenisPinjaman, ", "))
	}
	if strings.TrimSpace(in.NamaPensiunan) == "" {
		return h, InputError("Nama pensiunan wajib diisi")
	}
	if strings.TrimSpace(in.Nopen) == "" {
		return h, InputError("Nopen wajib diisi")
	}
	if !contains(JenisPensiunan, in.JenisPensiunan) {
		return h, InputError("Pilih jenis pensiunan: " + strings.Join(JenisPensiunan, ", "))
	}
	if !contains(KelompokPensiun, in.KelompokPensiun) {
		return h, InputError("Pilih kelompok pensiun: " + strings.Join(KelompokPensiun, ", "))
	}
	if !contains(StatusPembiayaan, in.StatusPembiayaan) {
		return h, InputError("Pilih status pembiayaan")
	}
	tglInput, err := tanggal("Tanggal input", in.TanggalInput)
	if err != nil {
		return h, err
	}
	lahir, err := tanggal("Tanggal lahir", in.TanggalLahir)
	if err != nil {
		return h, err
	}
	if !lahir.Before(tglInput) {
		return h, InputError("Tanggal lahir harus sebelum tanggal input")
	}
	gaji, err := rupiah("Gaji bersih", in.GajiBersih, false)
	if err != nil {
		return h, err
	}
	tenor, err := strconv.Atoi(strings.TrimSpace(in.Tenor))
	if err != nil || tenor <= 0 || tenor > 600 {
		return h, InputError("Tenor wajib diisi dalam bulan (bilangan bulat)")
	}
	plafon, err := rupiah("Plafon", in.Plafon, true)
	if err != nil {
		return h, err
	}
	if plafon <= 0 {
		return h, InputError("Plafon harus lebih dari 0")
	}
	deviasi := 0.0
	if d := strings.TrimSpace(strings.TrimSuffix(in.Deviasi, "%")); d != "" {
		if !contains(DeviasiBOP, d) {
			return h, InputError("Deviasi BOP harus salah satu dari: " + strings.Join(DeviasiBOP, ", ") + " (%)")
		}
		deviasi, _ = strconv.ParseFloat(d, 64)
	}
	extraBOP, err := rupiah("Extra BOP", in.ExtraBOP, false)
	if err != nil {
		return h, err
	}
	pelunasan, err := rupiah("Pelunasan take over", in.PelunasanTakeOver, false)
	if err != nil {
		return h, err
	}
	pd := 0
	if s := strings.TrimSpace(in.PotonganDimuka); s != "" {
		if pd, err = strconv.Atoi(s); err != nil || pd < 0 || pd > 5 {
			return h, InputError("Potongan di muka harus 0–5")
		}
	}
	h.PotonganDimuka = pd
	kantor, _ := bank["kantor_bayar"].([]string)
	if !contains(kantor, in.KantorBayar) {
		return h, InputError(fmt.Sprintf("Pilih kantor bayar yang tersedia di bank ini: %s", strings.Join(kantor, ", ")))
	}

	// Usia saat input dan saat lunas (usia masuk + tenor).
	h.Usia = usiaTepat(lahir, tglInput)
	masuk := bulanAntara(lahir, tglInput)
	lunas := masuk + tenor
	h.UsiaMasuk, h.UsiaLunas = usiaDari(masuk), usiaDari(lunas)

	// Produk bank yang cocok: usia masuk ≥ batas usia masuk dan usia lunas ≤ batas usia lunas.
	produkBank, _ := bank["produk"].([]master.Produk)
	h.Produk = []master.Produk{}
	for _, p := range produkBank {
		if masuk >= p.UsiaMasuk*12 && lunas <= p.UsiaLunas*12 {
			h.Produk = append(h.Produk, p)
		}
	}
	h.Peringatan = []string{}
	warn := func(f string, a ...any) { h.Peringatan = append(h.Peringatan, fmt.Sprintf(f, a...)) }
	if len(h.Produk) == 0 {
		var names []string
		for _, p := range produkBank {
			names = append(names, fmt.Sprintf("%s %d–%d th", p.Produk, p.UsiaMasuk, p.UsiaLunas))
		}
		warn("Usia masuk %d th %d bln dan usia lunas %d th %d bln tidak masuk produk mana pun di bank ini (%s).",
			h.UsiaMasuk.Tahun, h.UsiaMasuk.Bulan, h.UsiaLunas.Tahun, h.UsiaLunas.Bulan, strings.Join(names, ", "))
	}
	for _, p := range h.Produk {
		if p.MaksTenor > 0 && tenor > p.MaksTenor {
			warn("Tenor %d bulan melebihi maksimum tenor produk %s (%d bulan).", tenor, p.Produk, p.MaksTenor)
		}
	}
	if lim := num(bank["limit_bank"]); lim > 0 && plafon > lim {
		warn("Plafon %s melebihi limit bank (%s).", rp(plafon), rp(lim))
	}
	// Produk yang dipakai untuk rate dan asuransi: produk pertama yang cocok dengan usia.
	// Bila tidak ada yang cocok, dipakai produk pertama bank dan diberi peringatan.
	if len(produkBank) == 0 {
		return h, InputError("Bank ini belum punya produk, rate dan asuransi tidak bisa dihitung.")
	}
	dipakai := produkBank[0]
	if len(h.Produk) > 0 {
		dipakai = h.Produk[0]
	} else {
		warn("Rate dan asuransi dihitung memakai produk %s.", dipakai.Produk)
	}
	h.ProdukDipakai = dipakai

	// Maks plafon: pakai maks plafon produk bila diisi, bila tidak maks plafon bank.
	mp := num(bank["maks_plafon"])
	sumber := "bank"
	if dipakai.MaksPlafon > 0 {
		mp = float64(dipakai.MaksPlafon)
		sumber = "produk " + dipakai.Produk
	}
	if mp > 0 && plafon > mp {
		warn("Plafon %s melebihi maksimum plafon %s (%s).", rp(plafon), sumber, rp(mp))
	}
	// Total BOP = BOP bank − deviasi + (Extra BOP ÷ plafon × 100%), maksimal 7%.
	h.BOPBank, h.Deviasi, h.ExtraBOP = num(bank["bop"]), deviasi, extraBOP
	if extraBOP > plafon*2/100 {
		return h, InputError("Extra BOP tidak boleh lebih dari 2% plafon.")
	}
	h.ExtraBOPPersen = bulat4(extraBOP / plafon * 100)
	h.TotalBOP = bulat4(h.BOPBank - deviasi + extraBOP/plafon*100)
	if h.TotalBOP < 0 {
		return h, InputError(fmt.Sprintf("Deviasi %s lebih besar dari BOP bank %s + Extra BOP %s.", pct(deviasi), pct(h.BOPBank), pct(h.ExtraBOPPersen)))
	}
	if h.TotalBOP > master.MaksTotalBOP {
		return h, InputError(fmt.Sprintf("Total BOP %s (BOP bank %s − deviasi %s + Extra BOP %s) tidak boleh lebih dari %s.",
			pct(h.TotalBOP), pct(h.BOPBank), pct(deviasi), pct(h.ExtraBOPPersen), pct(master.MaksTotalBOP)))
	}

	// Angsuran dan sisa gaji.
	h.SukuBunga = dipakai.RateCBD
	h.RateBank = dipakai.RateBank
	h.Angsuran = Angsuran(plafon, tenor, dipakai.RateCBD)
	h.GajiBersih = gaji
	h.SisaGaji = gaji - h.Angsuran

	if gaji > 0 && h.SisaGaji < 0 {
		warn("Angsuran %s lebih besar dari gaji bersih %s.", rp(h.Angsuran), rp(gaji))
	}

	// Rincian biaya potongan: persentase × plafon dan biaya nominal bank.
	addPct := func(nama, key string) {
		if p := num(bank[key]); p > 0 {
			h.Potongan = append(h.Potongan, Potongan{nama, pct(p) + " × plafon", math.Round(plafon * p / 100)})
		}
	}
	addRp := func(nama string, v float64, dasar string) {
		if v > 0 {
			h.Potongan = append(h.Potongan, Potongan{nama, dasar, v})
		}
	}
	addPct("Administrasi", "admin")
	addPct("Provisi", "provisi")
	if in.KelompokPensiun == "Asabri" {
		addPct("Provisi ASABRI", "provisi_asabri")
	}
	// Asuransi (satu baris) = asuransi produk + jenis pensiun + usia lunas (persen × plafon)
	// + tatalaksana + flagging + admin flagging + mutasi (status mutasi) + Total BOP (nominal)
	// + fee pencairan (persen × plafon) + fee korwil + fee (persen × plafon) + display.
	h.AsuransiPersen = dipakai.Asuransi
	rincian := []string{"produk " + dipakai.Produk + " " + pct(dipakai.Asuransi)}
	if in.JenisPensiunan != "Sendiri" {
		h.AsuransiPersen += AsuransiBukanSendiri
		rincian = append(rincian, in.JenisPensiunan+" "+pct(AsuransiBukanSendiri))
	}
	if lunas > BatasUsiaLanjut*12 {
		h.AsuransiPersen += AsuransiUsiaLanjut
		rincian = append(rincian, fmt.Sprintf("usia lunas > %d th %s", BatasUsiaLanjut, pct(AsuransiUsiaLanjut)))
	}
	h.AsuransiPersen = bulat4(h.AsuransiPersen)
	mutasi := 0.0
	if strings.Contains(in.StatusPembiayaan, "Mutasi") {
		mutasi = num(bank["mutasi"])
	}
	bopNominal := math.Round(plafon*(h.BOPBank-deviasi)/100) + extraBOP
	asuransi := math.Round(plafon*h.AsuransiPersen/100) +
		bopNominal +
		num(bank["tatalaksana"]) + num(bank["flagging"]) + num(bank["admin_flagging"]) + mutasi +
		num(bank["fee_korwil"]) + num(bank["display"]) +
		math.Round(plafon*num(bank["fee_pencairan"])/100) +
		math.Round(plafon*num(bank["fee"])/100)
	if asuransi > 0 {
		h.Potongan = append(h.Potongan, Potongan{"Asuransi",
			fmt.Sprintf("%s (%s) × plafon, + BOP, tatalaksana, flagging, admin flagging, mutasi, fee, display",
				pct(h.AsuransiPersen), strings.Join(rincian, " + ")),
			asuransi})
	}
	addRp("Kop + Tab", num(bank["keanggotaan_koperasi"])+num(bank["pembukaan_rekening"]), "keanggotaan + pembukaan rekening")
	if h.Potongan == nil {
		h.Potongan = []Potongan{}
	}
	for _, p := range h.Potongan {
		h.TotalPotongan += p.Jumlah
	}
	h.AngsuranDimuka = float64(pd) * h.Angsuran

	// Angsuran (net) = total angsuran − simpanan koperasi bank.
	// Angsuran eff = PMT(rate bank produk; tenor; plafon). BAA = angsuran net − angsuran eff.
	// Hanya tampilan; tidak memengaruhi terima bersih.
	h.Simpanan = num(bank["simpanan_koperasi"])
	h.AngsuranNet = h.Angsuran - h.Simpanan
	h.AngsuranEff = Angsuran(plafon, tenor, dipakai.RateBank)
	h.BAA = h.AngsuranNet - h.AngsuranEff
	h.Pelunasan = pelunasan
	// Extra BOP sudah masuk baris Asuransi, jadi tidak dikurangi lagi di sini.
	h.TerimaBersih = plafon - h.TotalPotongan - h.AngsuranDimuka - h.Pelunasan
	h.Tahap1 = math.Round(h.TerimaBersih * 0.7)
	h.Tahap2 = h.TerimaBersih - h.Tahap1
	for _, p := range produkBank {
		if t := TenorRekomendasi(lahir, tglInput, p); t > 0 {
			h.Rekomendasi = append(h.Rekomendasi, Rekomendasi{Produk: p.Produk, Tenor: t})
		}
	}
	if h.TerimaBersih < 0 {
		warn("Potongan, angsuran di muka, dan pelunasan lebih besar dari plafon.")
	}
	return h, nil
}
