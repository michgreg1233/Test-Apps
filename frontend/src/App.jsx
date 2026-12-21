import { BrowserRouter, Navigate, Route, Routes } from 'react-router-dom'
import { canView, homePath } from './access'
import { AuthProvider, useAuth } from './AuthContext'
import Layout from './components/Layout'
import RequireAuth from './components/RequireAuth'
import { MENU, pathOf } from './menu'
import AbsensiPage from './pages/AbsensiPage'
import DashboardSdmPage from './pages/DashboardSdmPage'
import Login from './pages/Login'
import NoAccess from './pages/NoAccess'
import NotFound from './pages/NotFound'
import Placeholder from './pages/Placeholder'
import ProfilSaya from './pages/ProfilSaya'
import SaranaPage from './pages/SaranaPage'
import UnitPage from './pages/UnitPage'
import SdmGajiPage from './pages/SdmGajiPage'
import SlipSayaPage from './pages/SlipSayaPage'
import SdmPeriodeGajiPage from './pages/SdmPeriodeGajiPage'
import SdmIzinPage from './pages/SdmIzinPage'
import SdmPerjadinPage from './pages/SdmPerjadinPage'
import SdmLemburPage from './pages/SdmLemburPage'
import DaftarSlikPage from './pages/DaftarSlikPage'
import DaftarApprovalPage from './pages/DaftarApprovalPage'
import DaftarCheckerAkadPage from './pages/DaftarCheckerAkadPage'
import DaftarVerifikasiPage from './pages/DaftarVerifikasiPage'
import DaftarKomitePage from './pages/DaftarKomitePage'
import PelengkapanPage from './pages/PelengkapanPage'
import PengajuanDitolakPage from './pages/PengajuanDitolakPage'
import DashboardOperasionalPage from './pages/DashboardOperasionalPage'
import SimulasiPage from './pages/SimulasiPage'
import FormPengajuanPage from './pages/FormPengajuanPage'
import TablePage from './pages/TablePage'

// Halaman awal tergantung role (mis. Keuangan → Dashboard Keuangan).
function Home() {
  const { user } = useAuth()
  return <Navigate to={homePath(user)} replace />
}

// Membuka /menu langsung → submenu pertama yang boleh dibuka.
function MenuHome({ menu }) {
  const { user } = useAuth()
  const sub = menu.submenus.find((s) => !s.aksi && canView(user, menu, s))
  return sub ? <Navigate to={pathOf(menu, sub)} replace /> : <NoAccess />
}

// Halaman submenu, dijaga sesuai hak akses role.
function SubPage({ menu, sub }) {
  const { user } = useAuth()
  if (!canView(user, menu, sub)) return <NoAccess />
  if (sub.page === 'profil-saya') return <ProfilSaya menu={menu} sub={sub} />
  if (sub.page === 'simulasi') return <SimulasiPage menu={menu} sub={sub} />
  if (sub.page === 'form-pengajuan') return <FormPengajuanPage menu={menu} sub={sub} />
  if (sub.page === 'absensi') return <AbsensiPage menu={menu} sub={sub} />
  if (sub.page === 'dashboard-sdm') return <DashboardSdmPage menu={menu} sub={sub} />
  if (sub.page === 'sarana') return <SaranaPage menu={menu} sub={sub} />
  if (sub.page === 'sdm-izin') return <SdmIzinPage menu={menu} sub={sub} />
  if (sub.page === 'sdm-perjadin') return <SdmPerjadinPage menu={menu} sub={sub} />
  if (sub.page === 'sdm-lembur') return <SdmLemburPage menu={menu} sub={sub} />
  if (sub.page === 'daftar-slik') return <DaftarSlikPage menu={menu} sub={sub} />
  if (sub.page === 'daftar-verifikasi') return <DaftarVerifikasiPage menu={menu} sub={sub} />
  if (sub.page === 'daftar-komite') return <DaftarKomitePage menu={menu} sub={sub} />
  if (sub.page === 'pelengkapan') return <PelengkapanPage menu={menu} sub={sub} />
  if (sub.page === 'daftar-approval') return <DaftarApprovalPage menu={menu} sub={sub} />
  if (sub.page === 'checker-akad') return <DaftarCheckerAkadPage menu={menu} sub={sub} />
  if (sub.page === 'slik-ditolak')return <PengajuanDitolakPage menu={menu} sub={sub} tahap="slik" />
  if (sub.page === 'approval-ditolak') return <PengajuanDitolakPage menu={menu} sub={sub} tahap="approval" />
  if (sub.page === 'pending-verifikasi') return <PengajuanDitolakPage menu={menu} sub={sub} tahap="pending" />
  if (sub.page === 'dashboard-operasional') return <DashboardOperasionalPage menu={menu} sub={sub} />
  if (sub.page === 'sdm-gaji') return <SdmGajiPage menu={menu} sub={sub} />
  if (sub.page === 'sdm-periode-gaji') return <SdmPeriodeGajiPage menu={menu} sub={sub} />
  if (sub.page === 'slip-saya') return <SlipSayaPage menu={menu} sub={sub} />
  if (sub.table) return <TablePage key={sub.table} menu={menu} sub={sub} />
  return <Placeholder menu={menu} sub={sub} />
}

export default function App() {
  return (
    <AuthProvider>
      <BrowserRouter basename={import.meta.env.BASE_URL.replace(/\/$/, '')}>
        <Routes>
          <Route path="/login" element={<Login />} />
          <Route
            element={
              <RequireAuth>
                <Layout />
              </RequireAuth>
            }
          >
            <Route index element={<Home />} />
            <Route path="/tanpa-akses" element={<NoAccess />} />
            {MENU.map((menu) => [
              <Route key={menu.key} path={`/${menu.key}`} element={<MenuHome menu={menu} />} />,
              ...menu.submenus.filter((sub) => !sub.aksi).map((sub) => (
                <Route
                  key={`${menu.key}-${sub.key}`}
                  path={pathOf(menu, sub)}
                  element={<SubPage key={`${menu.key}-${sub.key}`} menu={menu} sub={sub} />}
                />
              )),
            ])}
            {/* Halaman unit sarana prasarana, dibuka saat QR code di-scan. */}
            <Route path="/sdm/sarana-prasarana/unit/:kode" element={<UnitPage />} />
            <Route path="*" element={<NotFound />} />
          </Route>
        </Routes>
      </BrowserRouter>
    </AuthProvider>
  )
}
