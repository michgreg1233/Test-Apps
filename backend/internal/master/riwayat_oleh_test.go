package master

import (
	"testing"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// Kolom Oleh di Riwayat: "Nama - Role" untuk user yang ada, "Sistem" untuk aksi tanpa pelaku,
// dan teks asli untuk riwayat lama yang user-nya sudah tidak ada.
func TestLabelPelakuRiwayat(t *testing.T) {
	users := auth.NewUserStore()
	if err := users.Create("verif", "rahasia1", "Verifikator Uji", "STAFF_VERIFIKATOR"); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(users, NewStore())

	if got := h.labelPelaku("verif"); got != "Verifikator Uji - Staff Verifikator" {
		t.Errorf("user dengan nama dan role: %q, seharusnya \"Verifikator Uji - Staff Verifikator\"", got)
	}
	if got := h.labelPelaku(""); got != "Sistem" {
		t.Errorf("aksi tanpa pelaku: %q, seharusnya \"Sistem\"", got)
	}
	if got := h.labelPelaku("kry-010"); got != "kry-010" {
		t.Errorf("riwayat lama yang user-nya tidak ada: %q, seharusnya teks asli \"kry-010\"", got)
	}
}
