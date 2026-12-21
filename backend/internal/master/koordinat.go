package master

import "strconv"

// checkKoordinat memastikan latitude (-90..90) dan longitude (-180..180) pengajuan berupa angka yang valid.
// Nilai kosong diperbolehkan (belum diisi). NaN dan infinity ditolak.
func checkKoordinat(row Row) error {
	if v, _ := row["latitude"].(string); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || !(f >= -90 && f <= 90) {
			return InputError("Latitude harus angka antara -90 dan 90")
		}
	}
	if v, _ := row["longitude"].(string); v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || !(f >= -180 && f <= 180) {
			return InputError("Longitude harus angka antara -180 dan 180")
		}
	}
	return nil
}
