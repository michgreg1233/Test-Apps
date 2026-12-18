import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api'
import Rupiah from '../components/Rupiah'

// Dashboard SDM: ringkasan dari endpoint yang sudah ada (karyawan, absensi hari ini,
// pengajuan cuti-izin-sakit, perjalanan dinas, dan gaji/PKWT). Tiap bagian memuat sendiri,
// jadi bila satu sumber ditolak hak aksesnya, bagian lain tetap tampil.
const ZONA = 'Asia/Jakarta'
const HARI_KONTRAK = 30

const hariIni = () => new Date().toLocaleDateString('en-CA', { timeZone: ZONA })

// Tanggal YYYY-MM-DD ditambah n hari, dihitung dalam UTC agar tidak bergantung zona browser.
function tambahHari(tgl, n) {
  const d = new Date(`${tgl}T00:00:00Z`)
  d.setUTCDate(d.getUTCDate() + n)
  return d.toISOString().slice(0, 10)
}

const jam = (iso) => (iso ? new Date(iso).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit', timeZone: ZONA }) : '–')

const tglPendek = (tgl) =>
  tgl ? new Date(`${tgl}T00:00:00Z`).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' }) : '–'

const tglPanjang = (tgl) =>
  new Date(`${tgl}T00:00:00Z`).toLocaleDateString('id-ID', { weekday: 'long', day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' })

const namaBulanIni = (tgl) =>
  new Date(`${tgl.slice(0, 7)}-01T00:00:00Z`).toLocaleDateString('id-ID', { month: 'long', year: 'numeric', timeZone: 'UTC' })

// Memuat satu sumber tanpa menggagalkan yang lain.
const ambil = (p) =>
  p.then((d) => ({ ok: true, rows: d.rows ?? [], total: d.total ?? null, error: '' })).catch((e) => ({ ok: false, rows: [], error: e.message }))

export default function DashboardSdmPage({ menu, sub }) {
  const [tanggal] = useState(hariIni)
  const [data, setData] = useState(null)

  useEffect(() => {
    let alive = true
    Promise.all([
      ambil(api.master('karyawan')),
      ambil(api.absensiRekap(tanggal, tanggal)),
      ambil(api.sdmIzin()),
      ambil(api.sdmPerjadin()),
      ambil(api.sdmGaji()),
      ambil(api.periodeGaji(tanggal.slice(0, 7))),
    ]).then(([karyawan, absensi, izin, perjadin, gaji, periode]) => {
      if (alive) setData({ karyawan, absensi, izin, perjadin, gaji, periode })
    })
    return () => {
      alive = false
    }
  }, [tanggal])

  if (!data) {
    return (
      <section>
        <div className="breadcrumb">{menu.label} / {sub.label}</div>
        <div className="page-head"><h2>{sub.label}</h2></div>
        <div className="card empty" role="status">Memuat data…</div>
      </section>
    )
  }

  const gajiOk = data.gaji.ok
  const karyawan = data.karyawan.ok ? data.karyawan.rows : data.gaji.rows
  const totalKaryawan = karyawan.length

  const absen = [...data.absensi.rows].sort((a, b) => (a.jam_masuk || '\uffff').localeCompare(b.jam_masuk || '\uffff'))
  const hadir = absen.filter((r) => r.jam_masuk).length

  const izinMenunggu = data.izin.rows.filter((r) => r.status === 'Diajukan')
  const perjadinMenunggu = data.perjadin.rows.filter((r) => r.status === 'Diajukan')
  const menunggu = [
    ...izinMenunggu.map((r) => ({
      key: `izin-${r.kode}`, nama: r.nama || r.karyawan, judul: `${r.jenis} · ${tglPendek(r.mulai)} – ${tglPendek(r.selesai)}`,
      alasan: r.alasan, to: '/sdm/pengajuan-cuti-izin-sakit',
    })),
    ...perjadinMenunggu.map((r) => ({
      key: `perjadin-${r.kode}`, nama: r.nama || r.karyawan, judul: `Perjalanan dinas · ${r.tujuan}`,
      alasan: `${tglPendek(r.berangkat)} – ${tglPendek(r.kembali)}`, to: '/sdm/perjalanan-dinas',
    })),
  ]

  const batasKontrak = tambahHari(tanggal, HARI_KONTRAK)
  const kontrak = gajiOk
    ? data.gaji.rows
        .filter((r) => r.pkwt_akhir && r.pkwt_akhir >= tanggal && r.pkwt_akhir <= batasKontrak)
        .sort((a, b) => a.pkwt_akhir.localeCompare(b.pkwt_akhir))
    : []

  const aktivitas = absen
    .flatMap((r) => [
      r.jam_masuk && { key: `${r.karyawan}-in`, waktu: r.jam_masuk, nama: r.nama || r.karyawan, judul: 'Check in', detail: r.terlambat ? 'Terlambat' : 'Tepat waktu' },
      r.jam_pulang && { key: `${r.karyawan}-out`, waktu: r.jam_pulang, nama: r.nama || r.karyawan, judul: 'Check out', detail: r.pulang_cepat ? 'Pulang sebelum 17.00' : 'Sesuai jadwal' },
    ])
    .filter(Boolean)
    .sort((a, b) => new Date(b.waktu) - new Date(a.waktu))
    .slice(0, 10)

  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <div className="page-head">
        <h2>{sub.label}</h2>
        <span className="muted">{tglPanjang(tanggal)}</span>
      </div>

      <div className="dash-kartu">
        <div className="card dash-stat">
          <span className="dash-label">Total Karyawan</span>
          <strong className="dash-nilai">{data.karyawan.ok || data.gaji.ok ? totalKaryawan : '–'}</strong>
          {!data.karyawan.ok && data.karyawan.error && <small className="muted">{data.karyawan.error}</small>}
        </div>
        <div className="card dash-stat">
          <span className="dash-label">Hadir Hari Ini</span>
          <strong className="dash-nilai">{data.absensi.ok ? hadir : '–'}</strong>
          <small className="muted">{data.absensi.ok ? `dari ${totalKaryawan} karyawan` : 'Hanya Admin & Manajer SDM'}</small>
        </div>
        <div className="card dash-stat">
          <span className="dash-label">Pengajuan Pending</span>
          <strong className="dash-nilai">{data.izin.ok && data.perjadin.ok ? izinMenunggu.length + perjadinMenunggu.length : '–'}</strong>
          <small className="muted">{`${izinMenunggu.length} cuti-izin-sakit · ${perjadinMenunggu.length} perjalanan dinas`}</small>
        </div>
        <div className="card dash-stat">
          <span className="dash-label">Total Gaji Periode Ini</span>
          <strong className="dash-nilai">{data.periode.ok && data.periode.total ? <Rupiah value={data.periode.total.gaji_bersih} /> : '–'}</strong>
          <small className="muted">{data.periode.ok ? `Gaji bersih ${namaBulanIni(tanggal)}` : data.periode.error}</small>
        </div>
      </div>

      <div className="dash-grid">
        <div className="card table-card dash-absensi">
          <div className="dash-panel-head">
            <h3>Absensi Hari Ini</h3>
            <span className="pill ok">{data.absensi.ok ? `${absen.length} catatan` : '–'}</span>
          </div>
          {!data.absensi.ok ? (
            <div className="dash-kosong muted">{data.absensi.error}</div>
          ) : absen.length === 0 ? (
            <div className="dash-kosong muted">Belum ada absensi hari ini.</div>
          ) : (
            <div className="table-wrap dash-scroll">
              <table>
                <thead>
                  <tr>
                    <th>Karyawan</th>
                    <th>Check In</th>
                    <th>Check Out</th>
                    <th>Status</th>
                    <th>Keterangan</th>
                  </tr>
                </thead>
                <tbody>
                  {absen.map((r) => (
                    <tr key={r.karyawan}>
                      <td>
                        <strong>{r.nama || r.karyawan}</strong>
                        <div className="muted dash-kode">{r.karyawan}</div>
                      </td>
                      <td className="num">{jam(r.jam_masuk)}</td>
                      <td className="num">{jam(r.jam_pulang)}</td>
                      <td>{r.jam_pulang ? <span className="pill off">Pulang</span> : <span className="pill ok">Hadir</span>}</td>
                      <td>
                        {r.jam_masuk && (r.terlambat ? <span className="pill warn">Terlambat</span> : <span className="pill ok">Tepat waktu</span>)}
                        {r.pulang_cepat && <span className="muted dash-kode"> · Pulang cepat</span>}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </div>

        <div className="dash-samping">
          <div className="card dash-panel">
            <div className="dash-panel-head">
              <h3>Menunggu Persetujuan</h3>
              <span className="pill warn">{menunggu.length}</span>
            </div>
            {!data.izin.ok || !data.perjadin.ok ? (
              <p className="muted dash-kosong">{data.izin.error || data.perjadin.error}</p>
            ) : menunggu.length === 0 ? (
              <p className="muted dash-kosong">Tidak ada pengajuan yang menunggu.</p>
            ) : (
              <ul className="dash-daftar">
                {menunggu.map((m) => (
                  <li key={m.key}>
                    <div>
                      <strong>{m.nama}</strong>
                      <div className="muted">{m.judul}</div>
                      <div className="muted dash-kode">{m.alasan}</div>
                    </div>
                    <Link className="btn-small" to={m.to}>Buka</Link>
                  </li>
                ))}
              </ul>
            )}
          </div>

          <div className="card dash-panel">
            <div className="dash-panel-head">
              <h3>Kontrak Akan Berakhir</h3>
              <span className="pill warn">{`${HARI_KONTRAK} hari`}</span>
            </div>
            {!gajiOk ? (
              <p className="muted dash-kosong">{data.gaji.error}</p>
            ) : kontrak.length === 0 ? (
              <p className="muted dash-kosong">Tidak ada kontrak yang akan berakhir dalam {HARI_KONTRAK} hari.</p>
            ) : (
              <ul className="dash-daftar">
                {kontrak.map((k) => (
                  <li key={k.kode}>
                    <div>
                      <strong>{k.nama}</strong>
                      <div className="muted">{k.jabatan || k.departemen || '–'}</div>
                    </div>
                    <div className="dash-kanan">
                      <span>{tglPendek(k.pkwt_akhir)}</span>
                      <div className="muted dash-kode">{`${Math.round((Date.parse(`${k.pkwt_akhir}T00:00:00Z`) - Date.parse(`${tanggal}T00:00:00Z`)) / 86400000)} hari lagi`}</div>
                    </div>
                  </li>
                ))}
              </ul>
            )}
          </div>

          <div className="card dash-panel">
            <div className="dash-panel-head">
              <h3>Aktivitas Terbaru</h3>
            </div>
            {!data.absensi.ok ? (
              <p className="muted dash-kosong">{data.absensi.error}</p>
            ) : aktivitas.length === 0 ? (
              <p className="muted dash-kosong">Belum ada aktivitas hari ini.</p>
            ) : (
              <ul className="dash-daftar dash-aktivitas">
                {aktivitas.map((a) => (
                  <li key={a.key}>
                    <div>
                      <strong>{a.nama}</strong>
                      <div className="muted">{a.judul} · {a.detail}</div>
                    </div>
                    <span className="muted dash-kode">{jam(a.waktu)}</span>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </div>
      </div>
    </section>
  )
}
