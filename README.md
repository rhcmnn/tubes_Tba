#  Tugas Besar Mata Kuliah Teori Bahasa dan Automata  
#             Universitas Telkom Surabaya             
Penjelasan masing-masing file:

dfa.go — Mendefinisikan tipe token (Variable, Integer, AssignOp, ArithOp, Delimiter, Invalid) serta fungsi transisi dan validasi DFA untuk mengenali setiap jenis token.

main.go — Menjalankan program utama yang membaca baris input, memecah teks menjadi token, lalu menampilkan hasil klasifikasi tiap token.

splitter.go — Memecah string input menjadi daftar token berdasarkan karakter whitespace dan operator/delimiter satu karakter (=, +, -, *, /, (, ), ;).

example.cpp — File contoh kode/ekspresi C++ yang digunakan sebagai bahan uji.


# DFA untuk Potongan Kode C++

Proyek tugas besar mata kuliah Teori Bahasa dan Automata. Program ini ditulis dengan Go dan berfungsi mengecek apakah sebuah potongan kode C++ sederhana valid atau tidak, memakai beberapa DFA sekaligus (Multi-DFA). Setiap token yang ditemukan akan ditampilkan beserta jenisnya.

## Cara Menjalankan

Pastikan Go sudah terpasang, lalu buka terminal di folder project (yang ada `main.go`-nya).

```bash
go run .
```

Perintah di atas akan membaca file `example.cpp`.

> Cek: kalau programmu bisa menerima nama file lewat argumen, tambahkan contoh seperti `go run . testcases/acc.cpp`. Kalau belum bisa, hapus bagian ini.

## Contoh Output

Untuk kode yang valid:

```
=== Hasil Pengecekan File: example.cpp ===
1. a      -> Variable
2. =      -> AssignOp
3. 10     -> Integer
4. ;      -> Delimiter
...
Status File: DITERIMA (semua token valid)
```

Untuk kode yang mengandung token tidak dikenal:

```
=== Hasil Pengecekan File: example.cpp ===
1. #include   -> Invalid
2. <iostream> -> Invalid
...
Status File: DITOLAK (ditemukan TokenInvalid)
```

## Cara Kerja Program

Prosesnya ada dua tahap:

1. **Splitter** (`splitter.go`): memecah isi file menjadi potongan-potongan string. Spasi dan baris baru dibuang, sedangkan simbol seperti `( ) ; = + - * /` selalu dipisah sebagai token sendiri meskipun menempel dengan karakter lain.
2. **Multi-DFA** (`dfa.go`): setiap string dicocokkan ke beberapa DFA secara berurutan. DFA pertama yang menerima string menentukan jenis tokennya. Jika tidak ada satu pun yang menerima, token ditandai `Invalid`.

Tabel transisi tiap DFA dibuat manual, tanpa memakai regex.

| Urutan | DFA | Mengenali | Jenis Token |
|---|---|---|---|
| 1 | dfaVariable | diawali huruf atau `_`, diikuti huruf, angka, atau `_` | Variable |
| 2 | dfaInteger | satu angka atau lebih | Integer |
| 3 | dfaAssignOp | `=` | AssignOp |
| 4 | dfaArithOp | `+` `-` `*` `/` | ArithOp |
| 5 | dfaDelimiter | `(` `)` `;` | Delimiter |

Sebuah file dinyatakan **DITERIMA** jika semua tokennya dikenali, dan **DITOLAK** jika ada minimal satu token `Invalid`.

## Struktur Folder

| File / Folder | Keterangan |
|---|---|
| `main.go` | Titik masuk program, membaca file dan menampilkan hasil |
| `splitter.go` | Fungsi pemecah string (tahap 1) |
| `dfa.go` | Definisi kelima DFA dan fungsi Multi-DFA (tahap 2) |
| `go.mod` | Konfigurasi module Go |
| `testcases/` | Contoh file input (`acc.cpp` untuk yang diterima, `rej.cpp` untuk yang ditolak) |
| `docs/` | Dokumen laporan: `rancangan_dfa.pdf` dan `hasil_run.pdf` |

## Hasil Pengujian

| File | Hasil |
|---|---|
| `testcases/acc.cpp` | DITERIMA, semua token valid |


## 👥 Author

| Nama | GitHub |
| --- | --- |
| Aminur Rochmman  | [commitrahh](https://github.com/commitrahh) |
| Rheinhardt Aylla Irawan | [rheinhrdt](https://github.com/rheinhrdt) |
| Andi Raja Rasikh Yuddin | [a-ndir](https://github.com/a-ndir) |

Mahasiswa S1 Informatika, Telkom University.
| `testcases/rej.cpp` | DITOLAK, ada token `Invalid` |

Catatan: karena DFA belum punya aturan untuk keyword, kata seperti `int` dan `return` dikenali sebagai `Variable`. Simbol seperti `{`, `}`, dan `#include` belum didukung sehingga dianggap `Invalid`.
