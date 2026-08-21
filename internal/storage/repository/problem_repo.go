// Package repository holds the SQLite implementations of the storage-facing
// interfaces declared in internal/problem, internal/attempt, etc. Keeping
// them in one package (rather than inside each domain package) means the
// domain packages stay free of any database/sql import.
package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"dailydsa/internal/problem"
)

// SkillNodeStore manages the skill_nodes table: one row per Skill Map topic,
// ordered per RoadmapOrder. Problems reference a node_id, so this must be
// populated (via EnsureNode) before a problem referencing that topic is
// upserted.
type SkillNodeStore struct {
	db *sql.DB
}

func NewSkillNodeStore(db *sql.DB) *SkillNodeStore { return &SkillNodeStore{db: db} }

// EnsureNode returns the id for topic, inserting it at the given roadmap
// position if it doesn't exist yet. position is only used on first insert;
// an existing node's position is left as-is so reseeding doesn't reshuffle
// a node a user has already made progress against.
func (s *SkillNodeStore) EnsureNode(ctx context.Context, topic string, position int) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `SELECT id FROM skill_nodes WHERE name = ?`, topic).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("repository: lookup skill node %q: %w", topic, err)
	}

	res, err := s.db.ExecContext(ctx, `INSERT INTO skill_nodes (name, position) VALUES (?, ?)`, topic, position)
	if err != nil {
		return 0, fmt.Errorf("repository: insert skill node %q: %w", topic, err)
	}
	return res.LastInsertId()
}

// ProblemStore is the SQLite-backed problem.Repository implementation.
type ProblemStore struct {
	db    *sql.DB
	nodes *SkillNodeStore
}

var _ problem.Repository = (*ProblemStore)(nil)

func NewProblemStore(db *sql.DB) *ProblemStore {
	return &ProblemStore{db: db, nodes: NewSkillNodeStore(db)}
}

// UpsertWithPosition is Upsert plus the topic's roadmap position, needed the
// first time a topic is seen so its skill_nodes row is created in the right
// order. The plain Upsert (satisfying problem.Repository) assumes the node
// already exists and errors otherwise.
func (s *ProblemStore) UpsertWithPosition(ctx context.Context, p *problem.Problem, topicPosition int) error {
	nodeID, err := s.nodes.EnsureNode(ctx, p.Topic, topicPosition)
	if err != nil {
		return err
	}
	return s.upsert(ctx, p, nodeID)
}

func (s *ProblemStore) Upsert(ctx context.Context, p *problem.Problem) error {
	var nodeID int64
	if err := s.db.QueryRowContext(ctx, `SELECT id FROM skill_nodes WHERE name = ?`, p.Topic).Scan(&nodeID); err != nil {
		return fmt.Errorf("repository: problem %q references unknown topic %q (seed skill nodes first): %w", p.Title, p.Topic, err)
	}
	return s.upsert(ctx, p, nodeID)
}

func (s *ProblemStore) upsert(ctx context.Context, p *problem.Problem, nodeID int64) error {
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO problems (id, node_id, topic, title, slug, difficulty, tier, leetcode_url, status, statement_md, note, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			node_id      = excluded.node_id,
			topic        = excluded.topic,
			title        = excluded.title,
			slug         = excluded.slug,
			difficulty   = excluded.difficulty,
			tier         = excluded.tier,
			leetcode_url = excluded.leetcode_url,
			status       = excluded.status,
			statement_md = excluded.statement_md,
			note         = excluded.note,
			updated_at   = excluded.updated_at
	`,
		p.ID, nodeID, p.Topic, p.Title, p.Slug, string(p.Difficulty), string(p.Tier), p.LeetCodeURL,
		string(p.Status), p.StatementMD, p.Note, now, now,
	)
	if err != nil {
		return fmt.Errorf("repository: upsert problem %d (%s): %w", p.ID, p.Title, err)
	}
	return nil
}

func (s *ProblemStore) GetByID(ctx context.Context, id int64) (*problem.Problem, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, topic, title, slug, difficulty, tier, leetcode_url, status, statement_md, note, created_at, updated_at
		FROM problems WHERE id = ?`, id)
	return scanProblem(row)
}

func (s *ProblemStore) List(ctx context.Context, f problem.Filter) ([]*problem.Problem, error) {
	q := `SELECT id, topic, title, slug, difficulty, tier, leetcode_url, status, statement_md, note, created_at, updated_at FROM problems WHERE 1=1`
	var args []any
	if f.Topic != "" {
		q += ` AND topic = ?`
		args = append(args, f.Topic)
	}
	if f.Difficulty != "" {
		q += ` AND difficulty = ?`
		args = append(args, string(f.Difficulty))
	}
	if f.Tier != "" {
		q += ` AND tier = ?`
		args = append(args, string(f.Tier))
	}
	if f.FetchedOnly {
		q += ` AND status = 'ok' AND statement_md != ''`
	}
	q += ` ORDER BY topic, id`
	if f.Limit > 0 {
		q += ` LIMIT ? OFFSET ?`
		args = append(args, f.Limit, f.Offset)
	}

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("repository: list problems: %w", err)
	}
	defer rows.Close()

	var out []*problem.Problem
	for rows.Next() {
		p, err := scanProblemRows(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *ProblemStore) Topics(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT name FROM skill_nodes ORDER BY position`)
	if err != nil {
		return nil, fmt.Errorf("repository: list topics: %w", err)
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func (s *ProblemStore) Count(ctx context.Context, f problem.Filter) (int, error) {
	q := `SELECT COUNT(1) FROM problems WHERE 1=1`
	var args []any
	if f.Topic != "" {
		q += ` AND topic = ?`
		args = append(args, f.Topic)
	}
	if f.Difficulty != "" {
		q += ` AND difficulty = ?`
		args = append(args, string(f.Difficulty))
	}
	if f.Tier != "" {
		q += ` AND tier = ?`
		args = append(args, string(f.Tier))
	}
	if f.FetchedOnly {
		q += ` AND status = 'ok' AND statement_md != ''`
	}
	var n int
	err := s.db.QueryRowContext(ctx, q, args...).Scan(&n)
	return n, err
}

// scanner abstracts over *sql.Row and *sql.Rows, which don't share an
// interface in database/sql.
type scanner interface {
	Scan(dest ...any) error
}

func scanProblem(row scanner) (*problem.Problem, error) {
	return scanProblemRows(row)
}

func scanProblemRows(row scanner) (*problem.Problem, error) {
	var p problem.Problem
	var difficulty, tier, status string
	var createdAt, updatedAt time.Time
	err := row.Scan(&p.ID, &p.Topic, &p.Title, &p.Slug, &difficulty, &tier, &p.LeetCodeURL, &status, &p.StatementMD, &p.Note, &createdAt, &updatedAt)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("repository: scan problem: %w", err)
	}
	p.Difficulty = problem.Difficulty(difficulty)
	p.Tier = problem.Tier(tier)
	p.Status = problem.SourceStatus(status)
	p.CreatedAt, p.UpdatedAt = createdAt, updatedAt
	return &p, nil
}
