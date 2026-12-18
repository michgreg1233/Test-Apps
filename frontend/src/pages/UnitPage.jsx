import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { api } from '../api'
import FotoBukti from '../components/FotoBukti'

// Halaman satu unit barang, dibuka saat QR code-nya di-scan. Menampilkan lokasi unit.
export default function UnitPage() {
  const { kode } = useParams()
  const [state, setState] = useState({ loading: true, data: null, error: '' })

  useEffect(() => {
    let alive = true
    api
      .saranaDetailUnit(kode)
      .then((d) => alive && setState({ loading: false, data: d, error: '' }))
      .catch((e) => alive && setState({ loading: false, data: null, error: e.message }))
    return () => {
      alive = false
    }
  }, [kode])

  const { data, error, loading } = state

  return (
    <section>
      <div className="breadcrumb">SDM / Sarana Prasarana / Unit {kode}</div>
      <h2>Unit Barang</h2>
      {loading && <div className="card empty" role="status">Memuat data…</div>}
      {error && <div className="alert" role="alert">{error}</div>}
      {data && (
        <div className="card">
          <div className="detail-section">
            <dl>
              <dt>Kode Unit</dt>
              <dd>{data.unit.kode}</dd>
              <dt>Nama Barang</dt>
              <dd>{data.barang.nama} ({data.barang.kode})</dd>
              <dt>Departemen Terkait</dt>
              <dd>{data.barang.departemen || '–'}</dd>
              <dt>Satuan</dt>
              <dd>{data.barang.satuan || '–'}</dd>
            </dl>
          </div>
          <div className="detail-section">
            <h4>Lokasi</h4>
            <p className="unit-lokasi">{data.unit.lokasi}</p>
          </div>
          <div className="detail-section">
            <h4>Foto Bukti</h4>
            <FotoBukti key={data.unit.kode} kode={data.unit.kode} bisaUbah={data.bisa_kelola} />
          </div>
        </div>
      )}
    </section>
  )
}
