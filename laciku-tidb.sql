-- LaciKu | Inisialisasi skema TiDB Cloud
-- Jalankan seluruh skrip dalam satu sesi SQL Editor.
-- Tidak menghapus data, mengubah tabel lama, atau membuat akun bawaan.
-- Jika database sudah disediakan dan akun tidak memiliki izin CREATE DATABASE,
-- lewati perintah CREATE DATABASE dan pilih database tujuan dengan USE.

CREATE DATABASE IF NOT EXISTS `laciku`
  CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
USE `laciku`;

-- Akun dan profil SDM. GORM memetakan field NIP ke kolom n_ip.
-- NIP, tanggal profil, dan nomor telepon disimpan sebagai teks seperti di aplikasi.
CREATE TABLE IF NOT EXISTS `users` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(255) NOT NULL,
  `email` VARCHAR(254) NOT NULL,
  `hash` VARBINARY(255) NOT NULL,
  `role` VARCHAR(32) NOT NULL DEFAULT 'Pembaca',
  `address` TEXT,
  `phone` VARCHAR(40) NOT NULL DEFAULT '',
  `position` VARCHAR(255) NOT NULL DEFAULT '',
  `school` VARCHAR(255) NOT NULL DEFAULT '',
  `birth` VARCHAR(10) NOT NULL DEFAULT '',
  `n_ip` VARCHAR(32) NOT NULL DEFAULT '',
  `asn` VARCHAR(32) NOT NULL DEFAULT '',
  `job_desk` TEXT,
  `share_personal` BOOLEAN NOT NULL DEFAULT FALSE,
  `photo` MEDIUMBLOB,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_users_email` (`email`)
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `sessions` (
  `token` CHAR(64) NOT NULL,
  `user_id` BIGINT UNSIGNED NOT NULL,
  `until` DATETIME(6) NOT NULL,
  PRIMARY KEY (`token`),
  KEY `idx_sessions_user_id` (`user_id`),
  KEY `idx_sessions_until` (`until`)
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- Identitas sekolah menggunakan baris dengan id = 1.
CREATE TABLE IF NOT EXISTS `schools` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `name` VARCHAR(255) NOT NULL,
  `npsn` VARCHAR(16) NOT NULL DEFAULT '',
  `principal` VARCHAR(255) NOT NULL DEFAULT '',
  `address` TEXT,
  `phone` VARCHAR(40) NOT NULL DEFAULT '',
  `email` VARCHAR(254) NOT NULL DEFAULT '',
  `logo` MEDIUMBLOB,
  `has_logo` BOOLEAN NOT NULL DEFAULT FALSE,
  `updated_at` DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  PRIMARY KEY (`id`)
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- deleted_at terisi saat arsip masuk Sampah. Kode tetap unik sampai dihapus permanen.
-- Kolom data mengikuti model lokal. Batas ukuran baris TiDB tetap berlaku.
CREATE TABLE IF NOT EXISTS `archives` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `title` VARCHAR(512) NOT NULL,
  `category` VARCHAR(100) NOT NULL,
  `date` CHAR(10) NOT NULL,
  `note` TEXT,
  `filename` VARCHAR(512) NOT NULL,
  `owner` VARCHAR(255) NOT NULL,
  `code` VARCHAR(255) NOT NULL,
  `data` LONGBLOB,
  `updated_at` DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `deleted_at` DATETIME(6) NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE KEY `idx_archives_code` (`code`),
  KEY `idx_archives_deleted_at` (`deleted_at`),
  KEY `idx_archives_recent` (`deleted_at`, `updated_at`),
  KEY `idx_archives_category` (`category`, `date`)
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- Riwayat aktivitas dan sumber notifikasi. recipient = 0 berarti tanpa penerima khusus.
CREATE TABLE IF NOT EXISTS `activities` (
  `id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
  `created_at` DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `actor_id` BIGINT UNSIGNED NOT NULL,
  `actor` VARCHAR(255) NOT NULL,
  `action` VARCHAR(255) NOT NULL,
  `subject` TEXT,
  `public` BOOLEAN NOT NULL DEFAULT FALSE,
  `recipient` BIGINT UNSIGNED NOT NULL DEFAULT 0,
  PRIMARY KEY (`id`),
  KEY `idx_activities_public` (`public`, `id`),
  KEY `idx_activities_recipient` (`recipient`, `id`)
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

CREATE TABLE IF NOT EXISTS `inbox_states` (
  `user_id` BIGINT UNSIGNED NOT NULL,
  `last_read` BIGINT UNSIGNED NOT NULL DEFAULT 0,
  PRIMARY KEY (`user_id`)
) DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;

-- Hasil yang diharapkan adalah enam nama tabel.
SELECT TABLE_NAME AS tabel
FROM information_schema.TABLES
WHERE TABLE_SCHEMA = DATABASE()
  AND TABLE_NAME IN ('users','sessions','schools','archives','activities','inbox_states')
ORDER BY TABLE_NAME;
