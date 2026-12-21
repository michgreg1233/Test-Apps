package master

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/koperasi-cempaka/backend/internal/auth"
)

// Catatan wajib (Mich, 2026-12-21): setiap aksi yang mengubah tahap (Setujui, Tolak, Revisi, Approve Pelengkapan)
// membawa catatan dari user yang melakukan aksi. Simpan Hasil SLIK sudah punya Keterangan wajib sendiri.
// Riwayat tahap yang menyimpan catatan ini dibuat di bagian berikutnya.

const maksCatatan = 500

type isiCatatan struct {
	Catatan string `json:"catatan"`
}

// bacaCatatan membaca catatan dari body JSON. Kosong atau lebih dari maksCatatan karakter ditolak.
// Bila gagal, respons galat sudah ditulis dan ok = false.
func bacaCatatan(w http.ResponseWriter, r *http.Request) (string, bool) {
	var in isiCatatan
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&in); err != nil {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Catatan wajib diisi"})
		return "", false
	}
	c := strings.TrimSpace(in.Catatan)
	if c == "" {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Catatan wajib diisi"})
		return "", false
	}
	if utf8.RuneCountInString(c) > maksCatatan {
		auth.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "Catatan terlalu panjang (maksimal 500 karakter)"})
		return "", false
	}
	return c, true
}

// namaPelaku: user yang melakukan aksi, dicatat bersama catatan.
func namaPelaku(u auth.User) string {
	return u.Username
}
