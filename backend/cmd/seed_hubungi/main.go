package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"pidiekab/internal/platform/sanitizer"
)

func main() {
	dbURL := os.Getenv("PIDIEKAB_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:admin@127.0.0.1:5432/pidiekab_dev?sslmode=disable"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer pool.Close()

	var adminID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM admin_users ORDER BY id ASC LIMIT 1`).Scan(&adminID); err != nil {
		log.Fatalf("failed to find admin user: %v", err)
	}

	var pageID int64
	err = pool.QueryRow(ctx, `
		INSERT INTO static_pages (page_key, created_at, updated_at)
		VALUES ('hubungi', NOW(), NOW())
		ON CONFLICT (page_key) DO UPDATE SET updated_at = NOW()
		RETURNING id
	`).Scan(&pageID)
	if err != nil {
		log.Fatalf("failed to upsert static_page hubungi: %v", err)
	}

	idHTML := sanitizer.SanitizeHTML(`
<div class="contact-page">
  <div class="contact-hero">
    <p class="contact-eyebrow">KOMUNIKASI &amp; KOLABORASI</p>
    <h2>Hubungi Kami</h2>
    <p>Kami terbuka untuk komunikasi, masukan koreksi data, kolaborasi liputan, serta kontribusi cerita mengenai sejarah, budaya, kuliner, dan potensi masyarakat Kabupaten Pidie.</p>
  </div>

  <div class="contact-grid">
    <section class="contact-card">
      <h3>Pemilik &amp; Pengelola Portal</h3>
      <p><strong>Raja Muchlisar</strong></p>
      <p>Portal <strong>pidiekab.web.id</strong> adalah media informasi independen yang dikelola secara mandiri (bukan situs resmi pemerintah daerah) untuk mendokumentasikan kekayaan wisata, sejarah, budaya, dan kuliner Kabupaten Pidie.</p>
      <p>Situs Resmi Pemilik: <a href="https://www.rajamuchlisar.my.id/" rel="noopener" target="_blank">https://www.rajamuchlisar.my.id/</a></p>
      <p>Profil Pengelola: <a href="https://www.rajamuchlisar.my.id/" rel="noopener" target="_blank">Raja Muchlisar (rajamuchlisar.my.id)</a></p>
    </section>

    <section class="contact-card">
      <h3>Saluran Kontak Redaksi</h3>
      <ul>
        <li><strong>Email Redaksi:</strong> <a href="mailto:admin@pidiekab.web.id">admin@pidiekab.web.id</a></li>
        <li><strong>Topik yang Diterima:</strong> Koreksi data layanan publik, kiriman naskah budaya atau sejarah gampong, informasi acara daerah, dan kerja sama konten.</li>
        <li><strong>Cakupan Wilayah:</strong> Kabupaten Pidie, Aceh (23 kecamatan, dari pesisir Selat Malaka hingga dataran tinggi Tangse dan Geumpang).</li>
      </ul>
    </section>
  </div>
</div>`)

	enHTML := sanitizer.SanitizeHTML(`
<div class="contact-page">
  <div class="contact-hero">
    <p class="contact-eyebrow">GET IN TOUCH</p>
    <h2>Contact Us</h2>
    <p>We welcome inquiries, factual corrections, editorial collaborations, and community stories about the history, culture, culinary heritage, and local life of Pidie Regency.</p>
  </div>

  <div class="contact-grid">
    <section class="contact-card">
      <h3>Portal Owner &amp; Maintainer</h3>
      <p><strong>Raja Muchlisar</strong></p>
      <p><strong>pidiekab.web.id</strong> is an independent regional discovery portal (not an official government website) dedicated to documenting Pidie Regency's nature, history, culture, and culinary traditions.</p>
      <p>Owner Website: <a href="https://www.rajamuchlisar.my.id/" rel="noopener" target="_blank">https://www.rajamuchlisar.my.id/</a></p>
      <p>Maintainer Profile: <a href="https://www.rajamuchlisar.my.id/" rel="noopener" target="_blank">Raja Muchlisar (rajamuchlisar.my.id)</a></p>
    </section>

    <section class="contact-card">
      <h3>Editorial Contact Channels</h3>
      <ul>
        <li><strong>Editorial Email:</strong> <a href="mailto:admin@pidiekab.web.id">admin@pidiekab.web.id</a></li>
        <li><strong>Submissions &amp; Inquiries:</strong> Public service directory updates, local heritage documentation, cultural event listings, and editorial partnerships.</li>
        <li><strong>Coverage Area:</strong> Pidie Regency, Aceh, Indonesia.</li>
      </ul>
    </section>
  </div>
</div>`)

	idBodyJSON, _ := json.Marshal(map[string]string{"html": idHTML, "markdown": idHTML})
	enBodyJSON, _ := json.Marshal(map[string]string{"html": enHTML, "markdown": enHTML})

	_, err = pool.Exec(ctx, `
		INSERT INTO static_page_translations (static_page_id, locale, title, slug, body, status, published_at, created_by, published_by, updated_at)
		VALUES ($1, 'id', 'Hubungi', 'hubungi', $2, 'published', NOW(), $3, $3, NOW())
		ON CONFLICT (static_page_id, locale) DO UPDATE SET
			title = EXCLUDED.title,
			slug = EXCLUDED.slug,
			body = EXCLUDED.body,
			status = 'published',
			published_at = COALESCE(static_page_translations.published_at, NOW()),
			published_by = EXCLUDED.published_by,
			updated_at = NOW()
	`, pageID, idBodyJSON, adminID)
	if err != nil {
		log.Fatalf("failed to upsert ID translation for hubungi: %v", err)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO static_page_translations (static_page_id, locale, title, slug, body, status, published_at, created_by, published_by, updated_at)
		VALUES ($1, 'en', 'Contact Us', 'contact-us', $2, 'published', NOW(), $3, $3, NOW())
		ON CONFLICT (static_page_id, locale) DO UPDATE SET
			title = EXCLUDED.title,
			slug = EXCLUDED.slug,
			body = EXCLUDED.body,
			status = 'published',
			published_at = COALESCE(static_page_translations.published_at, NOW()),
			published_by = EXCLUDED.published_by,
			updated_at = NOW()
	`, pageID, enBodyJSON, adminID)
	if err != nil {
		log.Fatalf("failed to upsert EN translation for contact-us: %v", err)
	}

	fmt.Printf("[SUCCESS] Updated static page 'hubungi' (ID: %d) with dofollow owner link https://www.rajamuchlisar.my.id/\n", pageID)
}
