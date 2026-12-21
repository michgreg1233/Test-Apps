import { useEffect, useMemo, useState } from 'react'
import { api } from '../api'
import CatatanModal from '../components/CatatanModal'
import DataTable from '../components/DataTable'
import RiwayatModal from '../components/RiwayatModal'
import Modal from '../components/Modal'
import { formatCell } from '../format.jsx'
import { gayaTombolSekunder } from '../gayaUi'

// Tombol aksi dibuat sejajar dalam satu baris, rata kanan, dengan lebar sama.
const gayaAksi = { display: 'flex', gap: '6px', justifyContent: 'flex-end', flexWrap: 'nowrap' }
const gayaTombolAksi = { ...gayaTombolSekunder, minWidth: '7.5rem', whiteSpace: 'nowrap' }

// Kolom waktu dan Lama Antrian: nilai tetap angka (bisa diurutkan), tampil dengan "jam"; "–" bila 0.
const tampilJam = (v) => (typeof v === 'number' && v > 0 ? `${v} jam` : '–')
// Operasional › Daftar Komite (Mich, 2026-12-19).
// Tabel mengikuti Daftar Verifikasi, dengan tombol aksi Periksa (Extract PDF dihapus, Mich 2026-12-21).
// Data masuk ke sini setelah verifikator menekan Setujui.
// Revisi: pengajuan kembali ke verifikator yang mengambilnya. Catatan wajib.
// Tolak: pengajuan keluar dari Daftar Komite dan masuk Pending Verifikasi. Catatan wajib.
// Setujui: pengajuan menjadi Disetujui (status Komite), catatan wajib. Butuh izin per user "komite-setujui".

// Kolom sama dengan tabel Daftar Verifikasi, ditambah Status Komite.
const KOLOM = [
  { key: 'nopen', label: 'Nopen' },
  { key: 'nama_ktp', label: 'Nama Debitur' },
  { key: 'unit_pelayanan', label: 'Unit Pelayanan' },
  { key: 'bank', label: 'Sumber Dana' },
  { key: 'tenor', label: 'Tenor' },
  { key: 'plafon', label: 'Plafon', type: 'rupiah' },
  { key: 'produk_dipakai', label: 'Produk' },
  { key: 'jenis_pinjaman', label: 'Jenis Pinjaman' },
  { key: 'status_task', label: 'Status Task' },
  { key: 'status_slik', label: 'Status Slik' },
  { key: 'nama_verifikator', label: 'Nama Verifikator' },
  { key: 'lama_antrian', label: 'Lama Antrian', type: 'number', render: tampilJam },
  { key: 'time_bisnis', label: 'Time Bisnis', type: 'number', render: tampilJam },
  { key: 'time_bank', label: 'Time Bank', type: 'number', render: tampilJam },
  { key: 'time_ops', label: 'Time Ops', type: 'number', render: tampilJam },
  { key: 'status_pengajuan_dana', label: 'Status Pengajuan Dana' },
]

// Ringkasan pengajuan di popup Periksa (hanya dibaca).
const RINGKASAN = [
  { key: 'nopen', label: 'Nopen' },
  { key: 'nama_ktp', label: 'Nama Debitur' },
  { key: 'unit_pelayanan', label: 'Unit Pelayanan' },
  { key: 'bank', label: 'Sumber Dana' },
  { key: 'tenor', label: 'Tenor' },
  { key: 'plafon', label: 'Plafon', type: 'rupiah' },
  { key: 'produk_dipakai', label: 'Produk' },
  { key: 'jenis_pinjaman', label: 'Jenis Pinjaman' },
  { key: 'status_slik', label: 'Status Slik' },
]

// Popup Periksa Komite: ringkasan, tombol Revisi dan Tolak aktif (keduanya meminta catatan), Setujui nonaktif.
function PeriksaModal({ row, onClose, onSelesai }) {
  const [catatanAksi, setCatatanAksi] = useState('') // 'revisi' | 'tolak' | 'setujui' | '' (popup catatan terbuka)
  const [riwayatBuka, setRiwayatBuka] = useState(false) // popup Riwayat tahap terbuka

  // Revisi, Tolak, dan Setujui dengan catatan wajib. Galat dilempar ke popup catatan agar ditampilkan di sana.
  const jalankan = async (aksi, catatan) => {
    const kirim = aksi === 'setujui' ? api.setujuiKomite : aksi === 'revisi' ? api.revisiKomite : api.tolakKomite
    await kirim(row.kode, catatan)
    onSelesai()
    return true
  }
  const LABEL = { setujui: 'Setujui', revisi: 'Revisi', tolak: 'Tolak' }
  const TOMBOL = { setujui: 'Setujui pengajuan', revisi: 'Kirim revisi', tolak: 'Tolak pengajuan' }

  return (
    <>
      <Modal title={`Periksa ${row.nopen || row.kode}`} onClose={onClose}>
        <dl style={{ display: 'grid', gridTemplateColumns: 'minmax(0, 11rem) minmax(0, 1fr)', gap: '4px 12px', margin: '0 0 16px' }}>
          {RINGKASAN.map((k) => (
            <div key={k.key} style={{ display: 'contents' }}>
              <dt className="muted">{k.label}</dt>
              <dd style={{ margin: 0, overflowWrap: 'anywhere' }}>{formatCell(row[k.key], k.type) || '–'}</dd>
            </div>
          ))}
        </dl>
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '8px', flexWrap: 'wrap' }}>
          <button type="button" className="btn-revisi" onClick={() => setCatatanAksi('revisi')}>Revisi</button>
          <button type="button" className="btn-setujui" onClick={() => setCatatanAksi('setujui')}>Setujui</button>
          <button type="button" className="btn-tolak" onClick={() => setCatatanAksi('tolak')}>Tolak</button>
          <button type="button" style={gayaTombolSekunder} onClick={() => setRiwayatBuka(true)}>Riwayat</button>
          <button type="button" style={gayaTombolSekunder} onClick={onClose}>Batal</button>
        </div>
      </Modal>
      {riwayatBuka && (
        <RiwayatModal kode={row.kode} judul={`Riwayat ${row.nopen || row.kode}`} onClose={() => setRiwayatBuka(false)} />
      )}
      {catatanAksi && (
        <CatatanModal
          judul={`${LABEL[catatanAksi]} pengajuan ${row.nopen || row.kode}`}
          aksi={LABEL[catatanAksi]}
          tombol={TOMBOL[catatanAksi]}
          onKirim={(c) => jalankan(catatanAksi, c)}
          onClose={() => setCatatanAksi('')}
        />
      )}
    </>
  )
}

export default function DaftarKomitePage({ menu, sub }) {
  const [rows, setRows] = useState([])
  const [namaVerifikator, setNamaVerifikator] = useState({}) // "1" | "2" | "3" → nama pemegang tabel verifikator
  const [galat, setGalat] = useState('')
  const [periksa, setPeriksa] = useState(null)
  const [muat, setMuat] = useState(0) // naik setiap daftar perlu dimuat ulang
  // Nama Verifikator: nama pemegang tabel verifikator tempat pengajuan diambil (kolom "verifikator" = 1, 2, atau 3).
  const tampilRows = useMemo(
    // Nama yang tersimpan saat Periksa dipakai dulu. Data lama (belum tersimpan) memakai nama pemegang saat ini.
    () => rows.map((r) => ({ ...r, nama_verifikator: r.verifikator_nama || namaVerifikator[r.verifikator] || '–' })),
    [rows, namaVerifikator],
  )

  useEffect(() => {
    let batal = false
    api.verifikasi()
      .then((d) => { if (!batal) { setRows(d.komite ?? []); setNamaVerifikator(d.nama_verifikator ?? {}); setGalat('') } })
      .catch((e) => { if (!batal) setGalat(e.message) })
    return () => { batal = true }
  }, [muat])

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <h2>{sub.label}</h2>
      {galat && <p className="error-text" role="alert">{galat}</p>}
      <DataTable
        columns={KOLOM}
        rows={tampilRows}
        actions={(row) => (
          <div style={gayaAksi}>
            <button type="button" style={gayaTombolAksi} onClick={() => setPeriksa(row)} aria-label={`Periksa ${row.nopen}`}>
              Periksa
            </button>
          </div>
        )}
      />
      {periksa && (
        <PeriksaModal
          row={periksa}
          onClose={() => setPeriksa(null)}
          onSelesai={() => { setPeriksa(null); setMuat((n) => n + 1) }}
        />
      )}
    </section>
  )
}
