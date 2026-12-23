import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api'
import { useAuth } from '../AuthContext'
import { canView } from '../access'
import { MENU, pathOf } from '../menu'
import CatatanModal from '../components/CatatanModal'
import DataTable from '../components/DataTable'
import RiwayatModal from '../components/RiwayatModal'
import HasilTabel from '../components/HasilTabel'
import Modal from '../components/Modal'
import { formatTanggal } from '../format.jsx'
import { hasilDariPengajuan } from '../simSnapshot'
import { formatKoordinat, petaUrl } from '../koordinat'
import { gayaTab, gayaTombolSekunder } from '../gayaUi'
import { BERKAS, SECTIONS } from '../formPengajuan'
import { cetakFormKtp } from '../components/CetakKtp'

// Semua berkas pengajuan di pratinjau kanan, sama dengan popup Lengkapi (Daftar Pengajuan).
const BERKAS_SEMUA = [...BERKAS, { kunci: 'hasil_slik', label: 'Berkas Hasil SLIK', format: 'PDF' }]

// Tombol aksi dibuat sejajar dalam satu baris, rata kanan, dengan lebar sama.
const gayaAksi = { display: 'flex', gap: '6px', justifyContent: 'flex-end', flexWrap: 'nowrap' }
const gayaTombolAksi = { ...gayaTombolSekunder, minWidth: '7.5rem', whiteSpace: 'nowrap' }

// Kolom waktu dan Lama Antrian: nilai tetap angka (bisa diurutkan), tampil dengan "jam"; "–" bila 0.
const tampilJam = (v) => (typeof v === 'number' && v > 0 ? `${v} jam` : '–')
// Operasional › Daftar Verifikasi (Mich, 2026-12-19).
// Pengajuan baru tampil di antrian. Periksa di antrian memindahkannya otomatis ke tabel Verifikator sesuai user yang login
// (Verifikator 1, 2, atau 3), lalu pengajuan hilang dari antrian. Periksa di tabel Verifikator hanya membuka popup.
// Setujui di tabel Verifikator memasukkan pengajuan ke Daftar Komite.
// Judul tiap tabel memakai nama pemegang role Staff Verifikator.
// Tombol Extract PDF membuka Form Verifikasi Kesesuaian KTP vs Dukcapil (lihat components/CetakKtp.js).

const TAHAP = ['1', '2', '3']

// Kolom yang sama untuk antrian dan tiap tabel Verifikator.
// Layar HP (lebar sampai 768px): iframe PDF sering diunduh, jadi tampilkan tombol Buka berkas.
const pratinjauHp = () => typeof window !== 'undefined' && window.matchMedia('(max-width: 768px)').matches

const KOLOM = [
  { key: 'nopen', label: 'Nopen' },
  { key: 'nama_ktp', label: 'Nama Debitur' },
  { key: 'unit_pelayanan', label: 'Cabang' },
  { key: 'bank', label: 'Sumber Dana' },
  { key: 'tenor', label: 'Tenor' },
  { key: 'plafon', label: 'Plafon', type: 'rupiah' },
  { key: 'produk_dipakai', label: 'Produk' },
  { key: 'jenis_pinjaman', label: 'Jenis Pinjaman' },
  { key: 'status_pembiayaan', label: 'Status Pembiayaan' },
  { key: 'status_task', label: 'Status Task' },
  { key: 'status_slik', label: 'Status Slik' },
  { key: 'lama_antrian', label: 'Lama Antrian', type: 'number', render: tampilJam },
  { key: 'time_bisnis', label: 'Time Bisnis', type: 'number', render: tampilJam },
  { key: 'time_bank', label: 'Time Bank', type: 'number', render: tampilJam },
  { key: 'time_ops', label: 'Time Ops', type: 'number', render: tampilJam },
  { key: 'status_pengajuan_dana', label: 'Status Pengajuan Dana' },
]

// Tab dan section di popup Periksa: sama dengan Daftar SLIK, tanpa tab Hasil Keputusan.
const TAB = [
  { key: 'pensiun', label: 'Data Pensiun', judul: ['Data Pensiun', 'Data Diri Pensiun', 'Data Pasangan Pensiun', 'Data Keluarga'] },
  { key: 'pinjaman', label: 'Data Pinjaman', judul: ['Data Pinjaman', 'Data Pelayanan'] },
]

// Halaman Simulasi Pinjaman yang sudah ada, dipakai untuk simulasi ulang.
const SIMULASI = {
  menu: MENU.find((m) => m.key === 'pelayanan'),
  sub: MENU.find((m) => m.key === 'pelayanan')?.submenus.find((s) => s.key === 'simulasi-pinjaman'),
}

// Nilai untuk tampilan baca saja: kosong jadi "–", tanggal diformat dd-mm-yyyy.
function nilaiTampil(f, v) {
  if (v === undefined || v === null || v === '') return '–'
  if (f.type === 'date') return formatTanggal(v)
  return String(v)
}

// Satu section sebagai daftar label-nilai, hanya dibaca.
function LihatSection({ section, data }) {
  // Peta di bawah Koordinat, hanya bila koordinatnya valid.
  const peta = section.fields.some((f) => f.key === 'koordinat') ? petaUrl(data.koordinat) : ''
  return (
    <section style={{ display: 'flex', flexDirection: 'column', gap: '6px' }}>
      <h3 style={{ fontSize: '.95rem', margin: '6px 0' }}>{section.judul}</h3>
      <dl style={{ display: 'grid', gridTemplateColumns: 'minmax(0, 11rem) minmax(0, 1fr)', gap: '4px 12px', margin: 0 }}>
        {section.fields.map((f) => (
          <div key={f.key} style={{ display: 'contents' }}>
            <dt className="muted">{f.label}</dt>
            <dd style={{ margin: 0, overflowWrap: 'anywhere' }}>{nilaiTampil(f, data[f.readonly || f.key])}</dd>
          </div>
        ))}
      </dl>
      {!peta && section.fields.some((f) => f.key === 'koordinat') && (
        <small className="muted">Koordinat belum diisi</small>
      )}
      {peta && (
        <iframe title="Peta koordinat" src={peta} style={{ width: '100%', height: '240px', border: 0, borderRadius: 'var(--radius)' }} />
      )}
    </section>
  )
}

// Popup Periksa: dua kolom seperti Daftar SLIK. Kiri dua tab (hanya dibaca), kanan pratinjau berkas SLIK.
// Tidak ada tab keputusan; Setujui ada di tombol baris tabel Verifikator.
// bisaRevisi: tombol Revisi (dipakai Daftar Komite; Daftar Verifikasi tidak punya Revisi).
export function PeriksaModal({ row, nama, baru, bisaSetujui, bisaRevisi, sibuk, onAksi, onClose, keterangan }) {
  const { user } = useAuth()
  const [tab, setTab] = useState('pinjaman')
  // Data lengkap pengajuan, untuk tab yang hanya dibaca. null = memuat.
  const [lengkap, setLengkap] = useState(null)
  // Pratinjau kanan: semua berkas pengajuan. Berkas yang sudah diunggah bisa dipilih lewat tombol di atas pratinjau.
  const [berkas, setBerkas] = useState({}) // kunci berkas → { ada, ukuran }
  const [jenisPilih, setJenisPilih] = useState('') // berkas yang dipilih; kosong = berkas pertama yang ada
  const [pratinjau, setPratinjau] = useState({ jenis: '', url: '', galat: '' }) // berkas yang sudah diunduh untuk pratinjau
  const bisaSimulasi = SIMULASI.sub && canView(user, SIMULASI.menu, SIMULASI.sub)
  const judulPopup = [row.nopen, row.nama_ktp].filter(Boolean).join(' - ') || row.kode

  useEffect(() => {
    let batal = false
    api.master('pengajuan')
      .then((d) => {
        if (batal) return
        const r = d.rows.find((x) => x.kode === row.kode)
        setLengkap(r ? { ...r, koordinat: formatKoordinat(r.latitude, r.longitude), unit_pelayanan: r.unit_pelayanan_nama || r.unit_pelayanan } : {}) // tampil nama unit
      })
      .catch(() => { if (!batal) setLengkap({}) })
    return () => { batal = true }
  }, [row.kode])

  useEffect(() => {
    let batal = false
    api.berkasPengajuan(row.kode)
      .then((d) => { if (!batal) setBerkas(d || {}) })
      .catch(() => { if (!batal) setBerkas({}) })
    return () => { batal = true }
  }, [row.kode])

  // Berkas yang sudah diunggah, dan berkas yang dipratinjau (pilihan pengguna, bila tidak ada berkas pertama).
  const adaList = BERKAS_SEMUA.filter((b) => berkas[b.kunci]?.ada)
  const jenisPreview = adaList.some((b) => b.kunci === jenisPilih) ? jenisPilih : adaList[0]?.kunci || ''

  useEffect(() => {
    if (!jenisPreview) return
    let batal = false
    let url = ''
    const jenis = jenisPreview
    api.unduhBerkas(row.kode, jenis)
      .then((blob) => {
        if (batal) return
        url = URL.createObjectURL(blob)
        setPratinjau({ jenis, url, galat: '' })
      })
      .catch((e) => {
        if (!batal) setPratinjau({ jenis, url: '', galat: e.message })
      })
    return () => {
      batal = true
      if (url) URL.revokeObjectURL(url)
    }
  }, [row.kode, jenisPreview])

  const sectionDi = (judul) => SECTIONS.filter((s) => judul.includes(s.judul))
  const hasilSim = lengkap ? hasilDariPengajuan(lengkap) : null
  const previewAda = pratinjau.jenis === jenisPreview ? pratinjau.url : ''
  const previewGalat = pratinjau.jenis === jenisPreview ? pratinjau.galat : ''
  const infoPreview = !jenisPreview ? 'Belum ada berkas yang diunggah' : previewGalat || 'Memuat…'
  const videoPreview = BERKAS_SEMUA.find((b) => b.kunci === jenisPreview)?.format === 'MP4'

  return (
    <Modal title={`Periksa ${judulPopup}`} onClose={onClose} wide kelas="modal-lengkapi">
      <div className="form-dua-kolom">
        <div className="form-grid kolom-kiri">
          <p className="muted" style={{ margin: 0 }}>
            {keterangan ?? `${baru ? 'Dipindahkan ke tabel' : 'Ada di tabel'} ${nama}.`}
          </p>
          <div role="tablist" aria-label="Bagian Periksa verifikasi" style={{ display: 'flex', gap: '6px', flexWrap: 'wrap', paddingBottom: '12px', borderBottom: '1px solid var(--border)' }}>
            {TAB.map((t) => (
              <button key={t.key} type="button" role="tab" aria-selected={tab === t.key} onClick={() => setTab(t.key)} style={gayaTab(tab === t.key)}>
                {t.label}
              </button>
            ))}
          </div>

          {tab === 'pensiun' && (
            lengkap === null
              ? <p className="muted">Memuat…</p>
              : sectionDi(TAB[0].judul).map((s) => <LihatSection key={s.judul} section={s} data={lengkap} />)
          )}

          {tab === 'pinjaman' && (
            lengkap === null
              ? <p className="muted">Memuat…</p>
              : (
                <>
                  {hasilSim ? (
                    <div className="card">
                      <div className="hasil-judul">Hasil Simulasi (tidak dapat diubah)</div>
                      <HasilTabel hasil={hasilSim} ringkas />
                    </div>
                  ) : <div className="card muted">Tidak ada data simulasi</div>}
                  {sectionDi(TAB[1].judul).map((s) => <LihatSection key={s.judul} section={s} data={lengkap} />)}
                  {bisaSimulasi && (
                    <div>
                      <Link to={pathOf(SIMULASI.menu, SIMULASI.sub)} style={gayaTombolSekunder}>Simulasi Ulang</Link>
                    </div>
                  )}
                </>
              )
          )}
        </div>

        <div className="pratinjau-berkas">
          <div className="muted" style={{ padding: '8px 12px', borderBottom: '1px solid var(--border)', fontSize: '.85rem' }}>
            <div role="group" aria-label="Pilih berkas untuk pratinjau" style={{ display: 'flex', gap: '6px', flexWrap: 'wrap' }}>
              {adaList.length === 0 && <span className="muted">Belum ada berkas yang diunggah</span>}
              {adaList.map((b) => (
                <button key={b.kunci} type="button" aria-pressed={jenisPreview === b.kunci} onClick={() => setJenisPilih(b.kunci)} style={gayaTab(jenisPreview === b.kunci)}>
                  {b.label}
                </button>
              ))}
            </div>
          </div>
          {previewAda ? (
            videoPreview
              ? <video controls src={previewAda} title="Pratinjau video" />
              : pratinjauHp()
                ? <div className="pratinjau-kosong"><button type="button" className="btn-primary" onClick={() => window.open(previewAda, '_blank', 'noopener')}>Buka berkas</button></div>
                : <iframe title="Pratinjau berkas" src={previewAda} />
          ) : (
            <div className="pratinjau-kosong"><span className="muted">{infoPreview}</span></div>
          )}
          {/* Footer di bawah pratinjau, rata kanan: Setujui, Tolak, Batal. Setujui dan Tolak meminta catatan dulu. */}
          <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '8px', padding: '10px 12px', borderTop: '1px solid var(--border)' }}>
            {bisaRevisi && (
              <button type="button" className="btn-revisi" onClick={() => onAksi('revisi')} disabled={sibuk === row.kode}>Revisi</button>
            )}
            {bisaSetujui && (
              <button
                type="button"
                className="btn-setujui"
                onClick={() => onAksi('setujui')}
                disabled={sibuk === row.kode}
              >
                {sibuk === row.kode ? 'Menyetujui...' : 'Setujui'}
              </button>
            )}
            {bisaSetujui && (
              <button type="button" className="btn-tolak" onClick={() => onAksi('tolak')} disabled={sibuk === row.kode}>Tolak</button>
            )}
            <button type="button" style={gayaTombolSekunder} onClick={() => onAksi('riwayat')}>Riwayat</button>
            <button type="button" style={gayaTombolSekunder} onClick={onClose}>Batal</button>
          </div>
        </div>
      </div>
    </Modal>
  )
}

// Tombol aksi tiap baris: Periksa dan Extract PDF. Setujui ada di footer popup Periksa.
function TombolAksi({ row, sibuk, onPeriksa }) {
  return (
    <div style={gayaAksi}>
      {onPeriksa && (
        <button
          type="button"
          style={gayaTombolSekunder}
          onClick={() => onPeriksa(row)}
          disabled={sibuk === row.kode}
          aria-label={`Periksa ${row.nopen}`}
        >
          Periksa
        </button>
      )}
      <button type="button" style={gayaTombolAksi} onClick={() => cetakFormKtp(row)} aria-label={`Ceklist KTP ${row.nopen}`}>
        Ceklist KTP
      </button>
    </div>
  )
}

export default function DaftarVerifikasiPage({ menu, sub }) {
  const [data, setData] = useState(null) // { antrian, '1', '2', '3', komite, nama_verifikator }
  const [galat, setGalat] = useState('')
  const [periksa, setPeriksa] = useState(null) // { row, tahap, baru, dariVerifikator }
  const [sibuk, setSibuk] = useState('') // kode pengajuan yang sedang dipindahkan
  const [muat, setMuat] = useState(0) // naik setiap daftar perlu dimuat ulang
  const [catatanAksi, setCatatanAksi] = useState('') // 'setujui' atau 'tolak' bila popup catatan terbuka
  const [riwayatBuka, setRiwayatBuka] = useState(false) // popup Riwayat tahap terbuka

  useEffect(() => {
    let batal = false
    api.verifikasi()
      .then((d) => {
        if (!batal) {
          setData(d)
          setGalat('')
        }
      })
      .catch((e) => { if (!batal) setGalat(e.message) })
    return () => { batal = true }
  }, [muat])

  // Muat ulang otomatis tiap 1 menit, supaya Lama Antrian di tiap tabel terus bertambah.
  useEffect(() => {
    const jeda = setInterval(() => setMuat((n) => n + 1), 60000)
    return () => clearInterval(jeda)
  }, [])

  // Periksa di antrian: pengajuan pindah ke tabel verifikator user yang login, lalu popup dibuka.
  const periksaAntrian = async (row) => {
    setGalat('')
    setSibuk(row.kode)
    try {
      const hasil = await api.periksaVerifikasi(row.kode)
      setPeriksa({ row, tahap: hasil.verifikator, baru: true, dariVerifikator: true })
      setMuat((n) => n + 1)
    } catch (e) {
      setGalat(e.message)
    } finally {
      setSibuk('')
    }
  }

  // Periksa di tabel Verifikator: hanya membuka popup (Setujui ada di tombol baris), data tidak berpindah.
  const periksaVerifikator = (tahap) => (row) => setPeriksa({ row, tahap, baru: false, dariVerifikator: true })

  // Setujui dari footer popup Periksa (dengan catatan wajib): pengajuan masuk Daftar Komite. Bernilai true bila berhasil.
  const setujuiBaris = async (row, catatan) => {
    setGalat('')
    setSibuk(row.kode)
    try {
      await api.setujuiVerifikasi(row.kode, catatan)
      setMuat((n) => n + 1)
      setPeriksa(null)
      setCatatanAksi('')
      return true
    } finally {
      setSibuk('')
    }
  }

  // Tolak dari footer popup Periksa (dengan catatan wajib): pengajuan masuk Pending Verifikasi.
  const tolakBaris = async (row, catatan) => {
    setGalat('')
    setSibuk(row.kode)
    try {
      await api.tolakVerifikasi(row.kode, catatan)
      setMuat((n) => n + 1)
      setPeriksa(null)
      setCatatanAksi('')
      return true
    } finally {
      setSibuk('')
    }
  }

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <h2>{sub.label}</h2>
      {galat && <p className="error-text" role="alert">{galat}</p>}

      <h3>Antrian</h3>
      <DataTable
        columns={KOLOM}
        rows={data?.antrian ?? []}
        actions={(row) => <TombolAksi row={row} sibuk={sibuk} onPeriksa={periksaAntrian} />}
      />

      {TAHAP.map((t) => (
        <section key={t}>
          <h3>{data?.nama_verifikator?.[t] || `Verifikator ${t} (belum ada pemegang role Staff Verifikator)`}</h3>
          <DataTable
            columns={KOLOM}
            rows={data?.[t] ?? []}
            actions={(row) => {
              const boleh = data?.bisa_semua || data?.saya_verifikator === t
              return <TombolAksi row={row} sibuk={sibuk} onPeriksa={boleh ? periksaVerifikator(t) : null} />
            }}
          />
        </section>
      ))}

      {periksa && (
        <PeriksaModal
          row={periksa.row}
          baru={periksa.baru}
          nama={data?.nama_verifikator?.[periksa.tahap] || `Verifikator ${periksa.tahap}`}
          bisaSetujui={Boolean(data?.bisa_semua || data?.saya_verifikator === periksa.tahap)}
          sibuk={sibuk}
          onAksi={(tipe) => (tipe === 'riwayat' ? setRiwayatBuka(true) : setCatatanAksi(tipe))}
          onClose={() => setPeriksa(null)}
        />
      )}
      {periksa && riwayatBuka && (
        <RiwayatModal
          kode={periksa.row.kode}
          judul={`Riwayat ${periksa.row.nopen || periksa.row.kode}`}
          onClose={() => setRiwayatBuka(false)}
        />
      )}
      {periksa && catatanAksi && (
        <CatatanModal
          judul={`${catatanAksi === 'setujui' ? 'Setujui' : 'Tolak'} pengajuan ${periksa.row.nopen || periksa.row.kode}`}
          aksi={catatanAksi === 'setujui' ? 'Setujui' : 'Tolak'}
          tombol={catatanAksi === 'setujui' ? 'Setujui pengajuan' : 'Tolak pengajuan'}
          onKirim={(c) => (catatanAksi === 'setujui' ? setujuiBaris(periksa.row, c) : tolakBaris(periksa.row, c))}
          onClose={() => setCatatanAksi('')}
        />
      )}
    </section>
  )
}
