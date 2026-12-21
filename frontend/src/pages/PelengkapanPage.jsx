import { useEffect, useState } from 'react'
import { api } from '../api'
import CatatanModal from '../components/CatatanModal'
import DataTable from '../components/DataTable'
import FormPengajuanIsi from '../components/FormPengajuanIsi'
import Modal from '../components/Modal'
import { gayaTombolSekunder } from '../gayaUi'

// Pelayanan › Pelengkapan Data / Berkas (Mich, 2026-12-19).
// Pengajuan parkir di sini sampai Approve. Approve sekali langsung mengirim pengajuan
// ke Daftar SLIK dan Daftar Verifikasi, dan menghentikan waktu Bisnis.

const KOLOM = [
  { key: 'nopen', label: 'Nopen' },
  { key: 'nama_ktp', label: 'Nama Debitur' },
  { key: 'unit_pelayanan', label: 'Unit Pelayanan' },
  { key: 'bank', label: 'Sumber Dana' },
  { key: 'tenor', label: 'Tenor' },
  { key: 'plafon', label: 'Plafon', type: 'rupiah' },
  { key: 'produk_dipakai', label: 'Produk' },
  { key: 'jenis_pinjaman', label: 'Jenis Pinjaman' },
  { key: 'lama_antrian', label: 'Lama Antrian (jam)', type: 'number' },
  { key: 'time_bisnis', label: 'Time Bisnis (jam)', type: 'number' },
]

export default function PelengkapanPage({ menu, sub }) {
  const [rows, setRows] = useState(null)
  const [galat, setGalat] = useState('')
  const [sibuk, setSibuk] = useState('') // kode pengajuan yang sedang di-Approve
  const [muat, setMuat] = useState(0)
  const [approveRow, setApproveRow] = useState(null) // pengajuan yang menunggu catatan Approve
  const [cekRow, setCekRow] = useState(null) // pengajuan yang dibuka di popup Cek (seperti popup Lengkapi)

  useEffect(() => {
    let batal = false
    api.pelengkapan()
      .then((d) => { if (!batal) { setRows(d.pelengkapan ?? []); setGalat('') } })
      .catch((e) => { if (!batal) setGalat(e.message) })
    return () => { batal = true }
  }, [muat])

  // Approve dengan catatan wajib (Mich, 2026-12-21). Galat dilempar ke popup catatan.
  const approve = async (row, catatan) => {
    setGalat('')
    setSibuk(row.kode)
    try {
      await api.approvePelengkapan(row.kode, catatan)
      setMuat((n) => n + 1)
      setApproveRow(null)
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
      <DataTable
        columns={KOLOM}
        rows={rows ?? []}
        actions={(row) => (
          <div style={{ display: 'flex', gap: '6px', justifyContent: 'flex-end', flexWrap: 'nowrap' }}>
            <button type="button" style={gayaTombolSekunder} onClick={() => setCekRow(row)} aria-label={`Cek ${row.nopen}`}>
              Cek
            </button>
            <button
              type="button"
              style={gayaTombolSekunder}
              onClick={() => setApproveRow(row)}
              disabled={sibuk === row.kode}
              aria-label={`Approve ${row.nopen}`}
            >
              {sibuk === row.kode ? 'Memproses...' : 'Approve'}
            </button>
          </div>
        )}
      />
      {cekRow && (
        <Modal title={[cekRow.nopen, cekRow.nama_pensiunan].filter(Boolean).join(' - ') || cekRow.kode} onClose={() => setCekRow(null)} kelas="modal-lengkapi">
          <FormPengajuanIsi
            kode={cekRow.kode}
            popup
            onSelesai={() => { setCekRow(null); setMuat((n) => n + 1) }}
          />
        </Modal>
      )}
      {approveRow && (
        <CatatanModal
          judul={`Approve pengajuan ${approveRow.nopen || approveRow.kode}`}
          aksi="Approve"
          tombol="Approve pengajuan"
          onKirim={(c) => approve(approveRow, c)}
          onClose={() => setApproveRow(null)}
        />
      )}
    </section>
  )
}
