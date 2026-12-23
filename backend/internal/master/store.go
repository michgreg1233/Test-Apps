package master

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
)

// field menjelaskan satu isian yang boleh dikirim saat menambah data.
type field struct {
	key      string
	label    string
	required bool
	ref      string   // entity yang dirujuk (nilai harus berupa kode yang sudah ada)
	options  []string // pilihan yang diizinkan
	date     bool     // format YYYY-MM-DD
	def      string   // nilai bawaan bila kosong
	kind     string   // "" teks, "int" bilangan bulat, "pct" persentase, "rupiah" nominal
	opsional bool     // boleh dikosongkan walaupun ada pilihan
}

// Produk bank dan batas usia bawaannya (usia masuk minimal, usia lunas maksimal).
// Batas ini hanya nilai awal di form: admin mengatur batas usia tiap produk per bank.
var produkUsia = map[string][2]int{
	"Reguler":  {40, 75},
	"Platinum": {70, 85},
	"Plus":     {80, 85},
	"Yatim":    {10, 17},
}

var produkList = []string{"Reguler", "Platinum", "Plus", "Yatim"}

// KantorBayarList: pilihan kantor bayar (bank bisa memilih lebih dari satu).
var KantorBayarList = []string{"POS", "MANTAP", "BTN", "BRI"}

// Pilihan Form Pengajuan Pinjaman (dropdown).
var JenisAkadList = []string{"Konven", "Syariah"}
var JenisMarginList = []string{"Anuitas", "Flat"}
var JenisKelaminList = []string{"Laki-laki", "Perempuan"}
var StatusPerkawinanList = []string{"Belum Kawin", "Kawin", "Janda", "Duda", "Cerai Mati"}
var PendidikanList = []string{"SD", "SMP", "SMA/SMK", "D1/D2/D3", "D4/S1", "S2", "S3"}
var AgamaList = []string{"Islam", "Kristen Protestan", "Katolik", "Hindu", "Buddha", "Konghucu"}
var ProvinsiList = []string{"Aceh", "Sumatera Utara", "Sumatera Barat", "Riau", "Jambi", "Sumatera Selatan", "Bengkulu", "Lampung", "Kepulauan Bangka Belitung", "Kepulauan Riau", "DKI Jakarta", "Jawa Barat", "Jawa Tengah", "DI Yogyakarta", "Jawa Timur", "Banten", "Bali", "Nusa Tenggara Barat", "Nusa Tenggara Timur", "Kalimantan Barat", "Kalimantan Tengah", "Kalimantan Selatan", "Kalimantan Timur", "Kalimantan Utara", "Sulawesi Utara", "Sulawesi Tengah", "Sulawesi Selatan", "Sulawesi Tenggara", "Gorontalo", "Sulawesi Barat", "Maluku", "Maluku Utara", "Papua", "Papua Barat", "Papua Selatan", "Papua Tengah", "Papua Pegunungan", "Papua Barat Daya"}

// MaksTotalBOP: batas BOP bank dan Total BOP simulasi
// (BOP bank − deviasi + Extra BOP ÷ plafon) tidak boleh lebih dari 7%.
const MaksTotalBOP = 7.0

// Penempatan karyawan. Hanya karyawan Pusat yang boleh punya akun login dan absen;
// karyawan Cabang hanya tercatat untuk pengajuan ke kantor pusat (Mich, 2026-12-15).
const (
	PenempatanPusat  = "Pusat"
	PenempatanCabang = "Cabang"
)

var PenempatanList = []string{PenempatanPusat, PenempatanCabang}

// Status area pelayanan.
const (
	AreaActive   = "ACTIVE"
	AreaInactive = "INACTIVE"
)

var AreaStatusList = []string{AreaActive, AreaInactive}

// areaImpor: daftar area pelayanan (satu-satunya data area; tidak ada data contoh area). Ditambahkan sekali saat aplikasi pertama kali
// dijalankan dengan versi ini (urutan sama dengan daftar dari Mich, 2026-12-16).
var areaImpor = []string{
	"BANDUNG RAYA", "JATENG 1", "JATENG 2", "NTB", "PRIANGAN TIMUR", "SEMARANG RAYA",
	"SULAWESI", "SUMBANGSEL", "NTT", "DKI", "BALI", "MALUKU UTARA", "AREA PUSAT",
	"LAMPUNG", "SULAWESI TENGGARA", "SULAWESI SELATAN", "PAPUA", "BALI NTB", "SORONG",
	"JAWA TIMUR", "JAWA BARAT", "KALIMANTAN",
}

// unitContohLama: unit contoh versi awal. Saat impor, unit ini dihapus lebih dulu;
// kalau masih dipakai AO atau karyawan, impor berhenti dan dicatat di log.
var unitContohLama = []string{"UP-0101", "UP-0102", "UP-0103", "UP-0201", "UP-0202", "UP-0301", "UP-0302", "UP-0401"}

// kunciImportUnit: penanda di database supaya impor unit tidak dijalankan dua kali.
const kunciImportUnit = "unit-pelayanan-2026-12-16"

// ImportUnitSekali menghapus unit contoh lama lalu menambahkan daftar unit dari Mich.
func ImportUnitSekali(r Repo) error {
	if p, ok := r.(Penanda); ok {
		sudah, err := p.SudahImpor(kunciImportUnit)
		if err != nil || sudah {
			return err
		}
	}
	for _, kode := range unitContohLama {
		err := r.Delete("unit-pelayanan", kode)
		if errors.Is(err, ErrNotFound) {
			continue
		}
		if err != nil {
			return fmt.Errorf("unit contoh %s belum bisa dihapus (masih dipakai AO atau karyawan), impor unit dibatalkan: %w", kode, err)
		}
	}
	// Area di daftar cabang berupa nama (mis. NTT); kolom area menyimpan kodenya (mis. AR-03).
	areas, err := r.List("area-pelayanan")
	if err != nil {
		return err
	}
	kodeArea := map[string]string{}
	for _, a := range areas {
		kodeArea[fmt.Sprint(a["nama"])] = fmt.Sprint(a["kode"])
	}
	for _, c := range cabangImpor {
		area := ""
		if c.Area != "" {
			kode, ok := kodeArea[c.Area]
			if !ok {
				return fmt.Errorf("area %q untuk cabang %s tidak ada di daftar area", c.Area, c.Nama)
			}
			area = kode
		}
		if _, err := r.Create("unit-pelayanan", map[string]string{"nama": c.Nama, "area": area, "status": c.Status}); err != nil {
			return err
		}
	}
	if p, ok := r.(Penanda); ok {
		return p.TandaiImpor(kunciImportUnit)
	}
	return nil
}

// kunciImportArea: penanda di database supaya daftar di atas tidak ditambahkan dua kali
// (data yang sudah dihapus tidak akan muncul lagi).
const kunciImportArea = "area-pelayanan-2026-12-16"

// Penanda: penyimpanan yang bisa mencatat import yang sudah dijalankan (PostgreSQL).
type Penanda interface {
	SudahImpor(kunci string) (bool, error)
	TandaiImpor(kunci string) error
}

// ImportAreaSekali menambahkan daftar area dari Mich. Penyimpanan memori tidak mencatat,
// jadi daftar selalu ditambahkan saat server dimulai.
func ImportAreaSekali(r Repo) error {
	if p, ok := r.(Penanda); ok {
		sudah, err := p.SudahImpor(kunciImportArea)
		if err != nil || sudah {
			return err
		}
	}
	for _, nama := range areaImpor {
		if _, err := r.Create("area-pelayanan", map[string]string{"nama": nama, "status": AreaActive}); err != nil {
			return err
		}
	}
	if p, ok := r.(Penanda); ok {
		return p.TandaiImpor(kunciImportArea)
	}
	return nil
}

// Status kerja karyawan: PKWT (kontrak) atau Tetap. Untuk sementara hanya dua pilihan ini.
const (
	StatusKerjaPKWT  = "PKWT"
	StatusKerjaTetap = "Tetap"
)

var StatusKerjaList = []string{StatusKerjaPKWT, StatusKerjaTetap}

// DivisiList: pilihan divisi karyawan (boleh dikosongkan).
var DivisiList = []string{"Bisnis", "Collection & Banpot", "Jaringan Pemasaran Area Bandung", "Kepatuhan & Kelembagaan", "Keuangan", "Operasional", "SDM", "ASDIR"}

// updatable: entity yang boleh diubah lewat aplikasi.
var updatable = map[string]bool{"bank": true, "karyawan": true, "area-pelayanan": true, "unit-pelayanan": true, "pengajuan": true, "account-officer": true}

var statusOpts = []string{"Aktif", "Nonaktif"}

// codes: awalan dan jumlah digit kode otomatis tiap entity (mis. KOP-005).
var codes = map[string]struct {
	prefix string
	digits int
}{
	"bank":            {"BNK", 3},
	"area-pelayanan":  {"AR", 2},
	"unit-pelayanan":  {"UP", 4},
	"mitra":           {"MT", 3},
	"account-officer": {"AO", 3},
	"karyawan":        {"KRY", 3},
	"pengajuan":       {"PGJ", 4},
}

// editable: entity yang bisa ditambah/dihapus lewat aplikasi beserta isiannya.
// Kode tidak diisi pengguna: dibuat otomatis (auto increment) saat data ditambah.
var editable = map[string][]field{
	"bank": {
		{key: "nama_bank", label: "Nama bank", required: true},
		{key: "produk", label: "Produk", required: true, kind: "produk"},
		{key: "usia_lunas_bank", label: "Usia lunas bank", kind: "int"},
		{key: "maks_plafon", label: "Maksimum plafon", kind: "rupiah"},
		{key: "simpanan_koperasi", label: "Simpanan koperasi", kind: "rupiah"},
		{key: "admin", label: "Admin", kind: "pct"},
		{key: "provisi", label: "Provisi", kind: "pct"},
		{key: "provisi_asabri", label: "Provisi ASABRI", kind: "pct"},
		{key: "keanggotaan_koperasi", label: "Keanggotaan koperasi", kind: "rupiah"},
		{key: "pembukaan_rekening", label: "Pembukaan rekening", kind: "rupiah"},
		{key: "tatalaksana", label: "Tatalaksana", kind: "rupiah"},
		{key: "flagging", label: "Flagging", kind: "rupiah"},
		{key: "admin_flagging", label: "Admin flagging", kind: "rupiah"},
		{key: "mutasi", label: "Mutasi", kind: "rupiah"},
		{key: "bop", label: "BOP", kind: "pct"},
		{key: "fee_pencairan", label: "Fee pencairan", kind: "pct"},
		{key: "fee_korwil", label: "Fee korwil", kind: "rupiah"},
		{key: "fee", label: "Fee", kind: "pct"},
		{key: "display", label: "Display", kind: "rupiah"},
		{key: "kantor_bayar", label: "Kantor bayar", kind: "multi", options: KantorBayarList},
		{key: "limit_bank", label: "Limit", kind: "rupiah"},
		{key: "pemasaran", label: "Pemasaran"},
	},
	"area-pelayanan": {
		{key: "nama", label: "Nama area", required: true},
		{key: "provinsi", label: "Provinsi"},
		{key: "status", label: "Status", options: AreaStatusList, def: AreaActive},
	},
	"unit-pelayanan": {
		{key: "nama", label: "Nama cabang", required: true},
		{key: "area", label: "Area", ref: "area-pelayanan"},
		{key: "status", label: "Status", options: AreaStatusList, def: AreaActive},
	},
	"mitra": {
		{key: "nama", label: "Nama mitra", required: true},
		{key: "jenis", label: "Jenis"},
		{key: "kontak", label: "Kontak"},
		{key: "telepon", label: "Telepon"},
		{key: "status", label: "Status", options: statusOpts, def: "Aktif"},
	},
	"account-officer": {
		{key: "nama", label: "Nama", required: true},
		{key: "cabang", label: "Cabang", kind: "refmulti", ref: "unit-pelayanan"},
		{key: "telepon", label: "Telepon"},
		{key: "status", label: "Status", options: []string{"Aktif", "Nonaktif", "Cuti"}, def: "Aktif"},
	},
	"pengajuan": {
		{key: "nopen", label: "Nopen", required: true},
		{key: "nama_pensiunan", label: "Nama pensiunan", required: true},
		{key: "tanggal_input", label: "Tanggal input", date: true},
		{key: "tanggal_akad", label: "Tanggal akad", date: true},
		{key: "tujuan_penggunaan", label: "Tujuan penggunaan"},
		{key: "tanggal_lahir", label: "Tanggal lahir", date: true},
		{key: "jenis_pinjaman", label: "Jenis pinjaman"},
		{key: "jenis_pensiunan", label: "Jenis pensiunan"},
		{key: "kelompok_pensiun", label: "Kelompok pensiun"},
		{key: "status_pembiayaan", label: "Status pembiayaan"},
		{key: "bank", label: "Bank"},
		{key: "produk_dipakai", label: "Produk"},
		{key: "tenor", label: "Tenor", kind: "int"},
		{key: "plafon", label: "Plafon", kind: "rupiah"},
		{key: "angsuran", label: "Angsuran", kind: "rupiah"},
		{key: "total_potongan", label: "Total biaya", kind: "rupiah"},
		{key: "terima_bersih", label: "Total pencairan", kind: "rupiah"},
		{key: "dibuat_oleh", label: "Dibuat oleh"},
		{key: "status", label: "Status", def: "Diajukan"},
		{key: "juru_bayar_awal", label: "Juru bayar awal"},
		{key: "juru_bayar_tujuan", label: "Juru bayar tujuan"},
		{key: "nomor_rekening_juru_bayar_tujuan", label: "Nomor rekening juru bayar tujuan"},
		{key: "pembiayaan_sebelumnya", label: "Pembiayaan sebelumnya"},
		{key: "nik_ktp", label: "NIK KTP"},
		{key: "nama_ktp", label: "Nama sesuai KTP"},
		{key: "tempat_lahir_ktp", label: "Tempat lahir KTP"},
		{key: "masa_berlaku_ktp", label: "Masa berlaku KTP"},
		{key: "no_tlp", label: "No. TLP"},
		{key: "npwp", label: "NPWP"},
		{key: "alamat_ktp", label: "Alamat KTP"},
		{key: "rt_ktp", label: "RT KTP"},
		{key: "rw_ktp", label: "RW KTP"},
		{key: "kelurahan_ktp", label: "Kelurahan KTP"},
		{key: "kecamatan_ktp", label: "Kecamatan KTP"},
		{key: "kabupaten_kota_ktp", label: "Kabupaten/Kota KTP"},
		{key: "kode_pos_ktp", label: "Kode pos KTP"},
		{key: "latitude", label: "Latitude"},
		{key: "longitude", label: "Longitude"},
		{key: "nama_ibu_kandung", label: "Nama ibu kandung"},
		{key: "nik_pasangan", label: "NIK KTP pasangan"},
		{key: "nama_pasangan", label: "Nama pasangan"},
		{key: "tempat_lahir_pasangan", label: "Tempat lahir pasangan"},
		{key: "hubungan_keluarga", label: "Hubungan"},
		{key: "nama_keluarga_tidak_serumah", label: "Nama keluarga tidak serumah"},
		{key: "no_tlp_keluarga", label: "No. TLP keluarga"},
		{key: "alamat_keluarga", label: "Alamat keluarga"},
		{key: "kode_jiwa", label: "Kode jiwa"},
		{key: "nama_sesuai_skep", label: "Nama sesuai SKEP"},
		{key: "nomor_skep", label: "Nomor SKEP"},
		{key: "penerbit_skep", label: "Penerbit SKEP"},
		{key: "pangkat_golongan", label: "Pangkat / golongan"},
		{key: "tanggal_pelunasan", label: "Tanggal pelunasan", date: true},
		{key: "tanggal_lahir_ktp", label: "Tanggal lahir KTP", date: true},
		{key: "tanggal_lahir_pasangan", label: "Tanggal lahir pasangan", date: true},
		{key: "tanggal_skep", label: "Tanggal SKEP", date: true},
		{key: "tmt_pensiun", label: "TMT pensiun", date: true},
		{key: "jenis_akad", label: "Jenis akad", options: JenisAkadList},
		{key: "jenis_margin", label: "Jenis margin", options: JenisMarginList},
		{key: "kantor_bayar", label: "Kantor bayar", options: KantorBayarList},
		{key: "jenis_kelamin", label: "Jenis kelamin", options: JenisKelaminList},
		{key: "pendidikan", label: "Pendidikan", options: PendidikanList},
		{key: "agama", label: "Agama", options: AgamaList},
		{key: "provinsi_ktp", label: "Provinsi KTP", options: ProvinsiList},
		{key: "status_perkawinan", label: "Status perkawinan", options: StatusPerkawinanList},
		{key: "area", label: "Area", ref: "area-pelayanan"},
		{key: "unit_pelayanan", label: "Cabang", ref: "unit-pelayanan"},
		{key: "ao", label: "Nama AO", ref: "account-officer"},
	},
	"karyawan": {
		{key: "nama", label: "Nama", required: true},
		{key: "nip", label: "NIP"},
		{key: "jabatan", label: "Jabatan"},
		{key: "divisi", label: "Divisi", options: DivisiList, opsional: true},
		{key: "penempatan", label: "Penempatan", options: PenempatanList, def: PenempatanPusat},
		{key: "status_kerja", label: "Status kerja", options: StatusKerjaList, def: StatusKerjaPKWT},
		{key: "unit", label: "Cabang", ref: "unit-pelayanan"},
		{key: "tanggal_masuk", label: "Tanggal masuk", date: true},
		{key: "telepon", label: "Telepon"},
		{key: "no_rekening", label: "No. Rekening"},
		{key: "status", label: "Status", options: []string{"Aktif", "Nonaktif", "Cuti"}, def: "Aktif"},
	},
}

// refs: kolom mana di entity mana yang merujuk entity lain. Dipakai untuk
// menolak penghapusan data yang masih dipakai.
var refs = map[string]map[string]string{
	// Kolom bank di area tidak ditampilkan lagi, tetapi masih ada di database: tetap dicek.
	"area-pelayanan":  {"bank": "bank"},
	"account-officer": {"unit": "unit-pelayanan"},
	"karyawan":        {"unit": "unit-pelayanan"},
	"pengajuan":       {"unit_pelayanan": "unit-pelayanan", "ao": "account-officer"},
}

var labels = map[string]string{
	"bank":            "bank",
	"area-pelayanan":  "area pelayanan",
	"unit-pelayanan":  "cabang",
	"mitra":           "mitra",
	"account-officer": "account officer",
	"karyawan":        "karyawan",
	"pengajuan":       "pengajuan",
}

// InputError: kesalahan isian (HTTP 400). ErrConflict: bentrok data (HTTP 409).
type InputError string

func (e InputError) Error() string { return string(e) }

var ErrNotFound = errors.New("Data tidak ditemukan")

type ConflictError string

func (e ConflictError) Error() string { return string(e) }

// Repo adalah penyimpanan data master. Ada dua implementasi:
//   - Store (memori, hilang saat server dimulai ulang), dipakai bila DATABASE_URL kosong
//   - PGStore (PostgreSQL), dipakai bila DATABASE_URL diisi
type Repo interface {
	List(entity string) ([]Row, error)
	Create(entity string, in map[string]string) (Row, error)
	Update(entity, kode string, in map[string]string) (Row, error)
	Delete(entity, kode string) error
	SimpanSlik(kode string, ubahan PerubahanSlik, riwayat []RiwayatTask) error
	RiwayatTaskSemua() (map[string][]RiwayatTask, error)
	Akun
}

// Store menyimpan data master di memori (hilang saat server dimulai ulang).
type Store struct {
	mu   sync.RWMutex
	data map[string][]Row
	seq  map[string]int // nomor urut terakhir per entity (tidak dipakai ulang)
	// riwayat tahap per kode pengajuan (Mich, 2026-12-21); di memori saja, sama seperti data lain
	riwayat map[string][]Row
}

func NewStore() *Store {
	s := &Store{data: map[string][]Row{}, seq: map[string]int{}}
	for k, v := range map[string][]Row{
		"bank": bank, "unit-pelayanan": unit,
		"mitra": mitra,
	} {
		s.data[k] = cloneRows(v)
		// Lanjutkan nomor urut dari kode terbesar yang sudah ada.
		for _, r := range v {
			kode := fmt.Sprint(r["kode"])
			if n, err := strconv.Atoi(kode[strings.LastIndex(kode, "-")+1:]); err == nil && n > s.seq[k] {
				s.seq[k] = n
			}
		}
	}
	return s
}

// nextKode harus dipanggil saat s.mu terkunci.
func (s *Store) nextKode(entity string) string {
	c := codes[entity]
	for {
		s.seq[entity]++
		kode := fmt.Sprintf("%s-%0*d", c.prefix, c.digits, s.seq[entity])
		if s.find(entity, kode) < 0 {
			return kode
		}
	}
}

func cloneRows(rows []Row) []Row {
	out := make([]Row, len(rows))
	for i, r := range rows {
		c := make(Row, len(r))
		for k, v := range r {
			if list, ok := v.([]Produk); ok {
				v = append([]Produk(nil), list...)
			}
			if list, ok := v.([]string); ok {
				v = append([]string(nil), list...)
			}
			c[k] = v
		}
		out[i] = c
	}
	return out
}

func (s *Store) Has(entity string) bool {
	_, ok := labels[entity]
	return ok
}

func Editable(entity string) bool {
	_, ok := editable[entity]
	return ok
}

// List mengembalikan salinan data. Untuk area, jumlah_unit dihitung dari unit.
func (s *Store) List(entity string) ([]Row, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rows := cloneRows(s.data[entity])
	if entity == "area-pelayanan" {
		count := map[string]int{}
		for _, u := range s.data["unit-pelayanan"] {
			count[fmt.Sprint(u["area"])]++ // kolom area lama; unit baru tidak lagi terhubung ke area
		}
		for _, r := range rows {
			r["jumlah_unit"] = count[fmt.Sprint(r["kode"])]
		}
	}
	return rows, nil
}

func (s *Store) find(entity, kode string) int {
	for i, r := range s.data[entity] {
		if strings.EqualFold(fmt.Sprint(r["kode"]), kode) {
			return i
		}
	}
	return -1
}

// validate memeriksa isian dan menghasilkan baris tanpa kode (kode dibuat saat disimpan).
func validate(entity string, in map[string]string) (Row, []field, error) {
	fields, ok := editable[entity]
	if !ok {
		return nil, nil, InputError("Data ini tidak bisa ditambah lewat aplikasi")
	}
	row := Row{}
	for _, f := range fields {
		v := strings.TrimSpace(in[f.key])
		if f.ref != "" {
			v = strings.ToUpper(v)
		}
		if v == "" {
			v = f.def
		}
		if v == "" {
			if f.required {
				return nil, nil, InputError(f.label + " wajib diisi")
			}
			continue
		}
		batas := 200
		if f.kind == "produk" {
			batas = 2000 // daftar produk berisi beberapa produk dengan rate dan asuransi
		}
		if f.kind == "panjang" {
			batas = 4000 // hasil simulasi berbentuk daftar JSON (potongan, rekomendasi, peringatan)
		}
		if len(v) > batas {
			return nil, nil, InputError(fmt.Sprintf("%s maksimal %d karakter", f.label, batas))
		}
		if f.date {
			if _, err := time.Parse("2006-01-02", v); err != nil {
				return nil, nil, InputError(f.label + " harus berformat tanggal (YYYY-MM-DD)")
			}
		}
		if f.kind == "refmulti" {
			list := parseRefMulti(v)
			if len(list) == 0 {
				// Boleh kosong di sini: AO yang hanya punya cabang nonaktif tetap sah. Minimal satu dicek di cabangAOFinal.
				list = []string{}
			}
			row[f.key] = list
			continue
		}
		if f.kind == "multi" {
			list, err := parseMulti(f, v)
			if err != nil {
				return nil, nil, err
			}
			if len(list) > 0 {
				row[f.key] = list
			}
			continue
		}
		if f.options != nil && !(f.opsional && v == "") && !contains(f.options, v) {
			return nil, nil, InputError(f.label + " harus salah satu dari: " + strings.Join(f.options, ", "))
		}
		if f.kind == "produk" {
			list, err := parseProduk(v)
			if err != nil {
				return nil, nil, err
			}
			row[f.key] = list
			continue
		}
		if f.kind != "" && f.kind != "panjang" { // "panjang" = teks panjang (mis. JSON hasil simulasi)
			n, err := parseNumber(f, v)
			if err != nil {
				return nil, nil, err
			}
			row[f.key] = n
			continue
		}
		row[f.key] = v
	}
	if entity == "bank" {
		if err := checkBank(row); err != nil {
			return nil, nil, err
		}
	}
	if entity == "pengajuan" {
		if err := checkKoordinat(row); err != nil {
			return nil, nil, err
		}
	}
	if entity == "account-officer" {
		// Kolom unit (wajib, rujukan ke unit) diisi cabang pertama; daftar lengkapnya di cabang.
		if list, ok := row["cabang"].([]string); ok && len(list) > 0 {
			row["unit"] = list[0]
		}
	}
	if entity == "unit-pelayanan" {
		if err := checkUnit(row); err != nil {
			return nil, nil, err
		}
	}
	if entity == "karyawan" {
		if err := checkKaryawan(row); err != nil {
			return nil, nil, err
		}
	}
	return row, fields, nil
}

// cabangAOFinal menentukan daftar cabang yang disimpan untuk AO.
//   - form: cabang yang dipilih di form. Cabang baru harus ACTIVE; cabang nonaktif hanya boleh bila sudah terhubung ke AO ini.
//   - sudah: cabang yang sudah terhubung ke AO ini (kosong untuk AO baru). Cabang yang sudah terhubung dan nonaktif
//     selalu dipertahankan, walau tidak dipilih di form, supaya relasinya tidak hilang.
//   - Cabang aktif yang sudah terhubung tetapi tidak dipilih lagi di form dilepas.
//   - Minimal satu cabang: form ditambah cabang nonaktif yang sudah terhubung. Bila kosong, ditolak.
//
// statusDari mengembalikan status cabang menurut kodenya; ok=false bila cabang tidak ada.
func cabangAOFinal(form, sudah []string, statusDari func(kode string) (string, bool, error)) ([]string, error) {
	terhubung := map[string]bool{}
	for _, k := range sudah {
		terhubung[k] = true
	}
	var out []string
	masuk := map[string]bool{}
	for _, k := range form {
		st, ok, err := statusDari(k)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, InputError(fmt.Sprintf("Cabang %s tidak ditemukan", k))
		}
		if st != "ACTIVE" && !terhubung[k] {
			return nil, InputError(fmt.Sprintf("Cabang %s tidak aktif, tidak bisa dipilih", k))
		}
		if !masuk[k] {
			masuk[k] = true
			out = append(out, k)
		}
	}
	for _, k := range sudah {
		if masuk[k] {
			continue
		}
		st, ok, err := statusDari(k)
		if err != nil {
			return nil, err
		}
		if ok && st != "ACTIVE" { // nonaktif yang sudah terhubung tetap dipertahankan
			masuk[k] = true
			out = append(out, k)
		}
	}
	if len(out) == 0 {
		return nil, InputError("Cabang wajib diisi")
	}
	return out, nil
}

// statusCabang: status cabang di memori menurut kodenya.
func (s *Store) statusCabang(kode string) (string, bool, error) {
	i := s.find("unit-pelayanan", kode)
	if i < 0 {
		return "", false, nil
	}
	return fmt.Sprint(s.data["unit-pelayanan"][i]["status"]), true, nil
}

// parseRefMulti membaca daftar kode (JSON array atau dipisah koma), mis. cabang AO. Kode dibuat huruf besar,
// tanpa duplikat, dan urutannya tetap.
func parseRefMulti(v string) []string {
	var raw []string
	if err := json.Unmarshal([]byte(v), &raw); err != nil {
		raw = strings.Split(v, ",")
	}
	seen := map[string]bool{}
	var out []string
	for _, x := range raw {
		x = strings.ToUpper(strings.TrimSpace(x))
		if x == "" || seen[x] {
			continue
		}
		seen[x] = true
		out = append(out, x)
	}
	return out
}

// parseMulti membaca pilihan checklist (JSON array), mis. kantor bayar.
func parseMulti(f field, v string) ([]string, error) {
	var raw []string
	if err := json.Unmarshal([]byte(v), &raw); err != nil {
		raw = []string{v} // satu nilai biasa
	}
	set := map[string]bool{}
	for _, x := range raw {
		x = strings.TrimSpace(x)
		if !contains(f.options, x) {
			return nil, InputError(f.label + " harus dari: " + strings.Join(f.options, ", "))
		}
		set[x] = true
	}
	var out []string
	for _, o := range f.options {
		if set[o] {
			out = append(out, o)
		}
	}
	return out, nil
}

// parseNumber menerima angka dengan format Indonesia: "2,5" (persen), "1.500.000" atau "Rp 1.500.000" (rupiah).
func parseNumber(f field, v string) (any, error) {
	switch f.kind {
	case "pct":
		x, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSuffix(v, "%"), ",", "."), 64)
		if err != nil || x < 0 || x > 100 {
			return nil, InputError(f.label + " harus persentase 0–100 (mis. 2,5)")
		}
		return math.Round(x*10000) / 10000, nil
	case "rupiah":
		clean := strings.NewReplacer("Rp", "", "rp", "", " ", "", ".", "").Replace(v)
		x, err := strconv.ParseInt(clean, 10, 64)
		if err != nil || x < 0 {
			return nil, InputError(f.label + " harus nominal rupiah tanpa desimal (mis. 1500000)")
		}
		return x, nil
	default: // int
		x, err := strconv.Atoi(v)
		if err != nil || x < 0 || x > 100000 {
			return nil, InputError(f.label + " harus bilangan bulat")
		}
		return x, nil
	}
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

// Produk adalah satu produk yang tersedia di sebuah bank, dengan batas usia dan tenor sendiri.
type Produk struct {
	Produk     string  `json:"produk"`
	UsiaMasuk  int     `json:"usia_masuk"`            // usia masuk minimal (tahun)
	UsiaLunas  int     `json:"usia_lunas"`            // usia lunas maksimal (tahun)
	MaksTenor  int     `json:"maks_tenor"`            // bulan; 0 = belum diatur
	RateCBD    float64 `json:"rate_cbd"`              // rate CBD per tahun (%), untuk Total Angsuran
	RateBank   float64 `json:"rate_bank"`             // rate bank per tahun (%), untuk Angsuran Eff
	Asuransi   float64 `json:"asuransi"`              // persen asuransi bank untuk produk ini
	MaksPlafon int64   `json:"maks_plafon,omitempty"` // rupiah; 0 = ikut maks plafon bank
}

// rupiahProduk membaca maks plafon produk (rupiah). Kosong atau 0 berarti ikut maks plafon bank.
func rupiahProduk(m map[string]any, k, label string) (int64, error) {
	if f, ok := m[k].(float64); ok {
		if f < 0 {
			return 0, InputError(label + " tidak boleh negatif")
		}
		return int64(f), nil
	}
	if m[k] == nil {
		return 0, nil
	}
	s := strings.TrimSpace(fmt.Sprint(m[k]))
	if s == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(strings.NewReplacer(".", "", ",", "").Replace(s), 10, 64)
	if err != nil || n < 0 {
		return 0, InputError(label + " harus bilangan bulat (rupiah)")
	}
	return n, nil
}

// persen membaca persentase (mis. "21" atau "9,5"). Rate harus > 0 dan ≤ 100; asuransi boleh 0.
func persen(m map[string]any, k, label string, required, bolehNol bool) (float64, error) {
	s := strings.TrimSpace(strings.ReplaceAll(fmt.Sprint(m[k]), ",", "."))
	if m[k] == nil || s == "" || s == "<nil>" {
		if required {
			return 0, InputError(label + " wajib diisi")
		}
		return 0, nil
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || n > 100 || n < 0 || (n == 0 && !bolehNol) {
		return 0, InputError(label + " harus angka persen antara 0 dan 100")
	}
	return math.Round(n*10000) / 10000, nil
}

// parseProduk membaca daftar produk (JSON) yang dicentang di form bank.
func parseProduk(v string) ([]Produk, error) {
	var raw []map[string]any
	if err := json.Unmarshal([]byte(v), &raw); err != nil {
		return nil, InputError("Format produk tidak valid")
	}
	if len(raw) == 0 {
		return nil, InputError("Pilih minimal satu produk")
	}
	num := func(m map[string]any, k, label string, required bool) (int, error) {
		s := strings.TrimSpace(fmt.Sprint(m[k]))
		if m[k] == nil || s == "" {
			if required {
				return 0, InputError(label + " wajib diisi")
			}
			return 0, nil
		}
		n, err := strconv.Atoi(strings.TrimSuffix(s, ".0"))
		if err != nil || n < 0 || n > 1200 {
			return 0, InputError(label + " harus bilangan bulat")
		}
		return n, nil
	}
	seen := map[string]bool{}
	out := make([]Produk, 0, len(raw))
	for _, m := range raw {
		name := strings.TrimSpace(fmt.Sprint(m["produk"]))
		if _, ok := produkUsia[name]; !ok {
			return nil, InputError("Produk harus salah satu dari: " + strings.Join(produkList, ", "))
		}
		if seen[name] {
			return nil, InputError("Produk " + name + " dipilih dua kali")
		}
		seen[name] = true
		p := Produk{Produk: name}
		var err error
		if p.UsiaMasuk, err = num(m, "usia_masuk", "Usia masuk "+name, true); err != nil {
			return nil, err
		}
		if p.UsiaLunas, err = num(m, "usia_lunas", "Usia lunas "+name, true); err != nil {
			return nil, err
		}
		if p.MaksTenor, err = num(m, "maks_tenor", "Maksimum tenor "+name, false); err != nil {
			return nil, err
		}
		if p.MaksPlafon, err = rupiahProduk(m, "maks_plafon", "Maks plafon "+name); err != nil {
			return nil, err
		}
		if p.RateCBD, err = persen(m, "rate_cbd", "Rate CBD "+name, true, false); err != nil {
			return nil, err
		}
		if p.RateBank, err = persen(m, "rate_bank", "Rate bank "+name, true, false); err != nil {
			return nil, err
		}
		if p.Asuransi, err = persen(m, "asuransi", "Asuransi "+name, true, true); err != nil {
			return nil, err
		}
		if p.UsiaMasuk >= p.UsiaLunas || p.UsiaLunas > 120 {
			return nil, InputError(fmt.Sprintf("Produk %s: usia masuk harus lebih kecil dari usia lunas (0–120 tahun)", name))
		}
		out = append(out, p)
	}
	// Urutkan sesuai urutan baku produk.
	sorted := make([]Produk, 0, len(out))
	for _, name := range produkList {
		for _, p := range out {
			if p.Produk == name {
				sorted = append(sorted, p)
			}
		}
	}
	return sorted, nil
}

// CocokProduk mengembalikan produk bank yang batas usianya mencakup usia masuk dan
// usia lunas pengajuan (dipakai nanti saat fitur pengajuan dibuat).
func CocokProduk(list []Produk, usiaMasuk, usiaLunas int) []Produk {
	var out []Produk
	for _, p := range list {
		if usiaMasuk >= p.UsiaMasuk && usiaLunas <= p.UsiaLunas {
			out = append(out, p)
		}
	}
	return out
}

// checkBank: BOP bank tidak boleh lebih dari 7%. Deviasi BOP, Extra BOP, dan
// Total BOP diisi per pengajuan di Simulasi Pinjaman, bukan di data bank.
func checkBank(row Row) error {
	if bop := num(row["bop"]); bop > MaksTotalBOP {
		return InputError(fmt.Sprintf("BOP %s%% tidak boleh lebih dari %v%%", strings.Replace(fmt.Sprint(bop), ".", ",", 1), MaksTotalBOP))
	}
	return nil
}

// checkKaryawan: karyawan Cabang wajib punya unit pelayanan; karyawan Pusat tidak memakai unit.
// checkUnit: cabang aktif wajib punya area; cabang nonaktif boleh tanpa area (area belum dipetakan).
func checkUnit(row Row) error {
	status, _ := row["status"].(string)
	area, _ := row["area"].(string)
	if status == "ACTIVE" && area == "" {
		return InputError("Area wajib diisi untuk cabang aktif")
	}
	return nil
}

func checkKaryawan(row Row) error {
	if row["penempatan"] == PenempatanCabang {
		if v, _ := row["unit"].(string); v == "" {
			return InputError("Cabang wajib diisi untuk karyawan cabang")
		}
	} else {
		delete(row, "unit")
	}
	return nil
}

// errAkunCabang / errAkunHapus: karyawan yang punya akun login harus tetap di Pusat dan
// akunnya dihapus dulu sebelum datanya dihapus (supaya tidak ada akun tanpa pemilik).
var (
	errAkunCabang = InputError("Karyawan ini punya akun login. Hapus akunnya dulu sebelum memindahkan ke cabang.")
	errAkunHapus  = ConflictError("Karyawan ini punya akun login. Hapus akunnya dulu sebelum menghapus data karyawan.")
)

// kolomBankLama: kolom lama di tabel bank yang tidak dipakai lagi (dibiarkan di
// database agar data lama tidak rusak, tetapi tidak ditampilkan).
var kolomBankLama = []string{"deviasi_bop", "extra_bop", "total_bop"}

// Create memvalidasi input lalu menambah baris baru.
func (s *Store) Create(entity string, in map[string]string) (Row, error) {
	row, fields, err := validate(entity, in)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	for _, f := range fields {
		if v, _ := row[f.key].(string); f.ref != "" && v != "" && s.find(f.ref, v) < 0 {
			return nil, InputError(fmt.Sprintf("%s %v tidak ditemukan", f.label, row[f.key]))
		}
	}
	for _, f := range fields {
		list, ok := row[f.key].([]string)
		if !ok || f.ref == "" {
			continue
		}
		for _, k := range list {
			if s.find(f.ref, k) < 0 {
				return nil, InputError(fmt.Sprintf("%s %v tidak ditemukan", f.label, k))
			}
		}
	}
	if entity == "account-officer" {
		form, _ := row["cabang"].([]string)
		fin, err := cabangAOFinal(form, nil, s.statusCabang)
		if err != nil {
			return nil, err
		}
		row["cabang"] = fin
		row["unit"] = fin[0]
	}
	row["kode"] = s.nextKode(entity)
	if entity == "account-officer" {
		row["jumlah_nasabah"] = 0
	}
	if entity == "pengajuan" {
		row["created_at"] = time.Now().Format(time.RFC3339) // waktu pembuatan, dengan jam
	}
	s.data[entity] = append(s.data[entity], row)
	return row, nil
}

// Update mengganti isi baris (kode tetap) dengan isian baru yang sudah divalidasi.
func (s *Store) Update(entity, kode string, in map[string]string) (Row, error) {
	if !updatable[entity] {
		return nil, InputError("Data ini tidak bisa diubah lewat aplikasi")
	}
	row, fields, err := validate(entity, in)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find(entity, kode)
	if i < 0 {
		return nil, ErrNotFound
	}
	for _, f := range fields {
		if v, _ := row[f.key].(string); f.ref != "" && v != "" && s.find(f.ref, v) < 0 {
			return nil, InputError(fmt.Sprintf("%s %v tidak ditemukan", f.label, row[f.key]))
		}
	}
	for _, f := range fields {
		list, ok := row[f.key].([]string)
		if !ok || f.ref == "" {
			continue
		}
		for _, k := range list {
			if s.find(f.ref, k) < 0 {
				return nil, InputError(fmt.Sprintf("%s %v tidak ditemukan", f.label, k))
			}
		}
	}
	if entity == "account-officer" {
		form, _ := row["cabang"].([]string)
		sudah, _ := s.data[entity][i]["cabang"].([]string)
		fin, err := cabangAOFinal(form, sudah, s.statusCabang)
		if err != nil {
			return nil, err
		}
		row["cabang"] = fin
		row["unit"] = fin[0]
	}
	old := s.data[entity][i]
	if u, _ := old["username"].(string); u != "" {
		if row["penempatan"] == PenempatanCabang {
			return nil, errAkunCabang
		}
		row["username"] = u
	}
	row["kode"] = old["kode"]
	if v, ok := old["jumlah_nasabah"]; ok {
		row["jumlah_nasabah"] = v
	}
	s.data[entity][i] = row
	return row, nil
}

// Delete menghapus baris berdasarkan kode; ditolak bila masih dirujuk data lain.
func (s *Store) Delete(entity, kode string) error {
	if !Editable(entity) {
		return InputError("Data ini tidak bisa dihapus lewat aplikasi")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.find(entity, kode)
	if i < 0 {
		return ErrNotFound
	}
	if u, _ := s.data[entity][i]["username"].(string); u != "" {
		return errAkunHapus
	}
	for other, cols := range refs {
		for col, target := range cols {
			if target != entity {
				continue
			}
			n := 0
			for _, r := range s.data[other] {
				if strings.EqualFold(fmt.Sprint(r[col]), kode) {
					n++
				}
			}
			if n > 0 {
				return inUse(n, other)
			}
		}
	}
	rows := s.data[entity]
	s.data[entity] = append(rows[:i:i], rows[i+1:]...)
	return nil
}

func inUse(n int, other string) error {
	return ConflictError(fmt.Sprintf("Tidak bisa dihapus: masih dipakai oleh %d data %s. Hapus atau pindahkan data tersebut dulu.", n, labels[other]))
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
