import { useCallback, useEffect, useState } from 'react'
import { api } from '../api'
import BarangModal from '../components/BarangModal'
import ConfirmDelete from '../components/ConfirmDelete'
import DataTable from '../components/DataTable'
import IsiBarangModal from '../components/IsiBarangModal'

const KOLOM = [
  { key: 'kode', label: 'Kode Barang' },
  { key: 'nama', label: 'Nama Barang' },
  { key: 'departemen', label: 'Departemen Terkait' },
  { key: 'jumlah', label: 'Jumlah', type: 'number' },
  { key: 'satuan', label: 'Satuan' },
]

// SDM › Sarana Prasarana: daftar jenis barang. Tombol "Lihat isi" membuka unit fisiknya.
export default function SaranaPage({ menu, sub }) {
  const [state, setState] = useState({ loading: true, rows: [], kelola: false, error: '' })
  const [editing, setEditing] = useState(null) // null = tertutup, {} = tambah, {barang} = ubah
  const [isi, setIsi] = useState(null) // barang yang isinya sedang dilihat
  const [deleting, setDeleting] = useState(null)
  const [flash, setFlash] = useState('')

  // Pesan sukses hilang sendiri setelah 4 detik.
  useEffect(() => {
    if (!flash) return
    const t = setTimeout(() => setFlash(''), 4000)
    return () => clearTimeout(t)
  }, [flash])

  const load = useCallback(() => {
    let alive = true
    api
      .saranaBarang()
      .then((d) => alive && setState({ loading: false, rows: d.rows, kelola: d.bisa_kelola, error: '' }))
      .catch((e) => alive && setState({ loading: false, rows: [], kelola: false, error: e.message }))
    return () => {
      alive = false
    }
  }, [])

  useEffect(load, [load])

  const actions = (row) => (
    <div className="row-actions">
      <button type="button" className="btn-small" onClick={() => setIsi(row)}>Lihat isi</button>
      {state.kelola && (
        <>
          <button type="button" className="btn-small" onClick={() => setEditing({ barang: row })}>Ubah</button>
          <button type="button" className="btn-small danger" onClick={() => setDeleting(row)}>Hapus</button>
        </>
      )}
    </div>
  )

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <div className="page-head">
        <h2>{sub.label}</h2>
        {state.kelola && (
          <button type="button" className="btn-primary btn-add" onClick={() => setEditing({})}>
            + Tambah Barang
          </button>
        )}
      </div>
      {flash && <div className="success" role="status">{flash}</div>}
      {state.error && <div className="alert" role="alert">{state.error}</div>}
      {state.loading ? (
        <div className="card empty" role="status">Memuat data…</div>
      ) : (
        !state.error && <DataTable columns={KOLOM} rows={state.rows} actions={actions} />
      )}

      {editing && (
        <BarangModal
          barang={editing.barang}
          onClose={() => setEditing(null)}
          onSaved={(msg) => {
            setEditing(null)
            setFlash(msg)
            load()
          }}
        />
      )}
      {isi && (
        <IsiBarangModal
          barang={isi}
          onClose={() => {
            setIsi(null)
            load()
          }}
        />
      )}
      {deleting && (
        <ConfirmDelete
          title="Barang"
          label={`${deleting.nama} (${deleting.kode})`}
          onClose={() => setDeleting(null)}
          onConfirm={async () => {
            await api.saranaHapusBarang(deleting.kode)
            setFlash(`Barang ${deleting.kode} berhasil dihapus.`)
            setDeleting(null)
            load()
          }}
        />
      )}
    </section>
  )
}
