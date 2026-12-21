import { useLocation, useSearchParams } from 'react-router-dom'
import FormPengajuanIsi from '../components/FormPengajuanIsi'

// Form Pengajuan Pinjaman (halaman). Isinya ada di FormPengajuanIsi, yang juga dipakai popup Lengkapi di Daftar Pengajuan.
export default function FormPengajuanPage({ menu, sub }) {
  const [params, setParams] = useSearchParams()
  const location = useLocation()
  const kode = params.get('kode') || ''
  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <h2>{sub.label}</h2>
      <FormPengajuanIsi
        kode={kode}
        dariSimulasi={location.state?.snapshot ?? null}
        onKodeBaru={(k) => setParams({ kode: k }, { replace: true })}
        onSelesai={() => setParams({}, { replace: true })}
      />
    </section>
  )
}
