# LaciKu — arsip sekolah dasar

## Memulai di Windows

1. Jalankan **laciku.exe** di folder yang dapat ditulisi. Biarkan jendela server terbuka.
2. Buka [LaciKu](http://127.0.0.1:8080) di browser komputer yang sama. Jika server sudah berjalan, cukup buka tautan tersebut.
3. Klik **Masuk**, lalu buat akun **Superadmin** pertama dengan nama, sekolah, email, dan kata sandi. Tidak ada kata sandi bawaan. Simpan kata sandi dengan baik karena belum ada fitur pemulihan mandiri.
4. Buka **Profil Saya** untuk melihat detail akun. Pilih **Edit Profil** untuk melengkapi data dan foto JPG atau PNG di jendela pop-up. Tekan **Simpan Profil** untuk memperbarui data atau **Batal** untuk membuang perubahan. NIP disimpan sebagai teks agar angka nol di depan tetap ada.
5. Di **Pengguna**, pilih **Edit** untuk memperbarui nama, sekolah, atau email masuk. Pilih **Ganti Password** dan masukkan kata sandi saat ini serta kata sandi baru dua kali. Perubahan mengakhiri sesi lain pada akun tersebut. Superadmin juga dapat membuat akun, mengubah peran akun lain melalui Edit, dan mengatur ulang password pengguna lain. Reset mengakhiri semua sesi akun tujuan.
6. Pilih **Tambah Arsip**, isikan nomor unik, tanggal dan kategori, lalu lampirkan satu PDF, JPG, atau PNG. Di kolom Aksi, ikon mata membuka detail dan pratinjau, pensil membuka formulir edit, dan tempat sampah membuka konfirmasi hapus. Saat mengedit, kosongkan unggahan untuk mempertahankan berkas lama.
7. Gunakan panah ganda di samping logo untuk melipat atau memperluas sidebar. Browser mengingat pilihan Anda.

## Profil SDM dan Job Desk

Di **Profil Saya → Edit Profil**, isi **Status / Jabatan**, **Job Desk** (pekerjaan dan tanggung jawab saat ini), serta foto. Tekan **Simpan Profil**. Perubahan akan muncul saat membuka kembali **Profil SDM**.

Galeri menampilkan semua akun yang terdaftar di aplikasi. Jika ada guru atau staf yang belum terdaftar, Superadmin dapat membuat akun lewat **Pengguna → Tambah Pengguna**. Nama kepala sekolah pada Identitas Sekolah saja tidak membuat akun baru. Isi jabatan Kepala Sekolah atau gunakan nama lengkap yang sama dengan kolom kepala sekolah di Identitas Sekolah agar profilnya tampil di awal. Akun yang jabatannya belum diisi masuk filter Staf. Foto kosong diganti inisial.

Cari nama, jabatan atau isi Job Desk, lalu klik kartu untuk membuka detail. Galeri hanya tersedia setelah login. Pemilik akun dan Superadmin dapat membuka profil lengkap. Untuk pengguna lain, tampilan awal hanya memuat foto, nama, sekolah, jabatan, status ASN dan Job Desk. Jika ingin memperlihatkan rincian pribadi kepada seluruh pengguna yang masuk, aktifkan **Bagikan detail pribadi di Profil SDM** di Edit Profil. Nonaktifkan kembali untuk membatasi akses.

## Kompresi otomatis

Foto profil di atas 2 MB dan gambar arsip di atas 15 MB otomatis diubah menjadi JPG berukuran lebih kecil di browser. Resolusi atau kualitas gambar bisa berkurang. Simpan berkas asli jika diperlukan. PDF hingga 50 MB diterima. Server mencoba memampatkan PDF di atas 15 MB dengan gzip dan menyimpan hasilnya jika lebih kecil. Unduhan mengembalikan PDF asli secara utuh.

## Administrasi dan notifikasi

- **Unggah banyak berkas** melalui Tambah Arsip. Pilih beberapa file sekaligus dengan Ctrl atau Shift. Setiap berkas menjadi arsip tersendiri. Nama awal diambil dari nama berkas. Jika kode diisi sebelum memilih berkas, aplikasi menambahkan akhiran -1, -2 dan seterusnya. Periksa dan sesuaikan judul serta kode per baris. Tanggal, kategori dan catatan berlaku untuk seluruh unggahan. Baris yang berhasil tetap tersimpan bila baris lain gagal. Perbaiki kode lalu unggah ulang baris yang gagal tanpa menutup dialog.
- **Notifikasi** dibuka melalui lonceng di bagian atas. Layar ini menampilkan 50 pemberitahuan terakhir tentang arsip, identitas sekolah dan akun sendiri. Jumlah belum dibaca diperbarui setiap 30 detik saat tab aktif. Tombol Tandai semua dibaca berlaku hanya untuk akun Anda, termasuk notifikasi lebih lama.
- **Sampah** menyimpan arsip dan berkas tanpa batas waktu. Pilih Pulihkan untuk mengembalikan arsip ke kategori asal. Kode arsip tetap dicadangkan di Sampah. Hapus permanen tidak dapat dibatalkan.
- **Riwayat Aktivitas** mencatat waktu, pelaku dan tindakan sejak pembaruan ini. Cari berdasarkan nama, tindakan, judul atau kode. Riwayat mencakup aktivitas akun, perubahan arsip, unduhan, dan perubahan identitas sekolah.
- **Identitas Sekolah** menyimpan nama, NPSN, kepala sekolah, alamat, telepon, email dan logo sekolah. Nama dan logo muncul di bagian atas setelah masuk. Asal sekolah di profil pribadi tetap terpisah.

## Akses

| Peran | Hak akses |
| --- | --- |
| Pembaca | Melihat, mencari, dan mengunduh semua arsip sekolah |
| Petugas | Semua akses Pembaca serta menambah dan mengedit arsip |
| Superadmin | Semua akses Petugas serta mengelola Sampah, riwayat aktivitas, identitas sekolah, akun dan peran |

Semua pengguna dapat mengedit profil pribadi dan membuka notifikasi. Sesi berlaku delapan jam. Klik ikon keluar di samping nama setelah selesai. Tampilan tamu menggunakan data contoh terpisah.

## Penyimpanan

Versi lokal ini untuk satu sekolah di satu komputer. Semua akun yang masuk dapat membaca seluruh arsip, termasuk kepegawaian. Batasi akun pada orang yang berwenang. Aplikasi tidak dibuka ke jaringan. Database SQLite tidak dienkripsi. Batasi akses ke folder aplikasi dan cadangan.

Untuk mencadangkan, hentikan server dengan Ctrl+C di jendela server atau akhiri proses laciku.exe melalui Task Manager jika berjalan di latar belakang. Salin **laciku.db** di sebelah aplikasi ke lokasi cadangan terlindungi. File tersebut juga memuat lampiran, foto, akun dan sesi. Untuk pemulihan, hentikan server dan simpan salinan database saat ini sebelum menggantinya dengan salinan cadangan. Jangan membagikan database bersama aplikasi.

## Vercel dan TiDB Cloud

Versi online menggunakan database terpisah dari SQLite lokal. Jalankan `laciku-tidb.sql` pada database TiDB sebelum deployment. Aplikasi tidak mengubah skema TiDB saat dijalankan.

1. Tetapkan `TIDB_DSN` sebagai Secret Production di Vercel dengan format `USER:PASSWORD@tcp(HOST:4000)/laciku?charset=utf8mb4&tls=true&parseTime=true`. Gunakan akun khusus aplikasi dengan akses baca dan tulis hanya ke database tersebut.
2. Tetapkan `LACIKU_SETUP_KEY` sebagai Secret Production acak minimal 24 karakter. Jangan menyimpan nilai rahasia dalam Git.
3. Deploy ulang. Buka **Masuk** dan gunakan kode aktivasi tersebut untuk mendaftarkan Superadmin pertama. Setelah akun dibuat, gunakan email dan kata sandi akun untuk masuk.
4. Batas unggahan online adalah 4 MB per dokumen. Gambar besar dikompres otomatis. Foto profil dan logo dibatasi 2 MB.

Jika `TIDB_DSN` tidak ada, backend online menggunakan `DATABASE_URL` atau `POSTGRES_URL` untuk PostgreSQL. Tanpa konfigurasi database, aplikasi online hanya menyediakan pratinjau.

## Pengembangan

Gunakan Go sesuai go.mod, Node.js 24, pnpm dan Chrome untuk pengujian. Dari direktori proyek jalankan perintah berikut di PowerShell setelah menghentikan server lama.

```powershell
pnpm.cmd install --frozen-lockfile
pnpm.cmd run build
go build -ldflags="-s -w" -o laciku.exe .
node test.mjs
.\laciku.exe
```

Backend Gin dan GORM menyematkan hasil build Vue 3 dan Tailwind CSS dalam executable. Bangun ulang frontend sebelum membangun ulang Go jika ada perubahan UI. Tes menggunakan SQLite dalam memori pada port 18081 dan menulis desktop.png serta mobile.png di direktori proyek. Untuk menentukan jalur database lain gunakan variabel lingkungan LACIKU_DB.

