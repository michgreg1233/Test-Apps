import { formatCell, groupFields } from '../format.jsx'
import Modal from './Modal'

function ProdukTable({ list }) {
  if (!list?.length) return '–'
  return (
    <table className="mini">
      <thead>
        <tr><th>Produk</th><th className="num">Usia masuk min.</th><th className="num">Usia lunas maks.</th><th className="num">Maks tenor</th></tr>
      </thead>
      <tbody>
        {list.map((p) => (
          <tr key={p.produk}>
            <td>{p.produk}</td>
            <td className="num">{p.usia_masuk} th</td>
            <td className="num">{p.usia_lunas} th</td>
            <td className="num">{p.maks_tenor ? `${p.maks_tenor} bln` : '–'}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}

const TYPE = { pct: 'pct', rupiah: 'rupiah', int: 'number', produk: 'produk', multi: 'list' }

// Menampilkan semua kolom satu baris data, dikelompokkan seperti form.
export default function DetailModal({ form, row, onClose }) {
  return (
    <Modal
      title={`Detail ${form.title} ${row.kode}`}
      onClose={onClose}
      wide
      footer={<button type="button" className="btn-outline" onClick={onClose}>Tutup</button>}
    >
      {groupFields(form.fields).map((g, i) => (
        <section key={i} className="detail-section">
          {g.title && <h4>{g.title}</h4>}
          <dl>
            {g.fields.map((f) => (
              <div key={f.key} className={f.type === 'produk' ? 'full' : ''}>
                <dt>{f.label}</dt>
                <dd>
                  {f.type === 'produk' ? <ProdukTable list={row[f.key]} /> : formatCell(row[f.key], TYPE[f.type])}
                  {f.unit && row[f.key] != null && ` ${f.unit}`}
                </dd>
              </div>
            ))}
          </dl>
        </section>
      ))}
    </Modal>
  )
}
