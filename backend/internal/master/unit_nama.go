package master

import "fmt"

// tambahNamaUnit menambahkan <kolom>_nama untuk setiap kolom yang mengacu ke unit pelayanan (ref "unit-pelayanan"),
// supaya tabel dan popup menampilkan nama unit, bukan kodenya. Kode tetap ada di kolom aslinya dan dipakai untuk simpan.
// Bila nama tidak ditemukan, kode dipakai sebagai cadangan.
func (h *Handler) tambahNamaUnit(entity string, rows []Row) error {
	var kolom []string
	for _, f := range editable[entity] {
		if f.ref == "unit-pelayanan" {
			kolom = append(kolom, f.key)
		}
	}
	if len(kolom) == 0 || len(rows) == 0 {
		return nil
	}
	units, err := h.store.List("unit-pelayanan")
	if err != nil {
		return err
	}
	nama := map[string]string{}
	for _, u := range units {
		nama[fmt.Sprint(u["kode"])] = fmt.Sprint(u["nama"])
	}
	for _, r := range rows {
		for _, k := range kolom {
			kode, _ := r[k].(string)
			if kode == "" {
				continue
			}
			if n := nama[kode]; n != "" {
				r[k+"_nama"] = n
			} else {
				r[k+"_nama"] = kode
			}
		}
	}
	return nil
}
