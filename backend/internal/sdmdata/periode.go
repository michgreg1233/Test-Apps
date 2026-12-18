package sdmdata

import "math"

// Aturan potongan absensi (sama dengan Slip Gaji): lebih dari 3 kali terlambat dalam sebulan,
// setiap keterlambatan di atas 3 kali dipotong 1 hari uang makan = 8% gaji pokok ÷ 21 hari kerja, dibulatkan.
const (
	batasTerlambat   = 3
	hariKerjaSebulan = 21
	persenUangMakan  = 0.08
)

// PotonganTerlambat: potongan absensi untuk jumlah keterlambatan dalam satu periode.
// Akumulatif: setiap keterlambatan di atas 3 kali dipotong 1 hari uang makan (5 kali = 2 hari).
func PotonganTerlambat(gajiPokok int64, jumlah int) int64 {
	if jumlah <= batasTerlambat {
		return 0
	}
	hari := float64(jumlah - batasTerlambat)
	return int64(math.Round(float64(gajiPokok) * persenUangMakan * hari / hariKerjaSebulan))
}

// Tambahan adalah tunjangan, bonus, lembur, dan potongan satu karyawan pada satu periode gaji (YYYY-MM).
// Semua nilai rupiah tanpa minus; potongan dicatat sebagai angka positif lalu dikurangkan.
type Tambahan struct {
	Karyawan            string `json:"karyawan"`
	TunjKomunikasi      int64  `json:"tunj_komunikasi"`
	Bonus               int64  `json:"bonus"`
	Lembur              int64  `json:"lembur"`
	Potongan            int64  `json:"potongan"`
	BPJSKesehatan       int64  `json:"bpjs_kesehatan"`
	BPJSKetenagakerjaan int64  `json:"bpjs_ketenagakerjaan"`
	PPh                 int64  `json:"pph"`
	Iuran               int64  `json:"iuran"`
	PotonganPinjaman    int64  `json:"potongan_pinjaman"`
}

// ValidasiTambahan: tunjangan dan potongan baru tidak boleh negatif.
func ValidasiTambahan(t Tambahan) error {
	for _, v := range []int64{t.TunjKomunikasi, t.BPJSKesehatan, t.BPJSKetenagakerjaan, t.PPh, t.Iuran, t.PotonganPinjaman} {
		if v < 0 {
			return InputError("Tunjangan dan potongan tidak boleh negatif")
		}
	}
	return nil
}

// GajiBersih: gaji pokok + tunjangan + tunjangan komunikasi + bonus + lembur
// − potongan (absensi dan manual) − BPJS Kesehatan − BPJS Ketenagakerjaan − PPh − iuran − potongan pinjaman.
func GajiBersih(g Gaji, t Tambahan) int64 {
	return g.GajiPokok + g.Tunjangan + t.TunjKomunikasi + t.Bonus + t.Lembur -
		t.Potongan - t.BPJSKesehatan - t.BPJSKetenagakerjaan - t.PPh - t.Iuran - t.PotonganPinjaman
}

// BagianGaji: pembagian total gaji. Pokok 65%, tunjangan jabatan 20%, tunjangan makan 8%,
// tunjangan transport 7%. Transport = sisa total, supaya jumlah bagian selalu sama dengan total.
type BagianGaji struct {
	GajiPokok     int64
	TunjJabatan   int64
	TunjMakan     int64
	TunjTransport int64
}

func BagikanTotal(total int64) BagianGaji {
	pokok := int64(math.Round(float64(total) * 0.65))
	jabatan := int64(math.Round(float64(total) * 0.20))
	makan := int64(math.Round(float64(total) * 0.08))
	return BagianGaji{GajiPokok: pokok, TunjJabatan: jabatan, TunjMakan: makan, TunjTransport: total - pokok - jabatan - makan}
}
