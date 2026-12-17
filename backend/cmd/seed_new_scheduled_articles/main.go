package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type NewArticle struct {
	CategoryID   int64
	Address      string
	ScheduleDate time.Time // UTC
	IDTitle      string
	IDSlug       string
	IDSummary    string
	IDBodyHTML   string
	IDSEOTitle   string
	IDSEODesc    string
	ENTitle      string
	ENSlug       string
	ENSummary    string
	ENBodyHTML   string
	ENSEOTitle   string
	ENSEODesc    string
	SourceName   string
	SourceType   string
	SourceURL    string
	SourceNote   string
}

func countWords(text string) int {
	clean := strings.ReplaceAll(text, "<", " <")
	clean = strings.ReplaceAll(clean, ">", "> ")
	var words []string
	inTag := false
	var cur strings.Builder
	for _, r := range clean {
		if r == '<' {
			inTag = true
			if cur.Len() > 0 {
				w := strings.TrimSpace(cur.String())
				if w != "" {
					words = append(words, strings.Fields(w)...)
				}
				cur.Reset()
			}
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		w := strings.TrimSpace(cur.String())
		if w != "" {
			words = append(words, strings.Fields(w)...)
		}
	}
	return len(words)
}

func main() {
	var articles []NewArticle
	articles = append(articles, getNatureArticles()...)
	articles = append(articles, getCultureArticles()...)
	articles = append(articles, getCulinaryArticles()...)

	sort.Slice(articles, func(i, j int) bool {
		return articles[i].ScheduleDate.Before(articles[j].ScheduleDate)
	})

	fmt.Println("================================================================================")
	fmt.Printf("SEED & SCHEDULE NEW PIDIE ARTICLES (Total: %d Articles)\n", len(articles))
	fmt.Println("================================================================================")

	hasError := false
	for idx, art := range articles {
		idWords := countWords(art.IDBodyHTML)
		enWords := countWords(art.ENBodyHTML)
		fmt.Printf("[%2d/%2d] %s WIB | Cat #%d | ID: %d words | EN: %d words | %s\n",
			idx+1, len(articles),
			art.ScheduleDate.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02 15:04"),
			art.CategoryID, idWords, enWords, art.IDTitle,
		)
		if idWords < 500 || enWords < 500 {
			hasError = true
		}
	}
	if hasError {
		log.Fatalf("ERROR: One or more articles are under 500 words")
	}

	if os.Getenv("DRY_RUN") == "1" {
		fmt.Println("\n[DRY_RUN] Word count and schedule validation passed!")
		return
	}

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
	err = pool.QueryRow(ctx, "SELECT id FROM admins WHERE email = 'admin@pidiekab.web.id' LIMIT 1").Scan(&adminID)
	if err != nil {
		_ = pool.QueryRow(ctx, "SELECT id FROM admins WHERE is_active = true ORDER BY id ASC LIMIT 1").Scan(&adminID)
	}
	if adminID == 0 {
		log.Fatalf("no admin user found")
	}

	created := 0
	skipped := 0

	for _, art := range articles {
		var existingID int64
		err := pool.QueryRow(ctx, `
			SELECT content_id FROM content_translations WHERE locale = 'id' AND slug = $1 LIMIT 1
		`, art.IDSlug).Scan(&existingID)
		if err == nil && existingID > 0 {
			idBodyJSON, _ := json.Marshal(map[string]any{"html": art.IDBodyHTML, "markdown": art.IDBodyHTML})
			_, updErr := pool.Exec(ctx, `
				UPDATE content_translations
				SET title = $2, summary = $3, body = $4, seo_title = $5, seo_description = $6,
				    search_vector = setweight(to_tsvector('simple', COALESCE($2, '')), 'A') || setweight(to_tsvector('simple', COALESCE($3, '')), 'B'),
				    updated_by = $7, updated_at = NOW()
				WHERE content_id = $1 AND locale = 'id'
			`, existingID, art.IDTitle, art.IDSummary, idBodyJSON, art.IDSEOTitle, art.IDSEODesc, adminID)
			if updErr != nil {
				log.Fatalf("failed to update existing ID translation for #%d: %v", existingID, updErr)
			}
			skipped++
			fmt.Printf(" [=] Updated existing slug: %s (Content #%d)\n", art.IDSlug, existingID)
			continue
		}

		tx, err := pool.Begin(ctx)
		if err != nil {
			log.Fatalf("failed to begin tx for %q: %v", art.IDTitle, err)
		}

		var contentID int64
		err = tx.QueryRow(ctx, `
			INSERT INTO contents (category_id, address, created_by, updated_by, created_at, updated_at)
			VALUES ($1, $2, $3, $3, NOW(), NOW())
			RETURNING id
		`, art.CategoryID, art.Address, adminID).Scan(&contentID)
		if err != nil {
			_ = tx.Rollback(ctx)
			log.Fatalf("failed to insert content for %q: %v", art.IDTitle, err)
		}

		srcType := art.SourceType
		switch srcType {
		case "official", "research", "visit", "social":
		case "government":
			srcType = "official"
		default:
			srcType = "research"
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO content_sources (content_id, source_name, source_type, source_url, notes, created_by, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, NOW())
		`, contentID, art.SourceName, srcType, art.SourceURL, art.SourceNote, adminID)
		if err != nil {
			_ = tx.Rollback(ctx)
			log.Fatalf("failed to insert source for content #%d: %v", contentID, err)
		}

		idBodyJSON, _ := json.Marshal(map[string]any{"html": art.IDBodyHTML, "markdown": art.IDBodyHTML})
		_, err = tx.Exec(ctx, `
			INSERT INTO content_translations (
				content_id, locale, title, slug, summary, body, seo_title, seo_description,
				status, scheduled_at, published_by, updated_by, search_vector, created_at, updated_at
			)
			VALUES (
				$1, 'id', $2, $3, $4, $5, $6, $7,
				'scheduled', $8, $9, $9,
				setweight(to_tsvector('simple', COALESCE($2, '')), 'A') || setweight(to_tsvector('simple', COALESCE($4, '')), 'B'),
				NOW(), NOW()
			)
		`, contentID, art.IDTitle, art.IDSlug, art.IDSummary, idBodyJSON, art.IDSEOTitle, art.IDSEODesc, art.ScheduleDate, adminID)
		if err != nil {
			_ = tx.Rollback(ctx)
			log.Fatalf("failed to insert ID translation for #%d: %v", contentID, err)
		}

		enBodyJSON, _ := json.Marshal(map[string]any{"html": art.ENBodyHTML, "markdown": art.ENBodyHTML})
		_, err = tx.Exec(ctx, `
			INSERT INTO content_translations (
				content_id, locale, title, slug, summary, body, seo_title, seo_description,
				status, scheduled_at, published_by, updated_by, search_vector, created_at, updated_at
			)
			VALUES (
				$1, 'en', $2, $3, $4, $5, $6, $7,
				'scheduled', $8, $9, $9,
				setweight(to_tsvector('simple', COALESCE($2, '')), 'A') || setweight(to_tsvector('simple', COALESCE($4, '')), 'B'),
				NOW(), NOW()
			)
		`, contentID, art.ENTitle, art.ENSlug, art.ENSummary, enBodyJSON, art.ENSEOTitle, art.ENSEODesc, art.ScheduleDate, adminID)
		if err != nil {
			_ = tx.Rollback(ctx)
			log.Fatalf("failed to insert EN translation for #%d: %v", contentID, err)
		}

		if err := tx.Commit(ctx); err != nil {
			log.Fatalf("failed to commit tx for #%d: %v", contentID, err)
		}

		created++
		fmt.Printf(" [+] Created & Scheduled Content #%d (%s) for %s WIB\n",
			contentID, art.IDSlug,
			art.ScheduleDate.In(time.FixedZone("WIB", 7*3600)).Format("2006-01-02 15:04"),
		)
	}

	fmt.Printf("\n[SUCCESS] Created & scheduled %d new articles (skipped %d existing)!\n", created, skipped)
}
