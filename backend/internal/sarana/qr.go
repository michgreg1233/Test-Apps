package sarana

// Pembuat QR code sederhana (mode byte, koreksi galat level M, versi 1–10) tanpa
// library luar, supaya tidak menambah dependensi. Cukup untuk alamat halaman unit
// barang (maksimal 213 byte). Mengikuti ISO/IEC 18004.

import (
	"errors"
	"fmt"
	"strings"
)

// MaksTeksQR: panjang teks terbesar yang muat di versi 10 level M (mode byte).
const MaksTeksQR = 213

var ErrTeksQRTerlaluPanjang = errors.New("Teks QR terlalu panjang")

// Tabel level M per versi: jumlah codeword koreksi per blok dan susunan blok data.
type qrVersi struct {
	ecPerBlok int
	blok      [][2]int // {jumlah blok, codeword data per blok}
	align     []int
}

var versiM = []qrVersi{
	1:  {10, [][2]int{{1, 16}}, nil},
	2:  {16, [][2]int{{1, 28}}, []int{6, 18}},
	3:  {26, [][2]int{{1, 44}}, []int{6, 22}},
	4:  {18, [][2]int{{2, 32}}, []int{6, 26}},
	5:  {24, [][2]int{{2, 43}}, []int{6, 30}},
	6:  {16, [][2]int{{4, 27}}, []int{6, 34}},
	7:  {18, [][2]int{{4, 31}}, []int{6, 22, 38}},
	8:  {22, [][2]int{{2, 38}, {2, 39}}, []int{6, 24, 42}},
	9:  {22, [][2]int{{3, 36}, {2, 37}}, []int{6, 26, 46}},
	10: {26, [][2]int{{4, 43}, {1, 44}}, []int{6, 28, 50}},
}

func (v qrVersi) dataCW() int {
	n := 0
	for _, b := range v.blok {
		n += b[0] * b[1]
	}
	return n
}

// QR adalah matriks modul; Modul[y][x] true = hitam.
type QR struct {
	Ukuran int
	Modul  [][]bool
}

type qrBuilder struct {
	size   int
	mod    [][]bool
	fungsi [][]bool // modul pola tetap (tidak diisi data dan tidak di-mask)
}

func (b *qrBuilder) set(x, y int, hitam bool) {
	b.mod[y][x] = hitam
	b.fungsi[y][x] = true
}

// BuatQR mengubah teks menjadi QR code.
func BuatQR(teks string) (*QR, error) { return buatQR(teks, -1) }

// buatQR: paksaMask 0–7 memakai mask itu (untuk tes); -1 memilih penalti terkecil.
func buatQR(teks string, paksaMask int) (*QR, error) {
	data := []byte(teks)
	ver := 0
	for v := 1; v <= 10; v++ {
		ccBits := 8
		if v >= 10 {
			ccBits = 16
		}
		if 4+ccBits+8*len(data) <= versiM[v].dataCW()*8 {
			ver = v
			break
		}
	}
	if ver == 0 {
		return nil, ErrTeksQRTerlaluPanjang
	}
	info := versiM[ver]

	// 1. Bit stream: mode byte (0100), jumlah karakter, data, terminator, padding.
	var bits []bool
	tulis := func(val, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, (val>>i)&1 == 1)
		}
	}
	tulis(4, 4)
	if ver >= 10 {
		tulis(len(data), 16)
	} else {
		tulis(len(data), 8)
	}
	for _, c := range data {
		tulis(int(c), 8)
	}
	kapasitas := info.dataCW() * 8
	for i := 0; i < 4 && len(bits) < kapasitas; i++ {
		bits = append(bits, false)
	}
	for len(bits)%8 != 0 {
		bits = append(bits, false)
	}
	for pad := 0xEC; len(bits) < kapasitas; pad ^= 0xEC ^ 0x11 {
		tulis(pad, 8)
	}
	cw := make([]byte, len(bits)/8)
	for i, bit := range bits {
		if bit {
			cw[i/8] |= 1 << (7 - i%8)
		}
	}

	// 2. Bagi per blok, hitung Reed-Solomon, lalu selang-seling.
	gen := rsGenerator(info.ecPerBlok)
	var blokData, blokEC [][]byte
	pos := 0
	for _, g := range info.blok {
		for i := 0; i < g[0]; i++ {
			d := cw[pos : pos+g[1]]
			pos += g[1]
			blokData = append(blokData, d)
			blokEC = append(blokEC, rsSisa(d, gen))
		}
	}
	var akhir []byte
	maks := info.blok[len(info.blok)-1][1]
	for i := 0; i < maks; i++ {
		for _, d := range blokData {
			if i < len(d) {
				akhir = append(akhir, d[i])
			}
		}
	}
	for i := 0; i < info.ecPerBlok; i++ {
		for _, e := range blokEC {
			akhir = append(akhir, e[i])
		}
	}

	// 3. Pola tetap.
	size := ver*4 + 17
	b := &qrBuilder{size: size, mod: grid(size), fungsi: grid(size)}
	for i := 0; i < size; i++ {
		b.set(6, i, i%2 == 0)
		b.set(i, 6, i%2 == 0)
	}
	for _, p := range [][2]int{{3, 3}, {size - 4, 3}, {3, size - 4}} {
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				x, y := p[0]+dx, p[1]+dy
				if x < 0 || y < 0 || x >= size || y >= size {
					continue
				}
				d := max(abs(dx), abs(dy))
				b.set(x, y, d != 2 && d != 4)
			}
		}
	}
	n := len(info.align)
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			if (i == 0 && j == 0) || (i == 0 && j == n-1) || (i == n-1 && j == 0) {
				continue // bertumpuk dengan pola finder
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					b.set(info.align[i]+dx, info.align[j]+dy, max(abs(dx), abs(dy)) != 1)
				}
			}
		}
	}
	b.formatBits(0) // cadangkan area format
	if ver >= 7 {
		rem := ver
		for i := 0; i < 12; i++ {
			rem = (rem << 1) ^ ((rem >> 11) * 0x1F25)
		}
		vb := ver<<12 | rem
		for i := 0; i < 18; i++ {
			bit := (vb>>i)&1 == 1
			a, c := size-11+i%3, i/3
			b.set(a, c, bit)
			b.set(c, a, bit)
		}
	}

	// 4. Isi data secara zig-zag dari kanan bawah.
	i := 0
	for kanan := size - 1; kanan >= 1; kanan -= 2 {
		if kanan == 6 {
			kanan = 5
		}
		for vert := 0; vert < size; vert++ {
			for j := 0; j < 2; j++ {
				x := kanan - j
				naik := (kanan+1)&2 == 0
				y := vert
				if naik {
					y = size - 1 - vert
				}
				if b.fungsi[y][x] || i >= len(akhir)*8 {
					continue
				}
				b.mod[y][x] = (akhir[i/8]>>(7-i%8))&1 == 1
				i++
			}
		}
	}

	// 5. Pilih mask dengan penalti terkecil.
	terbaik, skor := 0, -1
	for m := 0; m < 8; m++ {
		b.mask(m)
		b.formatBits(m)
		if p := b.penalti(); skor < 0 || p < skor {
			terbaik, skor = m, p
		}
		b.mask(m) // XOR lagi = kembali seperti semula
	}
	if paksaMask >= 0 {
		terbaik = paksaMask
	}
	b.mask(terbaik)
	b.formatBits(terbaik)
	return &QR{Ukuran: size, Modul: b.mod}, nil
}

func grid(n int) [][]bool {
	g := make([][]bool, n)
	for i := range g {
		g[i] = make([]bool, n)
	}
	return g
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// formatBits menulis level koreksi (M = 00) dan nomor mask beserta BCH-nya.
func (b *qrBuilder) formatBits(mask int) {
	data := 0<<3 | mask
	rem := data
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	bits := (data<<10 | rem) ^ 0x5412
	bit := func(i int) bool { return (bits>>i)&1 == 1 }
	s := b.size
	for i := 0; i <= 5; i++ {
		b.set(8, i, bit(i))
	}
	b.set(8, 7, bit(6))
	b.set(8, 8, bit(7))
	b.set(7, 8, bit(8))
	for i := 9; i < 15; i++ {
		b.set(14-i, 8, bit(i))
	}
	for i := 0; i < 8; i++ {
		b.set(s-1-i, 8, bit(i))
	}
	for i := 8; i < 15; i++ {
		b.set(8, s-15+i, bit(i))
	}
	b.set(8, s-8, true) // modul gelap tetap
}

func (b *qrBuilder) mask(m int) {
	for y := 0; y < b.size; y++ {
		for x := 0; x < b.size; x++ {
			if b.fungsi[y][x] {
				continue
			}
			var balik bool
			switch m {
			case 0:
				balik = (x+y)%2 == 0
			case 1:
				balik = y%2 == 0
			case 2:
				balik = x%3 == 0
			case 3:
				balik = (x+y)%3 == 0
			case 4:
				balik = (x/3+y/2)%2 == 0
			case 5:
				balik = x*y%2+x*y%3 == 0
			case 6:
				balik = (x*y%2+x*y%3)%2 == 0
			case 7:
				balik = ((x+y)%2+x*y%3)%2 == 0
			}
			if balik {
				b.mod[y][x] = !b.mod[y][x]
			}
		}
	}
}

// penalti menghitung skor 4 aturan penalti mask (makin kecil makin baik).
func (b *qrBuilder) penalti() int {
	s, p := b.size, 0
	at := func(x, y int, baris bool) bool {
		if baris {
			return b.mod[y][x]
		}
		return b.mod[x][y]
	}
	pola1 := []bool{true, false, true, true, true, false, true, false, false, false, false}
	pola2 := []bool{false, false, false, false, true, false, true, true, true, false, true}
	for _, baris := range []bool{true, false} {
		for y := 0; y < s; y++ {
			run := 1
			for x := 1; x < s; x++ {
				if at(x, y, baris) == at(x-1, y, baris) {
					run++
					if run == 5 {
						p += 3
					} else if run > 5 {
						p++
					}
				} else {
					run = 1
				}
			}
			for x := 0; x+11 <= s; x++ {
				c1, c2 := true, true
				for k := 0; k < 11; k++ {
					v := at(x+k, y, baris)
					c1 = c1 && v == pola1[k]
					c2 = c2 && v == pola2[k]
				}
				if c1 {
					p += 40
				}
				if c2 {
					p += 40
				}
			}
		}
	}
	hitam := 0
	for y := 0; y < s; y++ {
		for x := 0; x < s; x++ {
			if b.mod[y][x] {
				hitam++
			}
			if x+1 < s && y+1 < s {
				c := b.mod[y][x]
				if b.mod[y][x+1] == c && b.mod[y+1][x] == c && b.mod[y+1][x+1] == c {
					p += 3
				}
			}
		}
	}
	total := s * s
	k := (abs(hitam*20-total*10)+total-1)/total - 1
	return p + k*10
}

// Aritmetika GF(256) dengan polinom 0x11D untuk Reed-Solomon.
func gfKali(x, y byte) byte {
	var z byte
	for i := 7; i >= 0; i-- {
		hi := z >> 7
		z = z<<1 ^ hi*0x1D
		z ^= ((y >> i) & 1) * x
	}
	return z
}

func rsGenerator(derajat int) []byte {
	g := make([]byte, derajat)
	g[derajat-1] = 1
	root := byte(1)
	for i := 0; i < derajat; i++ {
		for j := range g {
			g[j] = gfKali(g[j], root)
			if j+1 < len(g) {
				g[j] ^= g[j+1]
			}
		}
		root = gfKali(root, 0x02)
	}
	return g
}

func rsSisa(data, gen []byte) []byte {
	out := make([]byte, len(gen))
	for _, d := range data {
		f := d ^ out[0]
		copy(out, out[1:])
		out[len(out)-1] = 0
		for i := range out {
			out[i] ^= gfKali(gen[i], f)
		}
	}
	return out
}

// SVG menghasilkan gambar QR (dengan margin 4 modul) sebagai SVG hitam putih.
func (q *QR) SVG() string {
	const tepi = 4
	n := q.Ukuran + 2*tepi
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges">`, n, n)
	fmt.Fprintf(&sb, `<rect width="%d" height="%d" fill="#fff"/><path fill="#000" d="`, n, n)
	for y := 0; y < q.Ukuran; y++ {
		for x := 0; x < q.Ukuran; x++ {
			if q.Modul[y][x] {
				fmt.Fprintf(&sb, "M%d %dh1v1h-1z", x+tepi, y+tepi)
			}
		}
	}
	sb.WriteString(`"/></svg>`)
	return sb.String()
}
