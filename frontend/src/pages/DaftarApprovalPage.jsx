import { useEffect, useState } from 'react'
import { api } from '../api'
import CatatanModal from '../components/CatatanModal'
import DataTable from '../components/DataTable'
import RiwayatModal from '../components/RiwayatModal'
import { PeriksaModal } from './DaftarVerifikasiPage'
import { gayaTombolSekunder } from '../gayaUi'
import { cetakMemo } from '../components/CetakMemo'

// Bank > Daftar Approval (Mich, 2026-12-21): pengajuan yang slik.pdf-nya sudah ada dan sudah disetujui Komite.
// Data dari GET /api/approval. Periksa membuka popup seperti Daftar Verifikasi, dengan Setujui dan Tolak (catatan wajib).
//   Setujui: pindah ke Operasional > Checker Akad (Status Task "Menunggu Checker Akad").
//   Tolak:   pindah ke Bank > Approval Ditolak.
// Keduanya dicatat ke Riwayat pengajuan.

const KOLOM = [
  { key: 'nopen', label: 'Nopen' },
  { key: 'nama_ktp', label: 'Nama Debitur' },
  { key: 'bank', label: 'Sumber Dana' },
  { key: 'plafon', label: 'Plafon', type: 'rupiah' },
  { key: 'produk_dipakai', label: 'Produk' },
]

const gayaAksi = { display: 'flex', gap: '6px', justifyContent: 'flex-end', flexWrap: 'nowrap' }
const gayaTombolAksi = { ...gayaTombolSekunder, minWidth: '7.5rem', whiteSpace: 'nowrap' }
const KETERANGAN = 'Keputusan bank. Setujui pindah ke Checker Akad, Tolak pindah ke Approval Ditolak. Keduanya wajib catatan.'

export default function DaftarApprovalPage({ menu, sub }) {
  const [rows, setRows] = useState(null)
  const [galat, setGalat] = useState('')
  const [muat, setMuat] = useState(0) // naik setiap daftar perlu dimuat ulang
  const [periksa, setPeriksa] = useState(null) // baris yang sedang diperiksa
  const [aksi, setAksi] = useState('') // 'setujui' | 'tolak' | '' (popup catatan terbuka)
  const [riwayat, setRiwayat] = useState(null) // baris yang riwayatnya dibuka

  useEffect(() => {
    let batal = false
    api.approval()
      .then((d) => { if (!batal) { setRows(d.rows ?? []); setGalat('') } })
      .catch((e) => { if (!batal) setGalat(e.message) })
    return () => { batal = true }
  }, [muat])

  // Setujui atau Tolak dengan catatan wajib. Galat dilempar ke popup catatan agar ditampilkan di sana.
  const kirim = async (row, catatan) => {
    await (aksi === 'setujui' ? api.setujuiApproval : api.tolakApproval)(row.kode, catatan)
    setAksi('')
    setPeriksa(null)
    setMuat((n) => n + 1)
    return true
  }

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <h2>{sub.label}</h2>
      {galat && <p className="error-text" role="alert">{galat}</p>}
      <DataTable
        columns={KOLOM}
        rows={rows ?? []}
        actions={(row) => (
          <div style={gayaAksi}>
            <button type="button" style={gayaTombolAksi} onClick={() => setPeriksa(row)} aria-label={`Periksa ${row.nopen}`}>
              Periksa
            </button>
            <button type="button" style={gayaTombolAksi} onClick={() => setRiwayat(row)} aria-label={`Riwayat ${row.nopen}`}>
              Riwayat
            </button>
            <button type="button" style={gayaTombolAksi} onClick={() => cetakMemo(row)} aria-label={`Cetak MAUK ${row.nopen}`}>
              Cetak MAUK
            </button>
          </div>
        )}
      />
      {periksa && (
        <PeriksaModal
          row={periksa}
          bisaSetujui
          keterangan={KETERANGAN}
          onAksi={(tipe) => (tipe === 'riwayat' ? setRiwayat(periksa) : setAksi(tipe))}
          onClose={() => setPeriksa(null)}
        />
      )}
      {riwayat && (
        <RiwayatModal
          kode={riwayat.kode}
          judul={`Riwayat ${riwayat.nopen || riwayat.kode}`}
          onClose={() => setRiwayat(null)}
        />
      )}
      {periksa && aksi && (
        <CatatanModal
          judul={`${aksi === 'setujui' ? 'Setujui' : 'Tolak'} pengajuan ${periksa.nopen || periksa.kode}`}
          aksi={aksi === 'setujui' ? 'Setujui' : 'Tolak'}
          tombol={aksi === 'setujui' ? 'Setujui pengajuan' : 'Tolak pengajuan'}
          onKirim={(c) => kirim(periksa, c)}
          onClose={() => setAksi('')}
        />
      )}
    </section>
  )
}
