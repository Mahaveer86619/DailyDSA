// Command seed populates the local SQLite database from the problem data
// cached under notes/DailyDSA/data/ (see DailyDSA.md's "Data Sourcing" /
// "dailydsa sync" idea). It's the offline half of that sync step: the
// scrape/cache into notes/ already happened, this just loads it into the
// app's actual store.
//
// Usage:
//
//	go run ./cmd/seed
//	go run ./cmd/seed -data "notes/DailyDSA/data" -db "data/dailydsa.db"
//	go run ./cmd/seed -reset   # wipe problems/skill_nodes before reseeding
//
// Safe to re-run: problems are upserted by their source id, so reseeding
// after the notes/ data is refreshed just updates changed rows.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	"dailydsa/internal/problem"
	"dailydsa/internal/storage"
	"dailydsa/internal/storage/repository"
)

// sourceProblem mirrors one entry of notes/DailyDSA/data/problem_statements.json.
type sourceProblem struct {
	ID                int64  `json:"id"`
	Topic             string `json:"topic"`
	Title             string `json:"title"`
	Difficulty        string `json:"difficulty"`
	Tier              string `json:"tier"`
	LeetCodeURL       string `json:"leetcode_url"`
	Status            string `json:"status"`
	StatementMarkdown string `json:"statement_markdown"`
	Note              string `json:"note"`
}

func main() {
	dataDir := flag.String("data", filepath.Join("notes", "DailyDSA", "data"), "directory of source JSON files to seed from")
	dbPath := flag.String("db", filepath.Join("data", "dailydsa.db"), "path to the local SQLite database")
	reset := flag.Bool("reset", false, "drop problems/skill_nodes before reseeding")
	flag.Parse()

	if err := run(*dataDir, *dbPath, *reset); err != nil {
		log.Fatalf("seed: %v", err)
	}
}

func run(dataDir, dbPath string, reset bool) error {
	ctx := context.Background()

	problems, err := loadSourceProblems(dataDir)
	if err != nil {
		return err
	}
	if len(problems) == 0 {
		return fmt.Errorf("no problems found under %s", dataDir)
	}

	if dir := filepath.Dir(dbPath); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("create db dir %s: %w", dir, err)
		}
	}

	db, err := storage.Open(ctx, dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	if reset {
		log.Println("seed: -reset passed, clearing problems and skill_nodes")
		if _, err := db.ExecContext(ctx, `DELETE FROM problems`); err != nil {
			return fmt.Errorf("reset problems: %w", err)
		}
		if _, err := db.ExecContext(ctx, `DELETE FROM skill_nodes`); err != nil {
			return fmt.Errorf("reset skill_nodes: %w", err)
		}
	}

	store := repository.NewProblemStore(db)

	topics := make([]string, 0, len(problems))
	seenTopic := make(map[string]bool)
	for _, sp := range problems {
		if !seenTopic[sp.Topic] {
			seenTopic[sp.Topic] = true
			topics = append(topics, sp.Topic)
		}
	}
	ordered := repository.OrderTopics(topics)
	position := make(map[string]int, len(ordered))
	for i, t := range ordered {
		position[t] = i + 1
	}

	// Sort by id for deterministic, readable log output; upsert order
	// doesn't otherwise matter.
	sort.Slice(problems, func(i, j int) bool { return problems[i].ID < problems[j].ID })

	var upserted, failedStatus int
	for _, sp := range problems {
		p := &problem.Problem{
			ID:          sp.ID,
			Topic:       sp.Topic,
			Title:       sp.Title,
			Slug:        slugify(sp.Title),
			Difficulty:  problem.Difficulty(sp.Difficulty),
			Tier:        problem.Tier(sp.Tier),
			LeetCodeURL: sp.LeetCodeURL,
			Status:      problem.SourceStatus(sp.Status),
			StatementMD: sp.StatementMarkdown,
			Note:        sp.Note,
		}
		if err := store.UpsertWithPosition(ctx, p, position[p.Topic]); err != nil {
			return fmt.Errorf("problem %d (%s): %w", p.ID, p.Title, err)
		}
		upserted++
		if p.Status != problem.StatusOK {
			failedStatus++
		}
	}

	log.Printf("seed: upserted %d problems across %d skill nodes into %s (%d without a fetched statement)",
		upserted, len(ordered), dbPath, failedStatus)
	return nil
}

// loadSourceProblems reads every *.json file directly under dataDir (each
// expected to be a JSON array of sourceProblem) and concatenates them, so
// dropping in a future statements.json alongside problem_statements.json
// just works without a code change.
func loadSourceProblems(dataDir string) ([]sourceProblem, error) {
	matches, err := filepath.Glob(filepath.Join(dataDir, "*.json"))
	if err != nil {
		return nil, fmt.Errorf("glob %s: %w", dataDir, err)
	}
	sort.Strings(matches)

	var all []sourceProblem
	for _, path := range matches {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		var batch []sourceProblem
		if err := json.Unmarshal(raw, &batch); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		log.Printf("seed: loaded %d problems from %s", len(batch), path)
		all = append(all, batch...)
	}
	return all, nil
}

func slugify(title string) string {
	out := make([]rune, 0, len(title))
	lastDash := false
	for _, r := range title {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			out = append(out, r)
			lastDash = false
		case r >= 'A' && r <= 'Z':
			out = append(out, r-'A'+'a')
			lastDash = false
		default:
			if !lastDash && len(out) > 0 {
				out = append(out, '-')
				lastDash = true
			}
		}
	}
	for len(out) > 0 && out[len(out)-1] == '-' {
		out = out[:len(out)-1]
	}
	return string(out)
}
