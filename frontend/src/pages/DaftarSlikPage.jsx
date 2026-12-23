import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api'
import { useAuth } from '../AuthContext'
import { canView } from '../access'
import { MENU, pathOf } from '../menu'
import DataTable from '../components/DataTable'
import HasilTabel from '../components/HasilTabel'
import Modal from '../components/Modal'
import { formatTanggal } from '../format.jsx'
import { hasilDariPengajuan } from '../simSnapshot'
import { formatKoordinat, petaUrl } from '../koordinat'
import { gayaTab, gayaTombolSekunder } from '../gayaUi'
import { SECTIONS } from '../formPengajuan'

// Pembiayaan › Daftar SLIK: pengajuan yang belum punya hasil SLIK dari bank.
// Popup: dua kolom seperti Lengkapi Pengajuan. Tab Data Pensiun dan Data Pinjaman hanya bisa dilihat;
// tab Hasil Keputusan berisi upload File Hasil SLIK, Status (Pass/Reject), Keterangan, dan Simpan Hasil SLIK.
// Pass masuk approval bank dan menunggu komite koperasi. Reject memberi pilihan Direvisi atau Dihapus di Daftar Pengajuan.
// Hak akses: User Bank dan Admin Bank (role baru di roles.go), ASDIR (akses penuh).

// Kolom tabel (No dibuat oleh tabel sendiri). Created At memakai waktu pembuatan pengajuan.
// Layar HP (lebar sampai 768px): iframe PDF sering diunduh, jadi tampilkan tombol Buka berkas.
const pratinjauHp = () => typeof window !== 'undefined' && window.matchMedia('(max-width: 768px)').matches

const KOLOM = [
  { key: 'nopen', label: 'Nopen' },
  { key: 'nama_ktp', label: 'Nama Debitur' }, // Nama Sesuai KTP, sama dengan Daftar Pengajuan
  { key: 'bank', label: 'Sumber Dana' },
  { key: 'plafon', label: 'Plafon', type: 'rupiah' },
  { key: 'produk_dipakai', label: 'Produk' },
  { key: 'created_at', label: 'Created At', type: 'waktu' },
]

// Tab dan section yang tampil di tiap tab (sama dengan popup Lengkapi Pengajuan).
const TAB = [
  { key: 'pensiun', label: 'Data Pensiun', judul: ['Data Pensiun', 'Data Diri Pensiun', 'Data Pasangan Pensiun', 'Data Keluarga'] },
  { key: 'pinjaman', label: 'Data Pinjaman', judul: ['Data Pinjaman', 'Data Pelayanan'] },
  { key: 'keputusan', label: 'Hasil Keputusan' },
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

// Popup Daftar SLIK: dua kolom. Kiri tiga tab, kanan pratinjau berkas SLIK pengajuan.
function FormWorkPaperSlik({ row, onClose, onSimpan }) {
  const { user } = useAuth()
  // Popup dibuka di Data Pinjaman, tempat peta koordinat, supaya peta langsung terlihat.
  const [tab, setTab] = useState('pinjaman')
  const [berkas, setBerkas] = useState(null)
  const [keputusan, setKeputusan] = useState({ status: '', keterangan: '' })
  const [simpan, setSimpan] = useState({ kirim: false, galat: '' })
  // Data lengkap pengajuan, untuk tab yang hanya dibaca. null = memuat.
  const [lengkap, setLengkap] = useState(null)
  // Pratinjau kanan: berkas SLIK pengajuan (slik), diunduh sebagai blob lalu ditampilkan lewat object URL.
  // null = memuat; { url: '', galat } bila belum ada atau gagal dimuat.
  const [pratinjau, setPratinjau] = useState(null)
  const bisaSimulasi = SIMULASI.sub && canView(user, SIMULASI.menu, SIMULASI.sub)
  const judulPopup = [row.nopen, row.nama_pensiunan].filter(Boolean).join(' - ') || row.kode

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
    let url = ''
    api.unduhBerkas(row.kode, 'slik')
      .then((blob) => {
        if (batal) return
        url = URL.createObjectURL(blob)
        setPratinjau({ url, galat: '' })
      })
      .catch((e) => {
        if (batal) return
        setPratinjau({ url: '', galat: e.status === 404 ? 'Berkas SLIK pengajuan belum diunggah' : e.message })
      })
    return () => {
      batal = true
      if (url) URL.revokeObjectURL(url)
    }
  }, [row.kode])

  // File hasil SLIK (hasil_slik) diunggah dulu, lalu hasil disimpan. Bila simpan gagal, file yang sudah diunggah tetap ada.
  const simpanHasil = async (e) => {
    e.preventDefault()
    setSimpan({ kirim: true, galat: '' })
    try {
      if (berkas) await api.unggahBerkas(row.kode, 'hasil_slik', berkas) // Reject boleh tanpa file hasil SLIK
      await api.simpanSlik(row.kode, { status: keputusan.status, keterangan: keputusan.keterangan.trim() })
      onSimpan()
    } catch (err) {
      setSimpan({ kirim: false, galat: err.message })
    }
  }

  const sectionDi = (judul) => SECTIONS.filter((s) => judul.includes(s.judul))
  const hasilSim = lengkap ? hasilDariPengajuan(lengkap) : null

  return (
    <Modal title={judulPopup} onClose={onClose} wide kelas="modal-lengkapi">
      <div className="form-dua-kolom">
        <div className="form-grid kolom-kiri">
          <div role="tablist" aria-label="Bagian Work Paper SLIK" style={{ display: 'flex', gap: '6px', flexWrap: 'wrap', paddingBottom: '12px', borderBottom: '1px solid var(--border)' }}>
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

          {tab === 'keputusan' && (
            <form onSubmit={simpanHasil} style={{ display: 'flex', flexDirection: 'column', gap: '14px' }}>
              <label>
                File Hasil SLIK (PDF)
                <input type="file" accept="application/pdf" onChange={(e) => setBerkas(e.target.files?.[0] || null)} />
              </label>
              <label>
                Status
                <select value={keputusan.status} onChange={(e) => setKeputusan({ ...keputusan, status: e.target.value })}>
                  <option value="">Pilih status</option>
                  <option value="Pass">Pass</option>
                  <option value="Reject">Reject</option>
                </select>
              </label>
              <label>
                Keterangan
                <textarea
                  rows={4}
                  value={keputusan.keterangan}
                  onChange={(e) => setKeputusan({ ...keputusan, keterangan: e.target.value })}
                  style={{ padding: '8px 12px', border: '1px solid var(--border-strong)', borderRadius: 'var(--radius)', font: 'inherit', resize: 'vertical', minHeight: '84px', width: '100%', boxSizing: 'border-box', background: 'var(--surface)' }}
                />
              </label>
              {simpan.galat && <p className="error-text" role="alert" style={{ margin: 0 }}>{simpan.galat}</p>}
              <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
                <button
                  type="submit"
                  className="btn-primary"
                  disabled={simpan.kirim || (keputusan.status !== 'Reject' && !berkas) || !keputusan.status || !keputusan.keterangan.trim()}
                >
                  {simpan.kirim ? 'Menyimpan...' : 'Simpan Hasil SLIK'}
                </button>
              </div>
            </form>
          )}
        </div>

        <div className="pratinjau-berkas">
          <div className="muted" style={{ padding: '8px 12px', borderBottom: '1px solid var(--border)', fontSize: '.85rem' }}>Berkas SLIK pengajuan</div>
          {pratinjau?.url ? (
            pratinjauHp()
              ? <div className="pratinjau-kosong"><button type="button" className="btn-primary" onClick={() => window.open(pratinjau.url, '_blank', 'noopener')}>Buka berkas</button></div>
              : <iframe title="Berkas SLIK pengajuan" src={pratinjau.url} />
          ) : (
            <div className="pratinjau-kosong">
              <span className="muted">{pratinjau === null ? 'Memuat…' : pratinjau.galat}</span>
            </div>
          )}
        </div>
      </div>
    </Modal>
  )
}

export default function DaftarSlikPage() {
  // Server hanya mengirim pengajuan yang belum punya hasil SLIK.
  const [rows, setRows] = useState([])
  const [galat, setGalat] = useState('')
  const [periksa, setPeriksa] = useState(null)
  const [muat, setMuat] = useState(0) // naik setiap daftar perlu dimuat ulang

  useEffect(() => {
    let batal = false
    api.daftarSlik()
      .then((data) => { if (!batal) { setRows(data || []); setGalat('') } })
      .catch((e) => { if (!batal) setGalat(e.message) })
    return () => { batal = true }
  }, [muat])

  return (
    <section>
      <h1>Daftar SLIK</h1>
      {galat && <p className="error-text" role="alert">{galat}</p>}
      <DataTable
        columns={KOLOM}
        rows={rows}
        actions={(row) => (
          <button
            type="button"
            style={gayaTombolSekunder}
            onClick={() => setPeriksa(row)}
            disabled={row.sudah_diperiksa}
            aria-label={`Periksa ${row.nopen}`}
          >
            Periksa
          </button>
        )}
      />
      {periksa && (
        <FormWorkPaperSlik
          row={periksa}
          onClose={() => setPeriksa(null)}
          onSimpan={() => { setPeriksa(null); setMuat((n) => n + 1) }}
        />
      )}
    </section>
  )
}
