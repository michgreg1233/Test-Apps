package master

import "fmt"

// tambahNamaUnit menambahkan <kolom>_nama untuk setiap kolom yang mengacu ke cabang/unit pelayanan (ref "unit-pelayanan")
// dan ke area pelayanan (ref "area-pelayanan"), supaya tabel dan popup menampilkan nama, bukan kodenya.
// Kode tetap ada di kolom aslinya dan dipakai untuk simpan. Bila nama tidak ditemukan, kode dipakai sebagai cadangan.
// Kolom daftar (mis. cabang AO) menghasilkan daftar nama.
func (h *Handler) tambahNamaUnit(entity string, rows []Row) error {
	var unitKolom, areaKolom []string
	for _, f := range editable[entity] {
		switch f.ref {
		case "unit-pelayanan":
			unitKolom = append(unitKolom, f.key)
		case "area-pelayanan":
			areaKolom = append(areaKolom, f.key)
		}
	}
	if len(rows) == 0 || (len(unitKolom) == 0 && len(areaKolom) == 0) {
		return nil
	}
	if len(unitKolom) > 0 {
		units, err := h.store.List("unit-pelayanan")
		if err != nil {
			return err
		}
		if err := isiNama(rows, unitKolom, units); err != nil {
			return err
		}
	}
	// AO: area ditentukan dari cabang pertama (form AO memakai area untuk menyaring cabang saat diubah).
	// Bila cabang AO berasal dari beberapa area, yang dipakai hanya area cabang pertama.
	if entity == "account-officer" {
		units, err := h.store.List("unit-pelayanan")
		if err != nil {
			return err
		}
		areaUnit := map[string]string{}
		for _, u := range units {
			areaUnit[fmt.Sprint(u["kode"])] = fmt.Sprint(u["area"])
		}
		for _, r := range rows {
			if daftar, ok := r["cabang"].([]string); ok && len(daftar) > 0 {
				r["area"] = areaUnit[daftar[0]]
			}
		}
	}
	if len(areaKolom) > 0 {
		areas, err := h.store.List("area-pelayanan")
		if err != nil {
			return err
		}
		if err := isiNama(rows, areaKolom, areas); err != nil {
			return err
		}
	}
	return nil
}

// isiNama menulis <kolom>_nama dari daftar master (kode → nama) untuk tiap kolom rujukan.
func isiNama(rows []Row, kolom []string, master []Row) error {
	nama := map[string]string{}
	for _, m := range master {
		nama[fmt.Sprint(m["kode"])] = fmt.Sprint(m["nama"])
	}
	for _, r := range rows {
		for _, k := range kolom {
			if daftar, ok := r[k].([]string); ok {
				out := make([]string, 0, len(daftar))
				for _, kode := range daftar {
					out = append(out, namaAtau(nama, kode))
				}
				r[k+"_nama"] = out
				continue
			}
			kode, _ := r[k].(string)
			if kode == "" {
				continue
			}
			r[k+"_nama"] = namaAtau(nama, kode)
		}
	}
	return nil
}

// namaAtau: nama dari daftar, atau kode bila nama tidak ditemukan.
func namaAtau(nama map[string]string, kode string) string {
	if n := nama[kode]; n != "" {
		return n
	}
	return kode
}
