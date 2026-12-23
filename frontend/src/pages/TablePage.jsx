import { useCallback, useEffect, useState } from 'react'
import { api } from '../api'
import { useAuth } from '../AuthContext'
import AkunModal from '../components/AkunModal'
import ConfirmDelete from '../components/ConfirmDelete'
import DataTable from '../components/DataTable'
import AksesTree from '../components/AksesTree'
import UbahDetailRoleModal from '../components/UbahDetailRoleModal'
import RoleBaruModal from '../components/RoleBaruModal'
import DetailModal from '../components/DetailModal'
import FormPengajuanIsi from '../components/FormPengajuanIsi'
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
  const [lengkapi, setLengkapi] = useState(null) // pengajuan yang diisi lewat popup Lengkapi
  const [muat, setMuat] = useState(0) // naik setiap daftar perlu dimuat ulang
  const [akunFor, setAkunFor] = useState(null) // karyawan yang dibuatkan akun
  const [flash, setFlash] = useState('')
  const [aksesRole, setAksesRole] = useState(null) // role yang aksesnya sedang dilihat
  const [aksesUser, setAksesUser] = useState(null) // { ...data akses user dari server, error } saat modal Akses menu user dibuka
  const [izinUser, setIzinUser] = useState(null) // user yang izin kelolanya sedang diatur
  const [izinPilih, setIzinPilih] = useState([])
  const [izinErr, setIzinErr] = useState('')
  const [roleBaru, setRoleBaru] = useState(false) // dialog Tambah Role (Daftar Role)
  const [hapusRole, setHapusRole] = useState(null) // role buatan yang akan dihapus
  const [ubahRole, setUbahRole] = useState(null) // role yang detailnya sedang diubah (hanya Asisten Direktur)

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

  useEffect(load, [load, muat])

  const canManage = state.kelola && Boolean(form)
  const idOf = (row) => row[form.idKey]

  const lihatAkses = sub.table === 'roles' || sub.table === 'sub-roles' // Daftar Role/Sub-Role: tombol Akses menu di tiap baris
  const lihatAksesUser = sub.table === 'users' // Daftar User: tombol Izin di tiap baris
  const actions =
    canManage || form?.detail || lihatAkses || lihatAksesUser || sub.table === 'pengajuan'
      ? (row) => (
        <div className="row-actions">
          {sub.table === 'pengajuan' && (
            <button type="button" className="btn-small" onClick={() => setLengkapi(row)}>Lengkapi</button>
          )}
          {lihatAkses && (
            <button type="button" className="btn-small" onClick={() => setAksesRole(row)}>Akses menu</button>
          )}
          {sub.table === 'roles' && user?.role === 'ASDIR' && (
            <button type="button" className="btn-small" onClick={() => setUbahRole(row)}>Ubah Detail</button>
          )}
          {lihatAksesUser && (
            <button type="button" className="btn-small" onClick={() => bukaAksesUser(row)}>Akses menu</button>
          )}
          {lihatAksesUser && (
            <button type="button" className="btn-small" onClick={() => bukaIzinUser(row)}>Izin</button>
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
          {sub.table === 'roles' && user?.kelola && row.kustom && (
            <button type="button" className="btn-small danger" onClick={() => setHapusRole(row)}>Hapus</button>
          )}
          {canManage && sub.table !== 'area-pelayanan' && !(sub.table === 'users' && idOf(row) === user?.username) && (
            <button type="button" className="btn-small danger" onClick={() => setDeleting(row)}>Hapus</button>
          )}
        </div>
      )
    : null

  // Buka Akses menu user: ambil hak akses menu efektifnya dari server.
  async function bukaAksesUser(row) {
    try {
      const d = await api.getUserAkses(row.username)
      setAksesUser(d)
    } catch (e) {
      setAksesUser({ username: row.username, nama: row.nama, role_nama: row.role_nama, role: row.role, akses: [], diubah: false, error: e.message })
    }
  }

  // Buka Izin user: ambil izin kelola efektifnya dari server.
  async function bukaIzinUser(row) {
    setIzinErr('')
    try {
      const d = await api.getUserIzin(row.username)
      setIzinUser(d)
      setIzinPilih(d.izin || [])
    } catch (e) {
      setIzinErr(e.message)
      setIzinUser({ username: row.username, nama: row.nama, role_nama: row.role_nama, role: row.role, izin: [], pilihan: [], diubah: false, gagalMuat: true })
      setIzinPilih([])
    }
  }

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
        {sub.table === 'roles' && user?.kelola && (
          <button type="button" className="btn-primary btn-add" onClick={() => setRoleBaru(true)}>
            + Tambah Role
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
        !state.error && <DataTable key={sub.table} columns={TABLES[sub.table]} rows={state.rows} actions={actions} className={sub.table === 'bank' ? 'tabel-bank' : ''} filterKolom={sub.table === 'roles' || sub.table === 'sub-roles' ? [] : undefined} perHalaman={sub.table === 'area-pelayanan' || sub.table === 'unit-pelayanan' || sub.table === 'karyawan' ? 15 : 10} />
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
      {lengkapi && (
        <Modal title={[lengkapi.nopen, lengkapi.nama_pensiunan].filter(Boolean).join(' - ') || lengkapi.kode} onClose={() => setLengkapi(null)} kelas="modal-lengkapi">
          <FormPengajuanIsi
            kode={lengkapi.kode}
            popup
            onSelesai={() => { setLengkapi(null); setMuat((n) => n + 1) }}
          />
        </Modal>
      )}
      {aksesUser && (
        <Modal title={`Akses menu: ${aksesUser.nama} (${aksesUser.username})`} onClose={() => setAksesUser(null)} wide>
          <p className="muted">
            Role {aksesUser.role_nama}. {aksesUser.diubah ? 'Akses user ini diatur khusus.' : 'Mengikuti akses role.'}
          </p>
          {aksesUser.error && <div className="alert" role="alert">{aksesUser.error}</div>}
          {!aksesUser.error && (
            <>
              <AksesTree
                key={aksesUser.username + (aksesUser.diubah ? '-khusus' : '')}
                akses={aksesUser.akses}
                editable={Boolean(user?.kelola) && aksesUser.role !== 'ASDIR'}
                onSave={async (akses) => {
                  await api.setUserAkses(aksesUser.username, akses)
                  setFlash(`Akses menu ${aksesUser.username} berhasil disimpan.`)
                  setAksesUser(null)
                  load()
                }}
              />
              {user?.kelola && aksesUser.role !== 'ASDIR' && aksesUser.diubah && (
                <div className="row-actions">
                  <button
                    type="button"
                    className="btn-outline"
                    onClick={async () => {
                      await api.resetUserAkses(aksesUser.username)
                      setFlash(`Akses menu ${aksesUser.username} dikembalikan ke akses role.`)
                      setAksesUser(null)
                      load()
                    }}
                  >
                    Kembalikan ke akses role
                  </button>
                </div>
              )}
            </>
          )}
        </Modal>
      )}
      {izinUser && (
        <Modal title={`Izin: ${izinUser.nama} (${izinUser.username})`} onClose={() => { setIzinUser(null); setIzinErr('') }} wide>
          <p className="muted">
            Role {izinUser.role_nama}. {izinUser.diubah ? 'Izin user ini diatur khusus.' : 'Mengikuti izin role.'}
          </p>
          {izinErr && <div className="alert" role="alert">{izinErr}</div>}
          {!izinUser.gagalMuat && (
            <>
              <fieldset className="izin-daftar">
                {(izinUser.pilihan || []).map((p) => (
                  <label key={p.kode} className="izin-item">
                    <input
                      type="checkbox"
                      checked={izinPilih.includes(p.kode)}
                      disabled={!user?.kelola || izinUser.role === 'ASDIR'}
                      onChange={(e) =>
                        setIzinPilih((cur) => (e.target.checked ? [...cur, p.kode] : cur.filter((k) => k !== p.kode)))
                      }
                    />{' '}
                    {p.label} <span className="muted">[{p.kode}]</span>
                  </label>
                ))}
              </fieldset>
              {user?.kelola && izinUser.role !== 'ASDIR' && (
                <div className="izin-tombol">
                  <button
                    type="button"
                    className="btn-small"
                    onClick={async () => {
                      try {
                        await api.setUserIzin(izinUser.username, izinPilih)
                        setFlash(`Izin ${izinUser.username} berhasil disimpan.`)
                        setIzinUser(null)
                        load()
                      } catch (e) {
                        setIzinErr(e.message)
                      }
                    }}
                  >
                    Simpan izin
                  </button>
                  {izinUser.diubah && (
                    <button
                      type="button"
                      className="btn-small"
                      onClick={async () => {
                        try {
                          await api.resetUserIzin(izinUser.username)
                          setFlash(`Izin ${izinUser.username} dikembalikan ke izin role.`)
                          setIzinUser(null)
                          load()
                        } catch (e) {
                          setIzinErr(e.message)
                        }
                      }}
                    >
                      Kembalikan ke izin role
                    </button>
                  )}
                </div>
              )}
            </>
          )}
        </Modal>
      )}
      {ubahRole && (
        <UbahDetailRoleModal
          role={ubahRole}
          onClose={() => setUbahRole(null)}
          onSaved={() => { setFlash(`Detail role ${ubahRole.kode} berhasil disimpan.`); setUbahRole(null); load() }}
        />
      )}
      {aksesRole && (
        <Modal title={`Akses menu: ${aksesRole.nama}`} onClose={() => setAksesRole(null)} wide>
          <AksesTree
            akses={aksesRole.akses}
            salinDari={state.rows}
            kodeSendiri={aksesRole.kode}
            editable={Boolean(user?.kelola) && aksesRole.kode !== 'ASDIR'}
            onSave={async (akses) => {
              await api.setRoleAkses(aksesRole.kode, akses)
              setFlash(`Hak akses ${aksesRole.nama} berhasil diubah.`)
              setAksesRole(null)
              load()
            }}
          />
        </Modal>
      )}
      {roleBaru && (
        <RoleBaruModal
          onClose={() => setRoleBaru(false)}
          onSaved={(msg) => {
            setRoleBaru(false)
            setFlash(msg)
            load()
          }}
        />
      )}
      {hapusRole && (
        <ConfirmDelete
          title="Role"
          label={`${hapusRole.nama} (${hapusRole.kode})`}
          onClose={() => setHapusRole(null)}
          onConfirm={async () => {
            await api.hapusRole(hapusRole.kode)
            setFlash(`Role ${hapusRole.nama} berhasil dihapus.`)
            setHapusRole(null)
            load()
          }}
        />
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
