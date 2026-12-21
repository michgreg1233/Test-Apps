// Gaya tombol dan tab yang dipakai bersama (Daftar SLIK dan popup Lengkapi Pengajuan).
// Memakai token dari index.css; kelas btn-ghost belum punya gaya di index.css, jadi gayanya diberikan di sini.

// Tab: aktif memakai token hijau dan latar terang, mirip .bukti-tab di SdmPerjadinPage.
export const gayaTab = (aktif) => ({
  padding: '6px 12px',
  border: `1px solid ${aktif ? 'var(--green)' : 'var(--border-strong)'}`,
  borderRadius: 'var(--radius)',
  background: aktif ? 'var(--green-light)' : 'var(--surface)',
  color: aktif ? 'var(--green-darker)' : 'var(--text)',
  fontWeight: aktif ? 600 : 400,
  fontSize: '.88rem',
  cursor: 'pointer',
})

// Tombol sekunder.
export const gayaTombolSekunder = {
  display: 'inline-block',
  padding: '6px 12px',
  border: '1px solid var(--border-strong)',
  borderRadius: 'var(--radius)',
  background: 'var(--surface)',
  color: 'var(--green-darker)',
  font: 'inherit',
  fontSize: '.88rem',
  textDecoration: 'none',
  cursor: 'pointer',
}
