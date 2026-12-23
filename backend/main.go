// Server backend Aplikasi Koperasi Cempaka Bahtera Digdaya.
// Menyediakan API login/sesi dan (jika sudah di-build) menyajikan frontend React.
package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/koperasi-cempaka/backend/internal/absensi"
	"github.com/koperasi-cempaka/backend/internal/auth"
	"github.com/koperasi-cempaka/backend/internal/db"
	"github.com/koperasi-cempaka/backend/internal/lembur"
	"github.com/koperasi-cempaka/backend/internal/master"
	"github.com/koperasi-cempaka/backend/internal/sarana"
	"github.com/koperasi-cempaka/backend/internal/sdmdata"
	"github.com/koperasi-cempaka/backend/internal/simulasi"
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	// Baca pengaturan dari backend/.env (lihat .env.example).
	if ok, err := loadDotEnv(".env"); err != nil {
		log.Fatalf("Gagal membaca .env: %v", err)
	} else if ok {
		log.Println("Pengaturan dibaca dari .env")
	}

	addr := getenv("ADDR", ":8080")
	secret := os.Getenv("SESSION_SECRET")
	if secret == "" {
		log.Println("PERINGATAN: SESSION_SECRET kosong, memakai kunci acak (sesi hilang saat server restart)")
	}

	// Penyimpanan: PostgreSQL bila DATABASE_URL diisi, selain itu memori.
	var users auth.Users
	var store master.Repo
	var absen absensi.Store
	var sarStore sarana.Store
	var sdmStore sdmdata.Store
	var lemburStore lembur.Store
	if url := os.Getenv("DATABASE_URL"); url != "" {
		pool, err := db.Open(url)
		if err != nil {
			log.Fatalf("%v\nPeriksa DATABASE_URL di .env dan pastikan PostgreSQL sudah berjalan (lihat README bagian Database).", err)
		}
		defer pool.Close()
		if err := db.Migrate(pool); err != nil {
			log.Fatalf("Gagal menyiapkan tabel database: %v", err)
		}
		if os.Getenv("DB_ISI_CONTOH") == "true" {
			if seeded, err := master.SeedPG(pool); err != nil {
				log.Fatalf("Gagal mengisi data contoh: %v", err)
			} else if seeded {
				log.Println("Data contoh dimasukkan ke database (DB_ISI_CONTOH=true)")
			}
		}
		users, store, absen = auth.NewPGUsers(pool), master.NewPGStore(pool), absensi.NewPGStore(pool)
		if err := auth.MuatAksesPG(pool); err != nil {
			log.Fatalf("Gagal memuat hak akses role: %v", err)
		}
		if err := auth.MuatAksesUserPG(pool); err != nil {
			log.Fatalf("Gagal memuat hak akses per user: %v", err)
		}
		if err := auth.MuatIzinUserPG(pool); err != nil {
			log.Fatalf("Gagal memuat izin per user: %v", err)
		}
		if err := auth.MuatRoleKustomPG(pool); err != nil {
			log.Fatalf("Gagal memuat role buatan: %v", err)
		}
		sarStore = sarana.NewPGStore(pool)
		sdmStore = sdmdata.NewPGStore(pool)
		lemburStore = lembur.NewPGStore(pool)
		// Impor karyawan awal dari CSV dan akun login-nya, hanya bila tabel karyawan masih kosong.
		khusus, err := master.ParseRoleKhusus(os.Getenv("KARYAWAN_ROLE_KHUSUS"))
		if err != nil {
			log.Fatalf("%v", err)
		}
		if n, err := master.ImporKaryawanAwal(store, users, os.Getenv("KARYAWAN_AWAL_PASSWORD"), khusus); err != nil {
			log.Printf("CATATAN: impor karyawan awal dilewati: %v", err)
		} else if n > 0 {
			log.Printf("Impor karyawan awal: %d karyawan dimasukkan dari data kode", n)
		}
		log.Println("Penyimpanan: PostgreSQL")
	} else {
		users, store, absen = auth.NewUserStore(), master.NewStore(), absensi.NewMemStore()
		sarStore = sarana.NewMemStore()
		sdmStore = sdmdata.NewMemStore()
		lemburStore = lembur.NewMemStore()
		log.Println("CATATAN: DATABASE_URL kosong, data disimpan di memori dan hilang saat server dimulai ulang.")
	}

	// Akun admin awal dibuat bila belum ada (di database hanya sekali, saat pertama kali).
	adminUser := getenv("ADMIN_USERNAME", "admin")
	adminPass := os.Getenv("ADMIN_PASSWORD")
	if adminPass == "" {
		adminPass = "admin123"
		log.Println("PERINGATAN: ADMIN_PASSWORD kosong, memakai kata sandi bawaan 'admin123'. Ganti sebelum dipakai sungguhan.")
	}
	if err := users.Create(adminUser, adminPass, "Administrator Pusat", auth.RoleAdmin); err == nil {
		log.Printf("Akun admin awal '%s' dibuat", adminUser)
	} else if !errors.Is(err, auth.ErrUserExists) {
		log.Fatalf("Gagal membuat akun admin awal: %v", err)
	}

	sessions := auth.NewManager(secret, 8*time.Hour, os.Getenv("COOKIE_SECURE") == "true")
	h := auth.NewHandler(users, sessions)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/login", h.Login)
	mux.HandleFunc("POST /api/logout", h.Logout)
	mux.Handle("GET /api/me", h.Protect(http.HandlerFunc(h.Me)))
	mux.Handle("PUT /api/roles/{kode}/akses", h.Protect(http.HandlerFunc(h.SetRoleAkses)))
	mux.Handle("POST /api/roles", h.Protect(http.HandlerFunc(h.CreateRole)))
	mux.Handle("DELETE /api/roles/{kode}", h.Protect(http.HandlerFunc(h.DeleteRole)))
	mux.Handle("PUT /api/profile", h.Protect(http.HandlerFunc(h.UpdateProfile)))
	mux.Handle("PUT /api/profile/warna-sidebar", h.Protect(http.HandlerFunc(h.SetWarnaSidebar)))
	mux.Handle("GET /api/profile/foto", h.Protect(http.HandlerFunc(h.GetFoto)))
	mux.Handle("PUT /api/profile/foto", h.Protect(http.HandlerFunc(h.SetFoto)))
	mux.Handle("DELETE /api/profile/foto", h.Protect(http.HandlerFunc(h.DeleteFoto)))

	// Kelola user (khusus Administrator).
	mux.Handle("POST /api/users", h.Protect(http.HandlerFunc(h.CreateUser)))
	mux.Handle("PUT /api/users/{username}", h.Protect(http.HandlerFunc(h.UpdateUser)))
	mux.Handle("DELETE /api/users/{username}", h.Protect(http.HandlerFunc(h.DeleteUser)))
	mux.Handle("GET /api/users/{username}/akses", h.Protect(http.HandlerFunc(h.GetUserAkses)))
	mux.Handle("PUT /api/users/{username}/akses", h.Protect(http.HandlerFunc(h.SetUserAkses)))
	mux.Handle("DELETE /api/users/{username}/akses", h.Protect(http.HandlerFunc(h.ResetUserAkses)))
	mux.Handle("GET /api/users/{username}/izin", h.Protect(http.HandlerFunc(h.GetUserIzin)))
	mux.Handle("PUT /api/users/{username}/izin", h.Protect(http.HandlerFunc(h.SetUserIzin)))
	mux.Handle("DELETE /api/users/{username}/izin", h.Protect(http.HandlerFunc(h.ResetUserIzin)))

	// Data master Profile. Akses baca dicek per role; tambah/hapus khusus Administrator.
	if err := master.ImportAreaSekali(store); err != nil {
		log.Printf("CATATAN: daftar area pelayanan belum bisa ditambahkan: %v", err)
	}
	if err := master.ImportUnitSekali(store); err != nil {
		log.Printf("CATATAN: daftar unit pelayanan belum bisa diimpor: %v", err)
	}
	if n, err := master.SeedAccountOfficerAwal(store); err != nil {
		log.Printf("CATATAN: account officer awal belum bisa dibuat: %v", err)
	} else if n > 0 {
		log.Printf("Account officer awal: %d dibuat", n)
	}
	if n, err := master.SeedUserAwal(users, master.DataUserAwal); err != nil {
		log.Printf("CATATAN: user awal belum bisa dibuat: %v", err)
	} else if n > 0 {
		log.Printf("User awal: %d dibuat", n)
	}
	mh := master.NewHandler(users, store)
	h.SetKaryawanSync(master.NewSinkronKaryawan(store)) // user ber-sub-role Karyawan otomatis masuk daftar karyawan
	mux.Handle("GET /api/master/{entity}", h.Protect(http.HandlerFunc(mh.List)))
	mux.Handle("POST /api/master/{entity}", h.Protect(http.HandlerFunc(mh.Create)))
	mux.Handle("PUT /api/master/{entity}/{kode}", h.Protect(http.HandlerFunc(mh.Update)))
	mux.Handle("DELETE /api/master/{entity}/{kode}", h.Protect(http.HandlerFunc(mh.Delete)))
	mux.Handle("GET /api/pengajuan/opsi", h.Protect(http.HandlerFunc(mh.FormOpsi)))
		mux.Handle("GET /api/pengajuan/ditolak", h.Protect(http.HandlerFunc(mh.DaftarDitolak)))
	mux.Handle("GET /api/master/pengajuan/{kode}/berkas", h.Protect(http.HandlerFunc(mh.ListBerkas)))
	mux.Handle("PUT /api/master/pengajuan/{kode}/berkas/{jenis}", h.Protect(http.HandlerFunc(mh.UploadBerkas)))
	mux.Handle("GET /api/master/pengajuan/{kode}/berkas/{jenis}", h.Protect(http.HandlerFunc(mh.GetBerkas)))
	mux.Handle("DELETE /api/master/pengajuan/{kode}/berkas/{jenis}", h.Protect(http.HandlerFunc(mh.HapusBerkas)))
	mux.Handle("PUT /api/master/pengajuan/{kode}/berkas/{jenis}/nama", h.Protect(http.HandlerFunc(mh.GantiNamaBerkas)))
	mux.Handle("POST /api/master/pengajuan/{kode}/berkas-tambahan", h.Protect(http.HandlerFunc(mh.UploadBerkasTambahan)))
	mux.Handle("POST /api/master/karyawan/{kode}/akun", h.Protect(http.HandlerFunc(mh.BuatAkun)))
	mux.Handle("GET /api/slik/pengajuan", h.Protect(http.HandlerFunc(mh.DaftarSlik)))
	mux.Handle("PUT /api/slik/pengajuan/{kode}", h.Protect(http.HandlerFunc(mh.SimpanSlik)))

	// Operasional › Daftar Verifikasi: antrian dan tabel Verifikator 1-3.
	mux.Handle("GET /api/verifikasi", h.Protect(http.HandlerFunc(mh.DaftarVerifikasi)))
	mux.Handle("POST /api/verifikasi/{kode}/periksa", h.Protect(http.HandlerFunc(mh.PeriksaVerifikasi)))
	mux.Handle("POST /api/verifikasi/{kode}/setujui", h.Protect(http.HandlerFunc(mh.SetujuiVerifikasi)))
	mux.Handle("POST /api/verifikasi/{kode}/tolak", h.Protect(http.HandlerFunc(mh.TolakVerifikasi)))
	mux.Handle("POST /api/pending/{kode}/kembalikan", h.Protect(http.HandlerFunc(mh.KembalikanPending)))
	mux.Handle("GET /api/riwayat/{kode}", h.Protect(http.HandlerFunc(mh.RiwayatPengajuan)))
	// Bank > Daftar Approval: pengajuan ber-SLIK yang sudah disetujui Komite (hanya baca).
	mux.Handle("GET /api/approval", h.Protect(http.HandlerFunc(mh.DaftarApproval)))
	mux.Handle("POST /api/approval/{kode}/setujui", h.Protect(http.HandlerFunc(mh.SetujuiApproval)))
	mux.Handle("POST /api/approval/{kode}/tolak", h.Protect(http.HandlerFunc(mh.TolakApproval)))
	mux.Handle("GET /api/checker-akad", h.Protect(http.HandlerFunc(mh.DaftarCheckerAkad)))
	// Operasional › Daftar Komite: Revisi mengembalikan ke verifikator, Tolak memberi status Ditolak.
	mux.Handle("POST /api/komite/{kode}/revisi", h.Protect(http.HandlerFunc(mh.RevisiKomite)))
	mux.Handle("POST /api/komite/{kode}/setujui", h.Protect(http.HandlerFunc(mh.SetujuiKomite)))
	mux.Handle("POST /api/komite/{kode}/tolak", h.Protect(http.HandlerFunc(mh.TolakKomite)))
	mux.Handle("GET /api/pelengkapan", h.Protect(http.HandlerFunc(mh.DaftarPelengkapan)))
	mux.Handle("POST /api/pelengkapan/{kode}/approve", h.Protect(http.HandlerFunc(mh.ApprovePelengkapan)))
	mux.Handle("GET /api/dashboard/operasional", h.Protect(http.HandlerFunc(mh.DashboardOperasional)))

	// SDM › Absensi (absen masuk/pulang dengan GPS dan foto; rekap untuk Admin/Manajer SDM).
	if err := absensi.ImportLokasiKantor(absen); err != nil {
		log.Printf("CATATAN: lokasi kantor belum bisa ditambahkan: %v", err)
	}
	ah := absensi.NewHandler(absen, store)
	mux.Handle("GET /api/absensi/hari-ini", h.Protect(http.HandlerFunc(ah.Hari)))
	mux.Handle("POST /api/absensi/masuk", h.Protect(http.HandlerFunc(ah.Masuk)))
	mux.Handle("POST /api/absensi/pulang", h.Protect(http.HandlerFunc(ah.Pulang)))
	mux.Handle("GET /api/absensi/rekap", h.Protect(http.HandlerFunc(ah.Rekap)))
	mux.Handle("GET /api/absensi/foto", h.Protect(http.HandlerFunc(ah.Foto)))
	mux.Handle("GET /api/absensi/lokasi", h.Protect(http.HandlerFunc(ah.LokasiList)))
	mux.Handle("POST /api/absensi/lokasi", h.Protect(http.HandlerFunc(ah.LokasiTambah)))
	mux.Handle("DELETE /api/absensi/lokasi/{kode}", h.Protect(http.HandlerFunc(ah.LokasiHapus)))
	mux.Handle("GET /api/absensi/kode", h.Protect(http.HandlerFunc(ah.KodeList)))
	mux.Handle("POST /api/absensi/kode", h.Protect(http.HandlerFunc(ah.KodeSimpan)))
	mux.Handle("DELETE /api/absensi/kode", h.Protect(http.HandlerFunc(ah.KodeHapus)))
	mux.Handle("GET /api/absensi/libur", h.Protect(http.HandlerFunc(ah.LiburList)))
	mux.Handle("POST /api/absensi/libur", h.Protect(http.HandlerFunc(ah.LiburSimpan)))
	mux.Handle("DELETE /api/absensi/libur/{tanggal}", h.Protect(http.HandlerFunc(ah.LiburHapus)))

	// SDM › Pengajuan Lembur (karyawan mengajukan sendiri; Manajer SDM menyetujui dan mencatat untuk banyak karyawan).
	lb := lembur.NewHandler(lemburStore, store, absen)
	mux.Handle("GET /api/lembur/hari", h.Protect(http.HandlerFunc(lb.Hari)))
	mux.Handle("GET /api/lembur/saya", h.Protect(http.HandlerFunc(lb.Saya)))
	mux.Handle("POST /api/lembur/saya", h.Protect(http.HandlerFunc(lb.AjukanSaya)))
	mux.Handle("GET /api/lembur/persetujuan", h.Protect(http.HandlerFunc(lb.Persetujuan)))
	mux.Handle("PUT /api/lembur/{kode}/keputusan", h.Protect(http.HandlerFunc(lb.Putus)))
	mux.Handle("POST /api/lembur/manajer", h.Protect(http.HandlerFunc(lb.Manajer)))
	mux.Handle("GET /api/lembur/batch", h.Protect(http.HandlerFunc(lb.Batch)))
	mux.Handle("GET /api/lembur/disetujui", h.Protect(http.HandlerFunc(lb.Disetujui)))

	// SDM › Gaji, pengajuan cuti-izin-sakit, dan perjalanan dinas.
	sd := sdmdata.NewHandler(sdmStore, store, absen)
	mux.Handle("GET /api/sdm/gaji", h.Protect(http.HandlerFunc(sd.ListGaji)))
	mux.Handle("PUT /api/sdm/gaji/{kode}", h.Protect(http.HandlerFunc(sd.SetGaji)))
	mux.Handle("GET /api/sdm/gaji/{kode}/keterlambatan", h.Protect(http.HandlerFunc(sd.Keterlambatan)))
	mux.Handle("GET /api/sdm/periode-gaji", h.Protect(http.HandlerFunc(sd.ListPeriode)))
	mux.Handle("PUT /api/sdm/periode-gaji/{kode}", h.Protect(http.HandlerFunc(sd.SetPeriode)))
	mux.Handle("GET /api/sdm/periode", h.Protect(http.HandlerFunc(sd.ListPeriodeMaster)))
	mux.Handle("POST /api/sdm/periode", h.Protect(http.HandlerFunc(sd.CreatePeriodeMaster)))
	mux.Handle("POST /api/sdm/periode/{periode}/submit", h.Protect(http.HandlerFunc(sd.SubmitPeriode)))
	mux.Handle("GET /api/sdm/slip", h.Protect(http.HandlerFunc(sd.ListSlip)))
	mux.Handle("GET /api/slip/saya", h.Protect(http.HandlerFunc(sd.ListSlipSaya)))
	mux.Handle("GET /api/sdm/izin", h.Protect(http.HandlerFunc(sd.ListIzin)))
	mux.Handle("POST /api/sdm/izin", h.Protect(http.HandlerFunc(sd.CreateIzin)))
	mux.Handle("PUT /api/sdm/izin/{kode}/keputusan", h.Protect(http.HandlerFunc(sd.PutusIzin)))
	mux.Handle("GET /api/sdm/perjadin", h.Protect(http.HandlerFunc(sd.ListPerjadin)))
	mux.Handle("POST /api/sdm/perjadin", h.Protect(http.HandlerFunc(sd.CreatePerjadin)))
	mux.Handle("PUT /api/sdm/perjadin/{kode}/keputusan", h.Protect(http.HandlerFunc(sd.PutusPerjadin)))
	mux.Handle("POST /api/sdm/perjadin/{kode}/bukti", h.Protect(http.HandlerFunc(sd.UploadBukti)))
	mux.Handle("GET /api/sdm/perjadin/{kode}/bukti/{id}", h.Protect(http.HandlerFunc(sd.Bukti)))
	mux.Handle("GET /api/sdm/perjadin/{kode}/bukti.zip", h.Protect(http.HandlerFunc(sd.BuktiZip)))

	// SDM › Sarana Prasarana (barang, unit fisik, dan QR tiap unit).
	sr := sarana.NewHandler(sarStore, os.Getenv("PUBLIC_URL"))
	mux.Handle("GET /api/sarana/barang", h.Protect(http.HandlerFunc(sr.ListBarang)))
	mux.Handle("POST /api/sarana/barang", h.Protect(http.HandlerFunc(sr.CreateBarang)))
	mux.Handle("PUT /api/sarana/barang/{kode}", h.Protect(http.HandlerFunc(sr.UpdateBarang)))
	mux.Handle("DELETE /api/sarana/barang/{kode}", h.Protect(http.HandlerFunc(sr.DeleteBarang)))
	mux.Handle("GET /api/sarana/barang/{kode}/unit", h.Protect(http.HandlerFunc(sr.ListUnit)))
	mux.Handle("POST /api/sarana/barang/{kode}/unit", h.Protect(http.HandlerFunc(sr.AddUnit)))
	mux.Handle("GET /api/sarana/unit/{kode}", h.Protect(http.HandlerFunc(sr.GetUnit)))
	mux.Handle("PUT /api/sarana/unit/{kode}", h.Protect(http.HandlerFunc(sr.UpdateUnit)))
	mux.Handle("DELETE /api/sarana/unit/{kode}", h.Protect(http.HandlerFunc(sr.DeleteUnit)))
	mux.Handle("GET /api/sarana/unit/{kode}/qr", h.Protect(http.HandlerFunc(sr.QR)))
	mux.Handle("GET /api/sarana/unit/{kode}/foto", h.Protect(http.HandlerFunc(sr.GetFoto)))
	mux.Handle("PUT /api/sarana/unit/{kode}/foto", h.Protect(http.HandlerFunc(sr.SetFoto)))
	mux.Handle("DELETE /api/sarana/unit/{kode}/foto", h.Protect(http.HandlerFunc(sr.DeleteFoto)))

	// Pelayanan › Simulasi Pinjaman.
	sh := simulasi.NewHandler(store)
	mux.Handle("GET /api/simulasi/bank", h.Protect(http.HandlerFunc(sh.Banks)))
	mux.Handle("POST /api/simulasi/hitung", h.Protect(http.HandlerFunc(sh.Hitung)))
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	// Sajikan hasil build React (frontend/dist) bila ada; rute SPA diarahkan ke index.html.
	dist := getenv("STATIC_DIR", "../frontend/dist")
	if st, err := os.Stat(dist); err == nil && st.IsDir() {
		fs := http.FileServer(http.Dir(dist))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				http.NotFound(w, r)
				return
			}
			p := filepath.Join(dist, filepath.Clean(r.URL.Path))
			if _, err := os.Stat(p); err != nil || r.URL.Path == "/" {
				http.ServeFile(w, r, filepath.Join(dist, "index.html"))
				return
			}
			fs.ServeHTTP(w, r)
		})
		log.Printf("Menyajikan frontend dari %s", dist)
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           auth.CORS(auth.SecurityHeaders(mux), strings.Split(os.Getenv("CORS_ORIGIN"), ",")),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("Server berjalan di %s", addr)
	log.Fatal(srv.ListenAndServe())
}
