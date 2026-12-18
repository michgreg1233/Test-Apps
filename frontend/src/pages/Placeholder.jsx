export default function Placeholder({ menu, sub }) {
  return (
    <section>
      <div className="breadcrumb">{menu.label} / {sub.label}</div>
      <h2>{sub.label}</h2>
      {sub.tebakan && (
        <div className="note">
          Submenu ini masih <b>usulan</b> dan belum dikonfirmasi oleh tim pusat.
        </div>
      )}
      <div className="card empty">
        Halaman <b>{sub.label}</b> belum dibuat. Isi halaman ini akan ditambahkan
        setelah kebutuhannya ditentukan.
      </div>
    </section>
  )
}
