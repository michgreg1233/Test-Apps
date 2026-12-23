package master

import (
	"fmt"
	"net/http"
	"time"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// Bank > Daftar Approval (Mich, 2026-12-21): pengajuan yang berkas slik.pdf sudah ada (Status SLIK OKE)
// dan sudah disetujui Komite (komite_status = "Disetujui"). Aksi Setujui di Komite belum aktif,
// jadi daftar ini kosong sampai aksi itu mengisi komite_status.
const halamanDaftarApproval = "pembiayaan/daftar-approval"

const komiteDisetujui = "Disetujui"

// DaftarApproval: GET /api/approval → {"rows": [...]}. Hanya membaca, tidak mengubah data.
func (h *Handler) DaftarApproval(w http.ResponseWriter, r *http.Request) {
	u, _ := auth.CurrentUser(r)
	if !auth.CanView(u, halamanDaftarApproval) {
		auth.WriteJSON(w, http.StatusForbidden, map[string]string{"error": "Anda tidak punya akses ke Daftar Approval"})
		return
	}
	rows, err := h.store.List("pengajuan")
	if err != nil {
		writeErr(w, err)
		return
	}
	units, err := h.store.List("unit-pelayanan")
	if err != nil {
		writeErr(w, err)
		return
	}
	namaUnit := map[string]string{}
	for _, x := range units {
		namaUnit[fmt.Sprint(x["kode"])] = fmt.Sprint(x["nama"])
	}
	kini := time.Now()
	out := []map[string]any{}
	for _, baris := range rows {
		if teksBaris(baris, "komite_status") != komiteDisetujui {
			continue
		}
		if teksBaris(baris, "ditolak_tahap") != "" {
			continue
		}
		if teksBaris(baris, "approval_status") != "" {
			continue // sudah diputuskan bank: pindah ke Checker Akad atau Approval Ditolak
		}
		item := barisVerifikasi(baris, namaUnit, kini)
		if !adaBerkasSlik(teksBaris(baris, "kode")) { // syarat tetap: Berkas Slik sudah diunggah
			continue // berkas slik.pdf belum diunggah
		}
		// Data untuk Cetak MAUK ikut di baris ini, supaya cetak tidak perlu membaca daftar pengajuan
		// (yang butuh akses halaman Pengajuan). Tanpa ini, tujuan_penggunaan dan lainnya hilang (undefined).
		for _, k := range kolomMAUK {
			item[k] = baris[k]
		}
		out = append(out, item)
	}
	auth.WriteJSON(w, http.StatusOK, map[string]any{"rows": out})
}

// kolomMAUK: kolom pengajuan yang dipakai Cetak MAUK (frontend/src/components/CetakMemo.js).
var kolomMAUK = []string{
	"nopen", "nama_ktp", "tempat_lahir_ktp", "tanggal_lahir_ktp", "status_perkawinan", "nik_ktp", "npwp",
	"alamat_ktp", "rt_ktp", "rw_ktp", "kelurahan_ktp", "kecamatan_ktp", "kabupaten_kota_ktp", "provinsi_ktp",
	"kode_pos_ktp", "nama_ibu_kandung", "no_tlp", "nama_pasangan", "tempat_lahir_pasangan",
	"tanggal_lahir_pasangan", "nik_pasangan", "angsuran", "tujuan_penggunaan", "plafon", "tenor",
	"jenis_pinjaman", "jenis_akad", "tanggal_input", "nomor_skep", "kelompok_pensiun", "penerbit_skep",
	"terima_bersih", "sim_suku_bunga", "sim_gaji_bersih", "sim_baa", "sim_angsuran", "sim_angsuran_dimuka",
	"sim_pelunasan", "sim_potongan",
}
