package auth

import "strings"

// Role menentukan menu/submenu yang boleh dibuka dan apakah pemegangnya boleh
// menambah/menghapus user dan data master.
//
// Akses ditulis sebagai "menu/submenu" sesuai kunci di frontend/src/menu.js:
//   - "*"            semua menu
//   - "keuangan/*"   semua submenu Keuangan
//   - "profile/profil-saya"  satu submenu saja
//
// Role bertanda Tebakan masih usulan dan perlu dikonfirmasi tim pusat.
type Role struct {
	Kode      string   `json:"kode"`
	Prefix    string   `json:"prefix"` // awalan kode user, mis. KEU → KEU-001
	Nama      string   `json:"nama"`
	Deskripsi string   `json:"deskripsi"`
	Akses     []string `json:"akses"`
	Kelola    bool     `json:"kelola"`
	// KelolaData: data master yang boleh ditambah/diubah/dihapus role ini tanpa Kelola penuh
	// (mis. "karyawan" untuk Admin SDM). Kelola = true berarti semua data master.
	KelolaData []string `json:"kelola_data"`
	Tebakan    bool     `json:"tebakan"`
	// Kustom: role buatan dari Daftar Role › Tambah Role (lihat role_kustom.go). Bisa dihapus bila tidak dipakai akun.
	Kustom bool `json:"kustom"`
}

const (
	RoleAdmin = "ASDIR"
	// RoleStaffVerifikator: role pemeriksa Daftar Verifikasi (Mich, 2026-12-19).
	RoleStaffVerifikator = "STAFF_VERIFIKATOR"
	// SubRoleKaryawan: sub-role tambahan yang bisa dipasang ke user dengan role apa pun.
	// Memberi akses absensi, pengajuan, perjalanan dinas, dan daftar master (baca saja).
	SubRoleKaryawan = "KARYAWAN"
	// Absensi: halaman SDM › Absensi. Semua role boleh membukanya karena setiap
	// karyawan pusat yang punya akun wajib absen, apa pun role-nya.
	Absensi = "sdm/absensi"
	// Pengajuan cuti-izin-sakit dan perjalanan dinas: semua karyawan membuat pengajuan sendiri;
	// Admin/Manajer SDM memutuskan. Gaji hanya untuk Admin SDM dan Manajer SDM.
	PengajuanIzin   = "sdm/pengajuan-cuti-izin-sakit"
	PerjalananDinas = "sdm/perjalanan-dinas"
	PengajuanLembur = "sdm/pengajuan-lembur"
	Gaji            = "sdm/gaji"
)

// gabung menyatukan beberapa daftar akses.
func gabung(parts ...[]string) []string {
	var out []string
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// daftarMaster: daftar data pelayanan yang boleh dilihat semua karyawan (pusat maupun cabang).
// Hanya lihat: menambah, mengubah, dan menghapus tetap dibatasi Kelola (lihat CanManageEntity).
// Daftar User, Daftar Role, dan Data Karyawan tidak termasuk karena sensitif.
var daftarMaster = []string{
	"profile/daftar-bank", "profile/daftar-area-pelayanan", "profile/daftar-unit-pelayanan",
	"profile/daftar-mitra", "profile/daftar-account-officer",
}

// sdmStaf: submenu SDM selain Gaji, untuk role yang memegang bagian SDM tanpa melihat gaji.
var sdmStaf = gabung([]string{"sdm/data-karyawan", Absensi, PengajuanIzin, PerjalananDinas, PengajuanLembur, "sdm/slip-saya"}, daftarMaster)

// pengajuanKaryawan: menu yang dimiliki setiap karyawan, termasuk daftar master (baca saja).
var pengajuanKaryawan = gabung([]string{Absensi, PengajuanIzin, PerjalananDinas, PengajuanLembur, "sdm/slip-saya"}, daftarMaster)

var rolesBawaan = []Role{
	{
		Kode: RoleAdmin, Prefix: "ADM", Nama: "Asisten Direktur",
		Deskripsi: "Akses penuh ke seluruh menu, termasuk menambah/mengubah/menghapus user dan data master",
		Akses:     []string{"*"}, Kelola: true,
	},
	{
		Kode: "MANAJER", Prefix: "MGR", Nama: "Manajer Pusat",
		Deskripsi: "Melihat seluruh menu dan laporan, tanpa mengubah user dan data master",
		Akses:     gabung([]string{"profile/profil-saya", "dashboard/*", "keuangan/*", "pembiayaan/*", "operasional/*"}, sdmStaf), Tebakan: true,
	},
	{
		Kode: "KEUANGAN", Prefix: "KEU", Nama: "Staf Keuangan",
		Deskripsi: "Profil sendiri, Dashboard Keuangan, dan seluruh menu Keuangan",
		Akses:     gabung([]string{"profile/profil-saya", "dashboard/dashboard-keuangan", "keuangan/*"}, pengajuanKaryawan),
	},
	{
		Kode: "SDM", Prefix: "SDM", Nama: "Staf SDM",
		Deskripsi: "Profil sendiri, Dashboard SDM, dan seluruh menu SDM",
		Akses:     gabung([]string{"profile/profil-saya", "dashboard/dashboard-sdm"}, sdmStaf), Tebakan: true,
	},
	{
		Kode: "AO", Prefix: "AO", Nama: "Account Officer",
		Deskripsi: "Profil sendiri, Dashboard Pembiayaan, dan seluruh menu Pembiayaan",
		Akses:     gabung([]string{"profile/profil-saya", "dashboard/dashboard-pembiayaan", "pembiayaan/*"}, pengajuanKaryawan), Tebakan: true,
	},
	{
		Kode: "OPERASIONAL", Prefix: "OPS", Nama: "Staf Operasional",
		Deskripsi: "Profil sendiri, Dashboard Operasional, dan seluruh menu Operasional",
		Akses:     gabung([]string{"profile/profil-saya", "dashboard/dashboard-operasional", "operasional/*"}, pengajuanKaryawan), Tebakan: true,
	},
	{
		Kode: "ADMIN_SDM", Prefix: "ASD", Nama: "Admin SDM",
		Deskripsi: "Profil sendiri, seluruh menu SDM, dan mengelola data karyawan serta sarana prasarana",
		// daftar master: untuk memilih unit dan melihat data pelayanan (baca saja).
		// Admin SDM dan Manajer SDM juga membuat akun login karyawan (Mich, 2026-12-15).
		// Tanpa Gaji dan Periode Gaji (Mich, 2026-12-19). Sarana Prasarana tetap dibuka dan dikelola.
		Akses: gabung([]string{"profile/profil-saya", "sdm/sarana-prasarana"}, sdmStaf), KelolaData: []string{"karyawan", "sarana"},
	},
	{
		Kode: "ADMIN_BISNIS", Prefix: "ABS", Nama: "Admin Bisnis",
		Deskripsi: "Profil sendiri dan seluruh menu Pelayanan (termasuk Simulasi Pinjaman)",
		Akses:     gabung([]string{"profile/profil-saya", "pelayanan/*"}, pengajuanKaryawan), KelolaData: []string{"pengajuan"},
	},
	{
		Kode: "MANAJER_SDM", Prefix: "MSD", Nama: "Manajer SDM",
		Deskripsi: "Profil sendiri, Dashboard SDM, seluruh menu SDM, mengelola data dan akun karyawan serta sarana prasarana",
		// Manajer SDM boleh membuka Slip Gaji dan Periode Gaji (keputusan Mich, 2026-12-17).
		Akses:      gabung([]string{"profile/profil-saya", "dashboard/dashboard-sdm", "sdm/gaji", "sdm/periode-gaji", "sdm/sarana-prasarana"}, sdmStaf),
		KelolaData: []string{"karyawan", "sarana", "gaji"}, Tebakan: true,
	},
	{
		Kode: "ADMIN_SARANA_PRASARANA", Prefix: "ASP", Nama: "Admin Sarana Prasarana",
		Deskripsi: "Profil sendiri, Sarana Prasarana (mengelola barang dan unit), serta absensi dan pengajuan karyawan",
		// Sarana Prasarana hanya untuk role ini, Manajer SDM, Admin SDM, dan Administrator (keputusan Mich, 2026-12-17).
		Akses:      gabung([]string{"profile/profil-saya", "sdm/sarana-prasarana"}, pengajuanKaryawan),
		KelolaData: []string{"sarana"}, Tebakan: true,
	},
	{
		// Role bank (Mich, 2026-12-19): User Bank hanya Daftar SLIK. Admin Bank memuat semua hak User Bank.
		Kode: "USER_BANK", Prefix: "UBK", Nama: "User Bank",
		Deskripsi: "Profil sendiri dan Daftar SLIK",
		Akses:     []string{"profile/profil-saya", "pembiayaan/daftar-slik"},
	},
	{
		Kode: "ADMIN_BANK", Prefix: "ABK", Nama: "Admin Bank",
		Deskripsi: "Seluruh hak User Bank (hak tambahan belum ditentukan)",
		Akses:     []string{"profile/profil-saya", "pembiayaan/daftar-slik"},
	},
}

// rolesJabatan: role per jabatan karyawan Pusat (Mich, 2026-12-18). Nama role sama dengan jabatan.
// Hak akses awal menyalin role bawaan terdekat dan ditandai Tebakan sampai dikonfirmasi tim pusat.
var rolesJabatanDasar = []Role{
	jabatan("MANAGER_BISNIS", "MBS", "Manager Bisnis", "MANAJER"),
	jabatan("ADMIN_COLL_BISNIS", "ACB", "Admin Coll & Bisnis", "ADMIN_BISNIS"),
	jabatan("MANAGER_KEUANGAN", "MKE", "Manager Keuangan", "MANAJER"),
	jabatan("ADMIN_KEUANGAN", "AKE", "Admin Keuangan", "KEUANGAN"),
	jabatan("ADMIN_KOPERASI", "AKO", "Admin Koperasi", "KEUANGAN"),
	jabatan("MANAGER_INTERNAL_CONTROL", "MIC", "Manager Internal Control", "MANAJER"),
	jabatan("ADMIN_INTERNAL_CONTROL", "AIC", "Admin Internal Control", "KEUANGAN"),
	jabatan("MANAGER_AUDIT_INTERNAL", "MAI", "Manager Audit Internal", "MANAJER"),
	jabatan("ADMIN_AUDIT_INTERNAL", "AAI", "Admin Audit Internal", "KEUANGAN"),
	jabatan("SPV_OPERASIONAL", "SPV", "SPV Operasional", "OPERASIONAL"),
	jabatan("KADEPT_COLLECTION", "KDC", "Kadept.Collection", "MANAJER"),
	jabatan("COLLECTION_OPERASIONAL", "COP", "Collection- Operasional", "OPERASIONAL"),
	jabatan("ADMIN_OPERASIONAL", "AOP", "Admin Operasional", "OPERASIONAL"),
	jabatan("MANAGER_SDM_SARANA", "MSS", "Manager SDM & Sarana", "MANAJER_SDM"),
	jabatan("ADMIN_SDM_SARANA", "ASS", "Admin SDM & Sarana", "ADMIN_SDM"),
	jabatan("ADMIN_SARANA", "ASA", "Admin Sarana", "ADMIN_SARANA_PRASARANA"),
	jabatan("STAFF_SARANA", "SSA", "Staff Sarana", "ADMIN_SARANA_PRASARANA"),
	jabatan("IT", "ITU", "IT", "SDM"),
	jabatan("SEKRETARIATAN", "SKR", "Sekretariatan", "SDM"),
}

// rolesJabatan: rolesJabatanDasar ditambah hak akses khusus per role (Mich, 2026-12-18):
// Manager Bisnis ikut mengelola Form dan Daftar Pengajuan.
// Manager Keuangan boleh membuka Gaji dan Periode Gaji (Mich, 2026-12-19; hanya lihat, tidak ikut kelola gaji).
var rolesJabatan = tambahAksesRole(rolesJabatanDasar, map[string][]string{
	"MANAGER_BISNIS":   {"pelayanan/daftar-pengajuan", "pelayanan/form-pengajuan"},
	"MANAGER_KEUANGAN": {"sdm/gaji", "sdm/periode-gaji"},
})

// tambahAksesRole menambahkan hak akses ke role tertentu tanpa mengubah slice asalnya.
func tambahAksesRole(daftar []Role, tambahan map[string][]string) []Role {
	out := make([]Role, len(daftar))
	for i, r := range daftar {
		if extra, ok := tambahan[r.Kode]; ok {
			r.Akses = gabung(append(append([]string{}, r.Akses...), extra...))
		}
		out[i] = r
	}
	return out
}

// jabatan membuat role jabatan dengan hak akses dan data kelola salinan dari role bawaan dasar.
func jabatan(kode, prefix, nama, dasar string) Role {
	var src Role
	for _, r := range rolesBawaan {
		if r.Kode == dasar {
			src = r
		}
	}
	return Role{
		Kode: kode, Prefix: prefix, Nama: nama,
		Deskripsi:  "Role jabatan " + nama + ". Hak akses awal menyalin " + src.Nama + ", perlu dikonfirmasi.",
		Akses:      src.Akses,
		KelolaData: src.KelolaData,
		Tebakan:    true,
	}
}

// roles: role bawaan lalu role jabatan.
// Aksi yang diatur per user lewat Akses menu (Mich, 2026-12-21). Nama sama dengan submenu di menu.js (aksi: true).
const (
	AksiPeriksaVerifikasi = "verifikasi-periksa"
	AksiSetujuiVerifikasi = "verifikasi-setujui"
	AksiSetujuiKomite     = "komite-setujui"
)

// rolesVerifikasi: Staff Verifikator (Daftar Verifikasi, Mich 2026-12-19). Pemegangnya memeriksa pengajuan.
// Urutan kode user pemegang role ini menentukan Verifikator 1, 2, dan 3 (lihat master/verifikasi.go).
var rolesVerifikasi = []Role{
	{
		Kode: RoleStaffVerifikator, Prefix: "SVF", Nama: "Staff Verifikator",
		Deskripsi:  "Memeriksa pengajuan di Daftar Verifikasi. Pengajuan pindah ke tabel Verifikator sesuai urutan pemegang role.",
		Akses:      []string{"profile/profil-saya", "operasional/daftar-verifikasi"},
		KelolaData: []string{AksiPeriksaVerifikasi, AksiSetujuiVerifikasi}, Tebakan: true,
	},
}

var roles = append(append(append([]Role{}, rolesBawaan...), rolesVerifikasi...), rolesJabatan...)

// subRoles: sub-role tambahan. Akses efektif user = akses role utama + akses sub-role.
var subRoles = []Role{
	{
		Kode: SubRoleKaryawan, Nama: "Karyawan",
		Deskripsi: "Absensi (masuk/pulang dengan GPS dan foto), pengajuan cuti-izin-sakit, perjalanan dinas, dan daftar master (baca saja). Bisa ditambahkan ke role lain.",
		Akses:     pengajuanKaryawan,
	},
}

// SubRoles mengembalikan salinan daftar sub-role.
func SubRoles() []Role {
	out := make([]Role, len(subRoles))
	for i, r := range subRoles {
		out[i] = denganAkses(r)
	}
	return out
}

// SubRoleByKode mencari sub-role menurut kode.
func SubRoleByKode(kode string) (Role, bool) {
	kode = strings.ToUpper(strings.TrimSpace(kode))
	for _, r := range subRoles {
		if r.Kode == kode {
			return denganAkses(r), true
		}
	}
	return Role{}, false
}

// EfektifRole menggabungkan role utama dan sub-role user. Kelola dan KelolaData hanya dari role utama.
func EfektifRole(u User) (Role, bool) {
	r, ok := RoleByKode(u.Role)
	if !ok {
		return Role{}, false
	}
	if ubahan, ada := aksesUserDari(u.Username); ada {
		r.Akses = ubahan // hak akses khusus user menggantikan role dan sub-role
	} else if sub, ok := SubRoleByKode(u.SubRole); ok && u.SubRole != "" {
		r.Akses = gabung(r.Akses, sub.Akses)
	}
	r.Akses = tanpaGaji(u.Role, r.Akses)
	if izin, ada := izinUserDari(u.Username); ada {
		r.KelolaData = izin // izin per user menggantikan izin kelola bawaan role
	}
	if !roleBolehGaji[u.Role] {
		r.KelolaData = tanpaIzinGaji(r.KelolaData)
	}
	return r, true
}

// tanpaGaji: data gaji, periode gaji, dan gaji karyawan hanya untuk role di roleBolehGaji
// (Asisten Direktur, Manajer SDM, Manajer SDM & Sarana, dan Manager Keuangan; Admin SDM tidak termasuk, Mich 2026-12-19).
// Berlaku juga untuk hak akses yang diubah lewat Daftar Role (role_akses), jadi aturan ini tidak bisa dilewati dari sana.
// Wildcard "*" dan "sdm/*" pada role lain diganti daftar menu SDM staf (tanpa gaji).
func tanpaGaji(role string, akses []string) []string {
	if roleBolehGaji[role] {
		return akses
	}
	out := make([]string, 0, len(akses))
	for _, a := range akses {
		switch a {
		case "sdm/gaji", "sdm/periode-gaji":
			continue
		case "*", "sdm/*":
			out = append(out, sdmStaf...)
		default:
			out = append(out, a)
		}
	}
	return gabung(out)
}

// Roles mengembalikan salinan daftar role (bawaan, jabatan, lalu buatan).
func Roles() []Role {
	daftar := semuaRole()
	out := make([]Role, len(daftar))
	for i, r := range daftar {
		out[i] = denganAkses(r)
	}
	return out
}

func RoleByKode(kode string) (Role, bool) {
	kode = strings.ToUpper(strings.TrimSpace(kode))
	for _, r := range semuaRole() {
		if r.Kode == kode {
			return denganAkses(r), true
		}
	}
	return Role{}, false
}

// semuaRole: role bawaan, role jabatan, dan role buatan (Daftar Role › Tambah Role).
func semuaRole() []Role {
	kustomMu.RLock()
	defer kustomMu.RUnlock()
	return semuaRoleTanpaKunci()
}

// semuaRoleTanpaKunci harus dipanggil saat kustomMu sudah terkunci (baca atau tulis).
func semuaRoleTanpaKunci() []Role {
	out := make([]Role, 0, len(roles)+len(rolesKustom))
	out = append(out, roles...)
	return append(out, rolesKustom...)
}

// PunyaAksi memeriksa hak satu aksi verifikasi (mis. AksiPeriksaVerifikasi). Hak ini diatur lewat izin per user
// (Daftar User > Izin), sama seperti izin kelola data. Role yang punya Kelola penuh selalu boleh.
func PunyaAksi(u User, aksi string) bool {
	r, ok := EfektifRole(u)
	if !ok {
		return false
	}
	if r.Kelola {
		return true
	}
	for _, k := range r.KelolaData {
		if k == aksi {
			return true
		}
	}
	return false
}

// CanView memeriksa apakah user (role + sub-role) boleh membuka halaman "menu/submenu".
func CanView(u User, path string) bool {
	r, ok := EfektifRole(u)
	if !ok {
		return false
	}
	for _, a := range r.Akses {
		if a == "*" || a == path || (strings.HasSuffix(a, "/*") && strings.HasPrefix(path, strings.TrimSuffix(a, "*"))) {
			return true
		}
	}
	return false
}

// CanManage memeriksa apakah role boleh menambah/mengubah/menghapus user dan semua data master.
func CanManage(u User) bool {
	r, ok := EfektifRole(u)
	return ok && r.Kelola
}

// CanManageEntity memeriksa apakah role boleh mengubah data master tertentu (mis. "karyawan").
func CanManageEntity(u User, entity string) bool {
	r, ok := EfektifRole(u)
	if !ok {
		return false
	}
	if r.Kelola {
		return true
	}
	for _, e := range r.KelolaData {
		if e == entity {
			return true
		}
	}
	return false
}

// tanpaIzinGaji membuang izin kelola gaji untuk role yang tidak berhak (lihat roleBolehGaji).
func tanpaIzinGaji(izin []string) []string {
	out := make([]string, 0, len(izin))
	for _, i := range izin {
		if i != "gaji" {
			out = append(out, i)
		}
	}
	return out
}
