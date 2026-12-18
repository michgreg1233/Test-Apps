import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { api } from '../api'
import { useAuth } from '../AuthContext'
import ConfirmDelete from '../components/ConfirmDelete'
import DataTable from '../components/DataTable'
import InputTanggal from '../components/InputTanggal'
import Icon from '../components/Icon'
import Modal from '../components/Modal'
import HariLiburCard from '../components/HariLibur'

const JAM = { hour: '2-digit', minute: '2-digit', timeZone: 'Asia/Jakarta' }
const TANGGAL_PANJANG = { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric', timeZone: 'Asia/Jakarta' }
const jam = (iso) => (iso ? new Date(iso).toLocaleTimeString('id-ID', JAM) : '–')
const meter = (m) => `${Math.round(m).toLocaleString('id-ID')} m`
const mapsUrl = (lat, lng) => `https://www.google.com/maps?q=${lat},${lng}`

// Thumbnail foto absen yang kecil; klik untuk melihat ukuran penuh di dialog.
function FotoThumb({ karyawan, tanggal, jenis, judul, onOpen }) {
  const [src, setSrc] = useState(null) // null = masih memuat, '' = tidak ada foto
  useEffect(() => {
    let alive = true
    api
      .absensiFoto(karyawan, tanggal, jenis)
      .then((d) => alive && setSrc(d.foto || ''))
      .catch(() => alive && setSrc(''))
    return () => {
      alive = false
    }
  }, [karyawan, tanggal, jenis])
  if (src === null) return <span className="muted">Memuat…</span>
  if (!src) return <span className="muted">–</span>
  return (
    <button type="button" className="foto-thumb" aria-label={`Lihat foto ${judul}`} onClick={() => onOpen({ judul, src })}>
      <img src={src} alt="" />
    </button>
  )
}

// CSV: kolom dipisah koma, teks dibungkus tanda kutip bila perlu. Diberi BOM agar Excel membaca UTF-8.
const csvSel = (v) => {
  const t = v === null || v === undefined ? '' : String(v)
  return /[",\n\r]/.test(t) ? `"${t.replace(/"/g, '""')}"` : t
}
const jamWib = (iso) => (iso ? new Date(iso).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit', hour12: false, timeZone: 'Asia/Jakarta' }) : '')

function unduhCsv(nama, rows) {
  const kepala = ['Kode Karyawan', 'Nama', 'Tanggal', 'Jam Masuk', 'Terlambat', 'Jam Pulang', 'Pulang Cepat', 'Lokasi Masuk', 'Lokasi Pulang', 'Jarak Masuk (m)']
  const baris = rows.map((r) => [
    r.karyawan,
    r.nama,
    r.tanggal,
    jamWib(r.jam_masuk),
    r.terlambat ? 'Ya' : 'Tidak',
    jamWib(r.jam_pulang),
    r.pulang_cepat ? 'Ya' : 'Tidak',
    r.lokasi_masuk,
    r.lokasi_pulang,
    r.jarak_masuk ? Math.round(r.jarak_masuk) : '',
  ])
  const isi = [kepala, ...baris].map((b) => b.map(csvSel).join(',')).join('\r\n')
  const url = URL.createObjectURL(new Blob(['\uFEFF' + isi + '\r\n'], { type: 'text/csv;charset=utf-8' }))
  const a = document.createElement('a')
  a.href = url
  a.download = nama
  a.click()
  URL.revokeObjectURL(url)
}

// Jarak dua titik dalam meter (sekadar petunjuk di layar; server yang memutuskan).
function jarakMeter(lat1, lng1, lat2, lng2) {
  const r = 6371000
  const rad = (d) => (d * Math.PI) / 180
  const dLat = rad(lat2 - lat1)
  const dLng = rad(lng2 - lng1)
  const a = Math.sin(dLat / 2) ** 2 + Math.cos(rad(lat1)) * Math.cos(rad(lat2)) * Math.sin(dLng / 2) ** 2
  return 2 * r * Math.asin(Math.sqrt(a))
}

// Lokasi terdekat dari posisi (untuk petunjuk jarak di layar).
function terdekat(lokasi, pos) {
  if (!pos || !lokasi?.length) return null
  let best = null
  for (const k of lokasi) {
    const d = jarakMeter(pos.lat, pos.lng, k.lat, k.lng)
    if (Number.isFinite(d) && (!best || d < best.jarak)) best = { ...k, jarak: d }
  }
  return best
}

function bulanIni() {
  const d = new Date()
  const awal = new Date(d.getFullYear(), d.getMonth(), 1)
  const akhir = new Date(d.getFullYear(), d.getMonth() + 1, 0)
  const f = (x) => `${x.getFullYear()}-${String(x.getMonth() + 1).padStart(2, '0')}-${String(x.getDate()).padStart(2, '0')}`
  return { dari: f(awal), sampai: f(akhir) }
}

export default function AbsensiPage({ menu, sub }) {
  const [liburVer, setLiburVer] = useState(0) // naik setiap daftar hari libur berubah, agar data PDF dimuat ulang
  const { user } = useAuth()
  const kelola = user.kelola || (user.kelola_data || []).includes('karyawan')
  const [hari, setHari] = useState(null)
  const [error, setError] = useState('')
  const [flash, setFlash] = useState('')
  const [absenJenis, setAbsenJenis] = useState(null) // 'masuk' | 'pulang' | null

  const muat = useCallback(() => {
    api
      .absensiHari()
      .then(setHari)
      .catch((e) => setError(e.message))
  }, [])

  useEffect(muat, [muat])

  const adaLokasi = Boolean(hari?.lokasi?.length)

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <h2>{sub.label}</h2>
      {error && <div className="alert" role="alert">{error}</div>}
      {flash && <div className="success" role="status">{flash}</div>}

      <div className="absensi-dua">
      {hari && (
        <div className="card profile-card">
          <dl>
            <dt>Karyawan</dt>
            <dd>{hari.karyawan.nama} <span className="muted">({hari.karyawan.kode})</span></dd>
            <dt>Tanggal</dt>
            <dd>{new Date(hari.tanggal + 'T00:00:00+07:00').toLocaleDateString('id-ID', TANGGAL_PANJANG)}</dd>
            <dt>Masuk</dt>
            <dd>
              {hari.record ? (
                <>
                  {jam(hari.record.jam_masuk)}{' '}
                  {hari.record.terlambat ? <span className="pill warn">Terlambat</span> : <span className="pill ok">Tepat waktu</span>}
                  <span className="muted"> · {hari.record.lokasi_masuk} · {meter(hari.record.jarak_masuk)}</span>
                </>
              ) : (
                '–'
              )}
            </dd>
            <dt>Pulang</dt>
            <dd>
              {hari.record?.jam_pulang ? (
                <>
                  {jam(hari.record.jam_pulang)}{' '}
                  {hari.record.pulang_cepat && <span className="pill warn">Pulang cepat</span>}
                  <span className="muted"> · {hari.record.lokasi_pulang}</span>
                </>
              ) : (
                '–'
              )}
            </dd>
          </dl>
          {!hari.hari_kerja && (
            <p className="muted">Hari ini bukan hari kerja. Hari kerja: Senin–Jumat, dan Sabtu pada minggu pertama bulan.</p>
          )}
          {!adaLokasi && (
            <p className="alert" role="alert">Belum ada lokasi kantor yang diatur. Minta Admin SDM atau Manajer SDM menambahkannya di bawah.</p>
          )}
          {hari.hari_kerja && adaLokasi && (
            <div className="row-actions">
              {!hari.record && (
                <button type="button" className="btn-primary" onClick={() => setAbsenJenis('masuk')}>Absen Masuk</button>
              )}
              {hari.record && !hari.record.jam_pulang && (
                <button type="button" className="btn-primary" onClick={() => setAbsenJenis('pulang')}>Absen Pulang</button>
              )}
            </div>
          )}
        </div>
      )}

      <LokasiCard kelola={kelola} onChanged={(msg) => { setFlash(msg); muat() }} setError={setError} />
      <HariLiburCard kelola={kelola} onChanged={(msg) => { setFlash(msg); muat(); setLiburVer((v) => v + 1) }} />
      </div>

      {kelola && <RekapCard liburVer={liburVer} />}

      {absenJenis && (
        <AbsenModal
          jenis={absenJenis}
          lokasi={hari?.lokasi || []}
          onClose={() => setAbsenJenis(null)}
          onDone={(msg) => {
            setAbsenJenis(null)
            setFlash(msg)
            muat()
          }}
        />
      )}
    </section>
  )
}

// Daftar lokasi kantor yang valid untuk absen. Dilihat semua yang boleh membuka absensi,
// diubah Admin SDM / Manajer SDM.
// Kartu ringkas: daftar lokasi dibuka lewat pop-up.
function LokasiCard({ kelola, onChanged, setError }) {
  const [buka, setBuka] = useState(false)
  return (
    <div className="card profile-card">
      <h3>Lokasi Kantor yang Valid</h3>
      <p className="muted">Absen diterima bila berada dalam radius 50 m dari salah satu lokasi kantor.</p>
      <button type="button" className="btn-outline" onClick={() => setBuka(true)}>Lihat daftar lokasi</button>
      {buka && (
        <DaftarLokasi kelola={kelola} onChanged={onChanged} setError={setError} onClose={() => setBuka(false)} />
      )}
    </div>
  )
}

// Isi pop-up: daftar lokasi, serta tambah dan hapus untuk yang boleh mengelola.
function DaftarLokasi({ kelola, onChanged, setError, onClose }) {
  const [lokasi, setLokasi] = useState(null)
  const [nama, setNama] = useState('')
  const [teks, setTeks] = useState('')
  const [busy, setBusy] = useState(false)
  const [lokalError, setLokalError] = useState('')
  const [hapus, setHapus] = useState(null)

  const muat = useCallback(() => {
    api
      .absensiLokasi()
      .then((d) => setLokasi(d.lokasi || []))
      .catch((e) => setError(e.message))
  }, [setError])

  useEffect(muat, [muat])

  const simpan = async (e) => {
    e.preventDefault()
    setLokalError('')
    setBusy(true)
    try {
      await api.tambahLokasi(nama, teks)
      setNama('')
      setTeks('')
      onChanged('Lokasi kantor disimpan.')
      muat()
    } catch (err) {
      setLokalError(err.message)
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="Lokasi Kantor yang Valid"
      onClose={onClose}
      wide
      footer={<button type="button" className="btn-outline" onClick={onClose}>Tutup</button>}
    >
      <p className="muted">Absen diterima bila berada dalam radius 50 m dari salah satu lokasi berikut.</p>
      {lokasi === null ? (
        <p className="muted">Memuat…</p>
      ) : lokasi.length === 0 ? (
        <p className="muted">Belum ada lokasi.</p>
      ) : (
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th scope="col">Nama</th>
                <th scope="col">Koordinat</th>
                <th scope="col">Peta</th>
                {kelola && <th scope="col" className="actions-col">Aksi</th>}
              </tr>
            </thead>
            <tbody>
              {lokasi.map((k) => (
                <tr key={k.kode}>
                  <td>{k.nama} <span className="muted">({k.kode})</span></td>
                  <td>{k.lat}, {k.lng}</td>
                  <td><a href={mapsUrl(k.lat, k.lng)} target="_blank" rel="noreferrer">Google Maps</a></td>
                  {kelola && (
                    <td className="actions-col">
                      <button type="button" className="btn-small danger" onClick={() => setHapus(k)}>Hapus</button>
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      {kelola && (
        <form className="form-grid" onSubmit={simpan}>
          {lokalError && <div className="alert" role="alert">{lokalError}</div>}
          <label htmlFor="lokasi-nama">
            <span>Nama lokasi <span className="req">*</span></span>
            <input id="lokasi-nama" name="nama" value={nama} onChange={(e) => setNama(e.target.value)} placeholder="mis. Kantor Pusat atau Cabang Bandung" required autoComplete="off" />
          </label>
          <label htmlFor="lokasi-koordinat">
            <span>Koordinat <span className="req">*</span></span>
            <input
              id="lokasi-koordinat"
              name="lokasi"
              value={teks}
              onChange={(e) => setTeks(e.target.value)}
              placeholder="-6.9347, 107.6615"
              autoComplete="off"
              spellCheck={false}
              required
            />
            <small className="muted">
              Buka Google Maps, klik kanan titik lokasi, lalu salin angka lat dan lng dan tempel di sini.
            </small>
          </label>
          <div className="row-actions">
            <button type="submit" className="btn-primary" disabled={busy} aria-busy={busy}>
              {busy ? 'Menyimpan…' : 'Tambah Lokasi'}
            </button>
          </div>
        </form>
      )}
      {hapus && (
        <ConfirmDelete
          title="Lokasi Kantor"
          label={`${hapus.nama} (${hapus.kode})`}
          onClose={() => setHapus(null)}
          onConfirm={async () => {
            await api.hapusLokasi(hapus.kode)
            setHapus(null)
            onChanged(`Lokasi ${hapus.nama} dihapus.`)
            muat()
          }}
        />
      )}
    </Modal>
  )
}

// Ekspor PDF rekap: HTML dicetak dari iframe tersembunyi dengan gaya sendiri (tidak lewat CSS aplikasi).
// Isinya baris yang sudah difilter di tabel, tanpa foto.
const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c])

// Hari kerja sama dengan backend: Senin–Jumat, dan Sabtu pada tanggal 1–7.
// ikut: tanggal (YYYY-MM-DD) yang selalu dicetak, yaitu hari kerja tambahan dan tanggal yang ada lembur disetujui.
function hariKerjaRentang(dari, sampai, ikut) {
  const nama = ['Min', 'Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab']
  const out = []
  const akhir = new Date(sampai + 'T00:00:00Z')
  for (let d = new Date(dari + 'T00:00:00Z'); d <= akhir; d.setUTCDate(d.getUTCDate() + 1)) {
    const hari = d.getUTCDay()
    const tgl = d.toISOString().slice(0, 10)
    if (!ikut.has(tgl) && (hari === 0 || (hari === 6 && d.getUTCDate() > 7))) continue
    out.push({ tgl, hari: nama[hari] })
  }
  return out
}

const jamTitik = (iso) => (iso ? new Date(iso).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit', hour12: false, timeZone: 'Asia/Jakarta' }).replace(':', '.') : '')

// Sel satu karyawan pada satu tanggal. Kode dari absen dan pengajuan yang sudah disetujui.
// Kode IMS/IPC dari Admin SDM dicatat per sel: kunci `karyawan|tanggal|masuk` atau `|pulang`.
// Bila ada jam absen di sel itu, jam tetap tampil dan hanya latar sel yang diberi warna kode.
function selAbsensi(k, tgl, hariIni, peta, pendukung, opsi, ubahan) {
  const dasar = selDasar(k, tgl, hariIni, peta, pendukung, opsi)
  const uM = ubahan.get(`${k}|${tgl}|masuk`)
  const uP = ubahan.get(`${k}|${tgl}|pulang`)
  if (!uM && !uP) return dasar
  const rec = peta.get(`${k}|${tgl}`)
  const jm = rec?.jam_masuk
  const jp = rec?.jam_pulang
  const masukDasar = dasar.gabung !== undefined ? dasar.gabung : dasar.masuk
  const pulangDasar = dasar.gabung !== undefined ? dasar.gabung : dasar.pulang
  // Sel yang sudah berkode IMS/IPC tidak diberi tanda terlambat atau pulang cepat.
  const masuk = uM && !jm ? uM : uM ? jamTitik(jm) : masukDasar
  const pulang = uP && !jp ? uP : uP ? jamTitik(jp) : pulangDasar
  return {
    masuk,
    pulang,
    clsMasuk: uM ? (jm ? `latar-${uM}` : `kode-${uM}`) : dasar.tandaMasuk ? 'telat' : kodeCls(masukDasar).trim(),
    clsPulang: uP ? (jp ? `latar-${uP}` : `kode-${uP}`) : dasar.tandaPulang ? 'telat' : kodeCls(pulangDasar).trim(),
    gabung: undefined,
  }
}

function selDasar(k, tgl, hariIni, peta, pendukung, opsi) {
  const rec = peta.get(`${k}|${tgl}`)
  const sudahLewat = tgl < hariIni
  if (rec?.jam_masuk || rec?.jam_pulang) {
    // TA dipakai bila hanya satu dari absen masuk atau pulang yang ada. Hari ini belum diberi TA karena belum berlalu.
    return {
      masuk: rec.jam_masuk ? jamTitik(rec.jam_masuk) : sudahLewat ? 'TA' : '',
      pulang: rec.jam_pulang ? jamTitik(rec.jam_pulang) : sudahLewat ? 'TA' : '',
      tandaMasuk: Boolean(opsi.tanda && rec.terlambat && rec.jam_masuk),
      tandaPulang: Boolean(opsi.tanda && rec.pulang_cepat && rec.jam_pulang),
    }
  }
  if (tgl >= hariIni) return { gabung: '' } // belum berlalu, jangan diberi kode
  if (!opsi.status) return { gabung: '' }
  const dinas = pendukung.perjadin.find((p) => p.karyawan === k && p.status === 'Disetujui' && p.berangkat <= tgl && tgl <= p.kembali)
  if (dinas) return { gabung: 'D' }
  const izin = pendukung.izin.find((p) => p.karyawan === k && p.status === 'Disetujui' && p.mulai <= tgl && tgl <= p.selesai)
  if (izin) return { gabung: { Sakit: 'S', Izin: 'I', Cuti: 'C' }[izin.jenis] || 'I' }
  return { gabung: 'A' }
}

// Kelas warna untuk kode status (D, S, I, C, A, IMS, IPC, TA) di cetak dan di layar.
const kodeCls = (v) => (['D', 'S', 'I', 'C', 'A', 'IMS', 'IPC', 'TA'].includes(v) ? ` kode-${v}` : '')

function cetakRekap(terfilter, semua, dari, sampai, pendukung, opsi, ubahan, lemburRows, kerjaTambahan) {
  const hari = hariKerjaRentang(dari, sampai, new Set([...kerjaTambahan, ...lemburRows.map((r) => r.tanggal)]))
  const hariIni = new Date(Date.now() + 7 * 3600e3).toISOString().slice(0, 10)
  const peta = new Map(semua.map((r) => [`${r.karyawan}|${r.tanggal}`, r]))
  // Lembur yang sudah disetujui: kolom Cek Out diberi latar abu-abu dan tanda L.
  const lembur = new Set(lemburRows.map((r) => `${r.karyawan}|${r.tanggal}`))
  // Semua karyawan aktif. Bila ada filter atau pencarian di tabel, hanya karyawan yang tersisa.
  const adaFilter = terfilter.length < semua.length
  const kodeTerpilih = new Set(terfilter.map((r) => r.karyawan))
  const pegawai = pendukung.karyawan
    .filter((k) => k.status !== 'Nonaktif' && (!adaFilter || kodeTerpilih.has(k.kode)))
    .sort((a, b) => {
      // Urut per divisi (karyawan tanpa divisi di bawah), lalu per nama.
      if (Boolean(a.divisi) !== Boolean(b.divisi)) return a.divisi ? -1 : 1
      return String(a.divisi || '').localeCompare(String(b.divisi || ''), 'id') || String(a.nama).localeCompare(String(b.nama), 'id')
    })
  const mulai = new Date(dari + 'T00:00:00+07:00')
  const bulanSama = dari.slice(0, 7) === sampai.slice(0, 7)
  const periode = bulanSama
    ? `Bulan ${mulai.toLocaleDateString('id-ID', { month: 'long', year: 'numeric' })}`
    : `${mulai.toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' })} s.d. ${new Date(sampai + 'T00:00:00+07:00').toLocaleDateString('id-ID', { day: 'numeric', month: 'long', year: 'numeric' })}`
  const kepala1 = `<th rowspan="2" class="no">No</th><th rowspan="2" class="nama">Nama</th>${opsi.divisi ? '<th rowspan="2" class="div">Divisi</th>' : ''}${opsi.jabatan ? '<th rowspan="2" class="jab">Jabatan</th>' : ''}`
  const kepalaTgl = hari.map((h) => `<th colspan="2">${esc(h.hari)}<br>${esc(h.tgl.slice(8))}</th>`).join('')
  const kepalaCek = hari.map(() => '<th>Cek In</th><th>Cek Out</th>').join('')
  const isiBaris = pegawai.map((k, i) => {
    const sel = hari.map((h) => {
      const c = selAbsensi(k.kode, h.tgl, hariIni, peta, pendukung, opsi, ubahan)
      // Tanpa absen (atau belum berlalu) sel digabung. Bila ada lembur disetujui, Cek Out tetap dipisah agar bisa diberi L.
      // Hari libur yang ada lembur tanpa absen: kode A tidak dipakai (bukan alfa), Cek Out diberi L.
      if (c.gabung !== undefined && lembur.has(`${k.kode}|${h.tgl}`)) {
        const kode = c.gabung === 'A' ? '' : c.gabung
        return `<td class="jam${kodeCls(kode)}">${esc(kode)}</td><td class="jam lembur"><b class="tanda-lembur">L</b></td>`
      }
      if (c.gabung !== undefined) return `<td colspan="2" class="tengah${kodeCls(c.gabung)}">${esc(c.gabung)}</td>`
      const clsM = c.clsMasuk ?? (c.tandaMasuk ? 'telat' : kodeCls(c.masuk).trim())
      const clsP = c.clsPulang ?? (c.tandaPulang ? 'telat' : kodeCls(c.pulang).trim())
      const adaLembur = lembur.has(`${k.kode}|${h.tgl}`)
      return `<td class="jam ${clsM}">${esc(c.masuk)}</td><td class="jam ${clsP}${adaLembur ? ' lembur' : ''}">${esc(c.pulang)}${adaLembur ? ' <b class="tanda-lembur">L</b>' : ''}</td>`
    })
    return `<tr><td class="tengah no">${i + 1}</td><td class="nama">${esc(k.nama)}</td>${opsi.divisi ? `<td class="div">${esc(k.divisi || '')}</td>` : ''}${opsi.jabatan ? `<td class="jab">${esc(k.jabatan || '')}</td>` : ''}${sel.join('')}</tr>`
  })
  const html = `<!doctype html>
<html lang="id"><head><meta charset="utf-8">
<title>Monitoring Kehadiran dan Absensi ${esc(dari)} sampai ${esc(sampai)}</title>
<style>
  @page { size: A3 landscape; margin: 6mm; }
  body { font-family: Arial, Helvetica, sans-serif; color: #000; font-size: 6.5pt; margin: 0; }
  h1 { font-size: 12pt; margin: 0; }
  .periode { font-weight: 700; font-size: 9pt; margin: 2px 0 6px; }
  .legenda { margin: 0 0 2px; }
  table { border-collapse: collapse; width: 100%; margin-top: 4px; table-layout: fixed; }
  th, td { border: 1px solid #000; padding: 0 1px; line-height: 1.15; text-align: left; vertical-align: middle; overflow-wrap: anywhere; }
  .no { width: 7mm; }
  .nama { width: 42mm; }
  .jab { width: 30mm; }
  .div { width: 26mm; }
  td.jam { font-size: 5.5pt; text-align: center; }
  th { text-align: center; font-weight: 700; }
  .tengah { text-align: center; }
  .kode-D, .kode-S, .kode-I, .kode-C, .kode-A, .kode-IMS, .kode-IPC, .kode-TA { font-weight: 700; -webkit-print-color-adjust: exact; print-color-adjust: exact; }
  .kode-D { background: #e6a4a4; }
  .kode-S, .kode-I, .kode-C { background: #7fe7f2; }
  .kode-A { background: #ff6b6b; }
  .kode-IMS, .kode-IPC { background: #ffc000; }
  .latar-IMS, .latar-IPC { background: #ffc000; -webkit-print-color-adjust: exact; print-color-adjust: exact; }
  .lembur { background: #d0d4d9; -webkit-print-color-adjust: exact; print-color-adjust: exact; }
  .tanda-lembur { font-weight: 700; margin-left: 2px; }
  .kode-TA { background: #ffff66; }
  .telat { background: #33ff33; -webkit-print-color-adjust: exact; print-color-adjust: exact; }
  .legenda-kode { margin: 0 0 4px; line-height: 1.8; }
  .sw { display: inline-block; padding: 0 4px; border: 1px solid #000; font-weight: 700; -webkit-print-color-adjust: exact; print-color-adjust: exact; }
  thead { display: table-header-group; }
  tr { page-break-inside: avoid; }
</style></head><body>
<h1>Monitoring Kehadiran dan Absensi</h1>
<p class="periode">Periode ${esc(periode)}</p>
<div class="legenda-kode"><strong>Legenda warna:</strong>
<span class="sw kode-D">D</span> Dinas ·
<span class="sw kode-S">S</span> Sakit ·
<span class="sw kode-I">I</span> Izin ·
<span class="sw kode-C">C</span> Cuti ·
<span class="sw kode-A">A</span> Alfa (tidak masuk, tidak absen sama sekali) ·
<span class="sw kode-TA">TA</span> Tidak absen (hanya masuk atau hanya pulang) ·
<span class="sw kode-IMS">IMS</span> Ditetapkan Admin SDM di Cek In ·
<span class="sw kode-IPC">IPC</span> Ditetapkan Admin SDM di Cek Out (bila ada jam, jam tampil dengan latar kuning) ·
<span class="sw telat">08.15</span> Terlambat (Cek In) dan pulang cepat (Cek Out), hijau terang ·
<span class="sw lembur">L</span> Lembur yang sudah disetujui (latar abu-abu di Cek Out)</div>
<p class="legenda">Jam masuk 08.15 · Batas terlambat 08.30 · Jam pulang 17.00</p>
<table>
<thead><tr>${kepala1}${kepalaTgl}</tr><tr>${kepalaCek}</tr></thead>
<tbody>${isiBaris.join('')}</tbody>
</table>
</body></html>`
  // Iframe tidak diblokir pop-up blocker. Print hanya mencetak dokumen di dalam iframe ini.
  const frame = document.createElement('iframe')
  frame.title = 'Cetak rekap absensi'
  frame.setAttribute('aria-hidden', 'true')
  frame.style.cssText = 'position:fixed;left:-10000px;top:0;width:1100px;height:800px;border:0'
  document.body.appendChild(frame)
  const win = frame.contentWindow
  win.document.open()
  win.document.write(html)
  win.document.close()
  win.addEventListener('afterprint', () => frame.remove())
  win.focus()
  win.print()
}

// Rekap absensi untuk Admin SDM / Manajer SDM, dengan lihat foto masuk dan pulang.
function RekapCard({ liburVer }) {
  const [{ dari, sampai }, setRentang] = useState(bulanIni)
  const [hasil, setHasil] = useState(null) // {dari, sampai, rows, error}
  const [foto, setFoto] = useState(null) // {judul, src}
  const [terfilter, setTerfilter] = useState([]) // baris tabel setelah filter dan pencarian
  const [pendukung, setPendukung] = useState({ karyawan: [], izin: [], perjadin: [], error: '' }) // data untuk kode status PDF
  const [opsi, setOpsi] = useState({ jabatan: true, divisi: true, status: true, tanda: true }) // pilihan isi PDF
  const [pilihCetak, setPilihCetak] = useState(false)
  const [formIms, setFormIms] = useState(false)
  const [ubahan, setUbahan] = useState([]) // kode IMS/IPC dari Admin SDM, disimpan di server: {karyawan, tanggal, slot, kode}
  const [formUbah, setFormUbah] = useState({ karyawan: '', tanggal: '', slot: 'masuk' })
  const [errUbah, setErrUbah] = useState('')
  const [hapusUbah, setHapusUbah] = useState(null)
  const pegawaiAktif = pendukung.karyawan
    .filter((k) => k.status !== 'Nonaktif')
    .sort((a, b) => String(a.nama).localeCompare(String(b.nama), 'id'))
  const namaKaryawan = (kode) => pegawaiAktif.find((k) => k.kode === kode)?.nama || kode
  // Daftar IMS/IPC hanya untuk karyawan yang dipilih di dropdown; bila belum memilih, daftar kosong.
  const daftarTampil = formUbah.karyawan ? ubahan.filter((u) => u.karyawan === formUbah.karyawan) : []

  // Server yang menentukan kode: Cek In → IMS, Cek Out → IPC.
  const tambahUbah = async () => {
    const { karyawan, tanggal, slot } = formUbah
    if (tanggal < dari || tanggal > sampai) {
      setErrUbah(`Tanggal harus di antara ${dari} dan ${sampai}.`)
      return
    }
    try {
      const k = await api.simpanKode({ karyawan, tanggal, slot })
      setUbahan((l) => [...l.filter((u) => !(u.karyawan === k.karyawan && u.tanggal === k.tanggal && u.slot === k.slot)), k])
      setErrUbah('')
    } catch (e) {
      setErrUbah(e.message)
    }
  }

  // Lembur yang sudah disetujui pada rentang ini, dipakai untuk tanda L di Ekspor PDF.
  // Juga memuat hari kerja tambahan dari Hari Libur; liburVer naik setiap daftar libur berubah.
  const [lembur, setLembur] = useState({ dari: '', sampai: '', rows: [], kerja: new Set(), error: '' })
  const lemburSiap = lembur.dari === dari && lembur.sampai === sampai && !lembur.error

  useEffect(() => {
    let alive = true
    Promise.all([api.lemburDisetujui(dari, sampai), api.absensiLibur()])
      .then(([l, h]) =>
        alive &&
        setLembur({
          dari,
          sampai,
          rows: l.rows || [],
          kerja: new Set((h.libur || []).filter((x) => x.kerja_tambahan).map((x) => x.tanggal)),
          error: '',
        }),
      )
      .catch((e) => alive && setLembur({ dari, sampai, rows: [], kerja: new Set(), error: e.message }))
    return () => {
      alive = false
    }
  }, [dari, sampai, liburVer])

  useEffect(() => {
    let alive = true
    api
      .absensiKode(dari, sampai)
      .then((d) => alive && setUbahan(d.rows || []))
      .catch((e) => alive && setErrUbah(e.message))
    return () => {
      alive = false
    }
  }, [dari, sampai])

  useEffect(() => {
    let alive = true
    Promise.all([api.master('karyawan'), api.sdmIzin(), api.sdmPerjadin()])
      .then(([k, i, p]) => alive && setPendukung({ karyawan: k.rows || [], izin: i.rows || [], perjadin: p.rows || [], error: '' }))
      .catch((e) => alive && setPendukung((s) => ({ ...s, error: e.message })))
    return () => {
      alive = false
    }
  }, [])

  useEffect(() => {
    let alive = true
    api
      .absensiRekap(dari, sampai)
      .then((d) => alive && setHasil({ dari, sampai, rows: d.rows || [], error: '' }))
      .catch((e) => alive && setHasil({ dari, sampai, rows: [], error: e.message }))
    return () => {
      alive = false
    }
  }, [dari, sampai])

  // Menunggu data untuk rentang yang sedang dipilih.
  const loading = !hasil || hasil.dari !== dari || hasil.sampai !== sampai
  const rows = useMemo(() => (hasil && !loading ? hasil.rows : []), [hasil, loading])
  const error = hasil && !loading ? hasil.error : ''

  const tabel = useMemo(
    () =>
      rows.map((r) => ({
        ...r,
        kode: `${r.karyawan}|${r.tanggal}`,
        tanggal_tampil: new Date(r.tanggal + 'T00:00:00+07:00').toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' }),
        masuk_tampil: jam(r.jam_masuk),
        terlambat_tampil: r.terlambat ? 'Ya' : '–',
        lokasi_tampil: r.lokasi_pulang && r.lokasi_pulang !== r.lokasi_masuk ? `${r.lokasi_masuk} → ${r.lokasi_pulang}` : r.lokasi_masuk || '–',
        pulang_tampil: jam(r.jam_pulang),
        pulang_cepat_tampil: r.pulang_cepat ? 'Ya' : '–',
        // Absen kurang: hanya satu dari foto masuk dan foto pulang yang ada.
        absen_kurang_tampil: r.jam_masuk && !r.jam_pulang ? 'Tidak Absen Pulang' : !r.jam_masuk && r.jam_pulang ? 'Tidak Absen Masuk' : '–',
        jarak_tampil: r.jarak_masuk ? meter(r.jarak_masuk) : '–',
        foto_masuk: r.jam_masuk ? (
          <FotoThumb karyawan={r.karyawan} tanggal={r.tanggal} jenis="masuk" judul={`Masuk: ${r.nama} · ${r.tanggal}`} onOpen={setFoto} />
        ) : '–',
        foto_pulang: r.jam_pulang ? (
          <FotoThumb karyawan={r.karyawan} tanggal={r.tanggal} jenis="pulang" judul={`Pulang: ${r.nama} · ${r.tanggal}`} onOpen={setFoto} />
        ) : '–',
      })),
    [rows],
  )

  const columns = useMemo(() => [
    { key: 'nama', label: 'Nama' },
    { key: 'tanggal_tampil', sortKey: 'tanggal', label: 'Tanggal' },
    { key: 'masuk_tampil', label: 'Masuk', tanpaFilter: true },
    { key: 'terlambat_tampil', label: 'Terlambat' },
    { key: 'pulang_tampil', label: 'Pulang', tanpaFilter: true },
    { key: 'pulang_cepat_tampil', label: 'Pulang Cepat' },
    { key: 'absen_kurang_tampil', label: 'Absen Kurang' },
    { key: 'lokasi_tampil', label: 'Lokasi', wrap: true },
    { key: 'jarak_tampil', label: 'Jarak Masuk', tanpaFilter: true },
    { key: 'foto_masuk', label: 'Foto Masuk', tanpaFilter: true },
    { key: 'foto_pulang', label: 'Foto Pulang', tanpaFilter: true },
  ], [])

  return (
    <>
    <h2 className="rekap-sub">Rekap Absensi</h2>
    <div className="card profile-card">
      <div className="rekap-rentang">
        <label htmlFor="rekap-dari">
          <span>Dari</span>
          <InputTanggal id="rekap-dari" name="dari" value={dari} onChange={(v) => setRentang((s) => ({ ...s, dari: v }))} />
        </label>
        <label htmlFor="rekap-sampai">
          <span>Sampai</span>
          <InputTanggal id="rekap-sampai" name="sampai" value={sampai} onChange={(v) => setRentang((s) => ({ ...s, sampai: v }))} />
        </label>
      </div>
      <div className="ekspor-bar">
        <button
          type="button"
          className="btn-outline"
          disabled={loading || rows.length === 0}
          onClick={() => unduhCsv(`rekap-absensi_${dari}_${sampai}.csv`, rows)}
        >
          <Icon name="download" size={16} />
          Ekspor CSV
        </button>
        <button
          type="button"
          className="btn-primary"
          disabled={loading || terfilter.length === 0}
          onClick={() => setPilihCetak(true)}
        >
          <Icon name="pdf" size={16} />
          Ekspor PDF
        </button>
      </div>
      {error && <div className="alert" role="alert">{error}</div>}
      {loading ? (
        <div className="card empty" role="status">Memuat rekap…</div>
      ) : (
        <DataTable columns={columns} rows={tabel} onFilteredChange={setTerfilter} sortAwal={{ key: 'tanggal_tampil', dir: -1 }} />
      )}
      {foto && (
        <Modal title={foto.judul} onClose={() => setFoto(null)}>
          <img src={foto.src} alt={foto.judul} style={{ width: '100%', borderRadius: 'var(--radius)' }} />
        </Modal>
      )}
      {pilihCetak && (
        <Modal
          title="Pilihan PDF Rekap Absensi"
          onClose={() => setPilihCetak(false)}
          footer={<button type="button" className="btn-outline" onClick={() => setPilihCetak(false)}>Tutup</button>}
        >
          {pendukung.error && <div className="alert" role="alert">Data izin, perjalanan dinas, atau karyawan belum termuat: {pendukung.error}</div>}
          {lembur.error && <div className="alert" role="alert">Data lembur belum termuat: {lembur.error}</div>}
          <div className="form-grid">
            <label className="pilihan-cek"><input type="checkbox" checked={opsi.jabatan} onChange={(e) => setOpsi((s) => ({ ...s, jabatan: e.target.checked }))} /> Tampilkan kolom jabatan</label>
            <label className="pilihan-cek"><input type="checkbox" checked={opsi.divisi} onChange={(e) => setOpsi((s) => ({ ...s, divisi: e.target.checked }))} /> Tampilkan kolom divisi</label>
            <label className="pilihan-cek"><input type="checkbox" checked={opsi.status} onChange={(e) => setOpsi((s) => ({ ...s, status: e.target.checked }))} /> Tampilkan kode D, S, I, C, dan A</label>
            <label className="pilihan-cek"><input type="checkbox" checked={opsi.tanda} onChange={(e) => setOpsi((s) => ({ ...s, tanda: e.target.checked }))} /> Tandai terlambat dan pulang cepat dengan warna hijau terang</label>
          </div>
          <p className="muted">Warna kode di PDF:</p>
          <div className="pilihan-kode-baris" aria-label="Legenda warna kode">
            {['D', 'S', 'I', 'C', 'A', 'IMS', 'IPC'].map((k) => (
              <strong key={k} className={`kode-${k} pilihan-kode`}>{k}</strong>
            ))}
          </div>
          <p className="muted">Kode D, S, I, dan C hanya dari pengajuan yang sudah disetujui. TA untuk yang hanya absen masuk atau hanya absen pulang, dan A untuk yang sama sekali tidak absen. Kode L ditandai pada Cek Out dengan latar abu-abu.</p>
          <div className="pilihan-tombol">
            <button
              type="button"
              className="btn-primary"
              disabled={Boolean(pendukung.error) || !lemburSiap}
              onClick={() => {
                setPilihCetak(false)
                cetakRekap(terfilter, rows, dari, sampai, pendukung, opsi, new Map(ubahan.map((u) => [`${u.karyawan}|${u.tanggal}|${u.slot}`, u.kode])), lembur.rows, lembur.kerja)
              }}
            >
              Ekspor PDF
            </button>
            <button
              type="button"
              className="btn-outline"
              onClick={() => {
                setPilihCetak(false)
                setFormIms(true)
              }}
            >
              Form IMS/IPC
            </button>
          </div>
        </Modal>
      )}
      {formIms && (
        <Modal title="Form IMS/IPC" onClose={() => setFormIms(false)} wide>
          <p className="muted">Pilih Cek In untuk kode IMS, atau Cek Out untuk kode IPC. Kode ini menggantikan isi otomatis pada sel tersebut. Bila ada jam absen di sel itu, jam tetap tampil dan hanya latarnya yang berwarna.</p>
          <div className="form-grid">
            <label htmlFor="ubah-karyawan">
              <span>Karyawan</span>
              <select id="ubah-karyawan" value={formUbah.karyawan} onChange={(e) => setFormUbah((s) => ({ ...s, karyawan: e.target.value }))}>
                <option value="">Pilih karyawan</option>
                {pegawaiAktif.map((k) => (
                  <option key={k.kode} value={k.kode}>{k.nama}</option>
                ))}
              </select>
            </label>
            <label htmlFor="ubah-tanggal">
              <span>Tanggal</span>
              <InputTanggal id="ubah-tanggal" name="ubah-tanggal" value={formUbah.tanggal} min={dari} max={sampai} onChange={(v) => setFormUbah((s) => ({ ...s, tanggal: v }))} />
            </label>
            <label htmlFor="ubah-slot">
              <span>Cek</span>
              <select id="ubah-slot" value={formUbah.slot} onChange={(e) => setFormUbah((s) => ({ ...s, slot: e.target.value }))}>
                <option value="masuk">Cek In (IMS)</option>
                <option value="pulang">Cek Out (IPC)</option>
              </select>
            </label>
          </div>
          {errUbah && <div className="alert" role="alert">{errUbah}</div>}
          <div className="row-actions">
            <button type="button" className="btn-outline" disabled={!formUbah.karyawan || !formUbah.tanggal} onClick={tambahUbah}>Tambah kode</button>
          </div>
          {!formUbah.karyawan && <p className="muted">Pilih karyawan untuk melihat kode IMS/IPC-nya.</p>}
          {formUbah.karyawan && daftarTampil.length === 0 && <p className="muted">Belum ada kode IMS/IPC untuk karyawan ini pada rentang tanggal ini.</p>}
          {daftarTampil.length > 0 && (
            <DataTable
              columns={[
                { key: 'nama', label: 'Nama' },
                { key: 'tanggal', label: 'Tanggal' },
                { key: 'slot_tampil', label: 'Cek' },
                { key: 'kode_tampil', label: 'Kode' },
              ]}
              rows={daftarTampil.map((u) => ({
                ...u,
                kode: `${u.karyawan}|${u.tanggal}|${u.slot}`,
                nama: namaKaryawan(u.karyawan),
                slot_tampil: u.slot === 'pulang' ? 'Cek Out' : 'Cek In',
                kode_tampil: u.kode,
              }))}
              perHalaman={5}
              tanpaToolbar
              actions={(u) => (
                <button type="button" className="btn-small danger" onClick={() => setHapusUbah(u)}>Hapus</button>
              )}
            />
          )}
          {hapusUbah && (
            <ConfirmDelete
              title="Kode Ubahan"
              label={`${hapusUbah.kode_tampil} untuk ${namaKaryawan(hapusUbah.karyawan)} (${hapusUbah.tanggal})`}
              onClose={() => setHapusUbah(null)}
              onConfirm={async () => {
                await api.hapusKode(hapusUbah.karyawan, hapusUbah.tanggal, hapusUbah.slot)
                setUbahan((l) => l.filter((x) => !(x.karyawan === hapusUbah.karyawan && x.tanggal === hapusUbah.tanggal && x.slot === hapusUbah.slot)))
                setHapusUbah(null)
              }}
            />
          )}
        </Modal>
      )}
    </div>
    </>
  )
}

// Absen masuk/pulang: kamera depan + GPS. Foto dan posisi dikirim ke server yang memeriksa radius.
function AbsenModal({ jenis, lokasi, onClose, onDone }) {
  const videoRef = useRef(null)
  const [stream, setStream] = useState(null)
  const [posisi, setPosisi] = useState(null)
  const [error, setError] = useState(() => {
    if (!navigator.mediaDevices?.getUserMedia) return 'Browser ini tidak mendukung kamera. Pakai Chrome atau Edge lewat http://localhost atau HTTPS.'
    if (!navigator.geolocation) return 'Browser ini tidak mendukung lokasi GPS.'
    return ''
  })
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    let aktif = null
    let alive = true
    if (navigator.mediaDevices?.getUserMedia) {
      navigator.mediaDevices
        .getUserMedia({ video: { facingMode: 'user' }, audio: false })
        .then((s) => {
          if (!alive) {
            s.getTracks().forEach((t) => t.stop())
            return
          }
          aktif = s
          setStream(s)
          if (videoRef.current) videoRef.current.srcObject = s
        })
        .catch(() => alive && setError('Kamera tidak bisa dibuka. Izinkan akses kamera di browser, lalu coba lagi.'))
    }
    if (navigator.geolocation) {
      navigator.geolocation.getCurrentPosition(
        (p) => alive && setPosisi({ lat: p.coords.latitude, lng: p.coords.longitude, akurasi: p.coords.accuracy }),
        () => alive && setError('Lokasi GPS tidak bisa dibaca. Aktifkan GPS dan izinkan lokasi di browser.'),
        { enableHighAccuracy: true, timeout: 15000, maximumAge: 0 },
      )
    }
    return () => {
      alive = false
      aktif?.getTracks().forEach((t) => t.stop())
    }
  }, [])

  const kirim = async () => {
    setError('')
    const v = videoRef.current
    if (!posisi) return setError('Lokasi GPS belum terbaca.')
    if (!stream || !v || !v.videoWidth) return setError('Kamera belum siap.')
    setBusy(true)
    try {
      const lebar = Math.min(640, v.videoWidth)
      const canvas = document.createElement('canvas')
      canvas.width = lebar
      canvas.height = Math.round((v.videoHeight * lebar) / v.videoWidth)
      canvas.getContext('2d').drawImage(v, 0, 0, canvas.width, canvas.height)
      const foto = canvas.toDataURL('image/jpeg', 0.8)
      const d = await api.absenKirim(jenis, { lat: posisi.lat, lng: posisi.lng, foto })
      const lokasiNama = d.record.lokasi_pulang || d.record.lokasi_masuk
      onDone(
        jenis === 'masuk'
          ? `Absen masuk tercatat pukul ${jam(d.record.jam_masuk)} di ${lokasiNama}.`
          : `Absen pulang tercatat pukul ${jam(d.record.jam_pulang)} di ${lokasiNama}.`,
      )
    } catch (e) {
      setError(e.message)
      setBusy(false)
    }
  }

  const dekat = terdekat(lokasi, posisi)

  return (
    <Modal
      title={jenis === 'masuk' ? 'Absen Masuk' : 'Absen Pulang'}
      onClose={onClose}
      footer={
        <>
          <button type="button" className="btn-outline" onClick={onClose}>Batal</button>
          <button type="button" className="btn-primary" onClick={kirim} disabled={busy || !posisi || !stream} aria-busy={busy}>
            {busy ? 'Mengirim…' : 'Ambil Foto dan Kirim'}
          </button>
        </>
      }
    >
      {error && <div className="alert" role="alert">{error}</div>}
      <video ref={videoRef} autoPlay playsInline muted style={{ width: '100%', borderRadius: 'var(--radius)' }} aria-label="Pratinjau kamera" />
      <p className="muted">
        {posisi ? `Lokasi terbaca (akurasi sekitar ${meter(posisi.akurasi)}).` : 'Membaca lokasi GPS…'}
        <br />
        {dekat && <> Lokasi terdekat: {dekat.nama}, sekitar {meter(dekat.jarak)}.</>}
      </p>
    </Modal>
  )
}
