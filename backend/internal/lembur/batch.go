package lembur

import "sort"

// Anggota: satu karyawan di dalam pengajuan batch.
type Anggota struct {
	Kode    string `json:"kode"`
	Nama    string `json:"nama"`
	Divisi  string `json:"divisi"`
	Jabatan string `json:"jabatan"`
}

// BatchView: satu pengajuan batch dari Manajer SDM, dengan daftar karyawan yang ikut.
type BatchView struct {
	Batch        string    `json:"batch"`
	Konteks      string    `json:"konteks"`
	Tanggal      string    `json:"tanggal"`
	Jam          float64   `json:"jam"`
	HariLibur    bool      `json:"hari_libur"`
	DiajukanOleh string    `json:"diajukan_oleh"`
	Jumlah       int       `json:"jumlah"`
	Karyawan     []Anggota `json:"karyawan"`
}

// groupBatch mengelompokkan pengajuan menurut batch. Pengajuan mandiri (tanpa batch) dilewati.
// Urutan batch mengikuti urutan pertama kemunculannya di rows.
func groupBatch(rows []Pengajuan) []BatchView {
	idx := map[string]int{}
	var out []BatchView
	for _, r := range rows {
		if r.Batch == "" {
			continue
		}
		i, ok := idx[r.Batch]
		if !ok {
			out = append(out, BatchView{
				Batch: r.Batch, Konteks: r.Konteks, Tanggal: r.Tanggal, Jam: r.Jam,
				HariLibur: r.HariLibur, DiajukanOleh: r.DiajukanOleh,
			})
			i = len(out) - 1
			idx[r.Batch] = i
		}
		out[i].Karyawan = append(out[i].Karyawan, Anggota{Kode: r.Karyawan, Nama: r.Nama, Divisi: r.Divisi, Jabatan: r.Jabatan})
	}
	for i := range out {
		sort.Slice(out[i].Karyawan, func(a, b int) bool { return out[i].Karyawan[a].Nama < out[i].Karyawan[b].Nama })
		out[i].Jumlah = len(out[i].Karyawan)
	}
	return out
}
