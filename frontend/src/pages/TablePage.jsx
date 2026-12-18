import { useCallback, useEffect, useState } from 'react'
import { api } from '../api'
import { useAuth } from '../AuthContext'
import AkunModal from '../components/AkunModal'
import ConfirmDelete from '../components/ConfirmDelete'
import DataTable from '../components/DataTable'
import AksesTree from '../components/AksesTree'
import DetailModal from '../components/DetailModal'
import Modal from '../components/Modal'
import RecordForm from '../components/RecordForm'
import { FORMS, TABLES } from '../tables'

// Akun login hanya untuk karyawan Pusat yang aktif dan belum punya akun.
const bisaBuatAkun = (row) => !row.username && row.penempatan === 'Pusat' && row.status === 'Aktif'

export default function TablePage({ menu, sub }) {
  const { user } = useAuth()
  const [state, setState] = useState({ loading: true, rows: [], contoh: false, kelola: false, database: false, error: '' })
  const [editing, setEditing] = useState(null) // null = tertutup, {} = tambah, {row} = ubah
  const [deleting, setDeleting] = useState(null)
  const [viewing, setViewing] = useState(null)
  const [akunFor, setAkunFor] = useState(null) // karyawan yang dibuatkan akun
  const [flash, setFlash] = useState('')
  const [aksesRole, setAksesRole] = useState(null) // role yang aksesnya sedang dilihat

  const form = FORMS[sub.table]

  // Pesan sukses hilang sendiri setelah 4 detik.
  useEffect(() => {
    if (!flash) return
    const t = setTimeout(() => setFlash(''), 4000)
    return () => clearTimeout(t)
  }, [flash])

  const load = useCallback(() => {
    let alive = true
    api
      .master(sub.table)
      .then(
        (d) =>
          alive &&
          setState({ loading: false, rows: d.rows, contoh: d.contoh, kelola: d.bisa_kelola, database: d.database, error: '' }),
      )
      .catch(
        (e) => alive && setState({ loading: false, rows: [], contoh: false, kelola: false, database: false, error: e.message }),
      )
    return () => {
      alive = false
    }
  }, [sub.table])

  useEffect(load, [load])

  const canManage = state.kelola && Boolean(form)
  const idOf = (row) => row[form.idKey]

  const lihatAkses = sub.table === 'roles' || sub.table === 'sub-roles' // Daftar Role/Sub-Role: tombol Akses menu di tiap baris
  const actions =
    canManage || form?.detail || lihatAkses
      ? (row) => (
        <div className="row-actions">
          {lihatAkses && (
            <button type="button" className="btn-small" onClick={() => setAksesRole(row)}>Akses menu</button>
          )}
          {form?.detail && (
            <button type="button" className="btn-small" onClick={() => setViewing(row)}>Detail</button>
          )}
          {canManage && form.canEdit && (
            <button type="button" className="btn-small" onClick={() => setEditing({ row })}>Ubah</button>
          )}
          {canManage && sub.table === 'karyawan' && bisaBuatAkun(row) && (
            <button type="button" className="btn-small" onClick={() => setAkunFor(row)}>Buat Akun</button>
          )}
          {canManage && sub.table !== 'area-pelayanan' && !(sub.table === 'users' && idOf(row) === user?.username) && (
            <button type="button" className="btn-small danger" onClick={() => setDeleting(row)}>Hapus</button>
          )}
        </div>
      )
    : null

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <div className="page-head">
        <h2>{sub.label}</h2>
        {canManage && (
          <button type="button" className="btn-primary btn-add" onClick={() => setEditing({})}>
            + Tambah {form.title}
          </button>
        )}
      </div>
      {state.contoh && (
        <div className="note">
          Data awal di tabel ini masih <b>data contoh</b>, belum terhubung ke database.
          {canManage && ' Data yang ditambah/dihapus tersimpan di memori server dan kembali seperti semula saat server dimulai ulang.'}
        </div>
      )}
      {sub.table === 'users' && canManage && !state.database && (
        <div className="note">
          User disimpan di memori server: user yang ditambahkan <b>hilang saat server dimulai ulang</b> (belum ada database).
        </div>
      )}
      {flash && <div className="success" role="status">{flash}</div>}
      {state.error && <div className="alert" role="alert">{state.error}</div>}
      {state.loading ? (
        <div className="card empty" role="status">Memuat data…</div>
      ) : (
        !state.error && <DataTable key={sub.table} columns={TABLES[sub.table]} rows={state.rows} actions={actions} filterKolom={sub.table === 'roles' || sub.table === 'sub-roles' ? [] : undefined} perHalaman={sub.table === 'area-pelayanan' || sub.table === 'unit-pelayanan' ? 15 : 10} />
      )}

      {editing && (
        <RecordForm
          entity={sub.table}
          form={form}
          row={editing.row}
          onClose={() => setEditing(null)}
          onSaved={() => {
            setFlash(`${form.title} berhasil ${editing.row ? 'diubah' : 'ditambahkan'}.`)
            setEditing(null)
            load()
          }}
        />
      )}
      {akunFor && (
        <AkunModal
          karyawan={akunFor}
          onClose={() => setAkunFor(null)}
          onSaved={(msg) => {
            setAkunFor(null)
            setFlash(msg)
            load()
          }}
        />
      )}
      {viewing && <DetailModal form={form} row={viewing} onClose={() => setViewing(null)} />}
      {aksesRole && (
        <Modal title={`Akses menu: ${aksesRole.nama}`} onClose={() => setAksesRole(null)} wide>
          <AksesTree
            akses={aksesRole.akses}
            editable={Boolean(user?.kelola) && aksesRole.kode !== 'ADMIN'}
            onSave={async (akses) => {
              await api.setRoleAkses(aksesRole.kode, akses)
              setFlash(`Hak akses ${aksesRole.nama} berhasil diubah.`)
              setAksesRole(null)
              load()
            }}
          />
        </Modal>
      )}
      {deleting && (
        <ConfirmDelete
          title={form.title}
          label={`${deleting[form.labelKey || 'nama'] ?? ''}${deleting.nama_produk ? ` – ${deleting.nama_produk}` : ''} (${idOf(deleting)})`}
          onClose={() => setDeleting(null)}
          onConfirm={async () => {
            await api.remove(sub.table, idOf(deleting))
            setFlash(`${form.title} ${idOf(deleting)} berhasil dihapus.`)
            setDeleting(null)
            load()
          }}
        />
      )}
    </section>
  )
}
