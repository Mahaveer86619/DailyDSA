package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"dailydsa/internal/language"
	"dailydsa/internal/mode"
	"dailydsa/internal/problem"
)

// fakeProvider stands in for coach.Provider without hitting the network —
// PlanDojoCourse only cares that Complete returns a JSON plan shaped like
// coach.DojoPlanSystemPrompt asks for.
type fakeProvider struct{ response string }

func (f fakeProvider) Name() string { return "fake" }
func (f fakeProvider) Complete(ctx context.Context, prompt string) (string, error) {
	return f.response, nil
}

// openTestApp opens a throwaway *copy* of the real seeded DB — these tests
// must never write settings/attempts into the actual data/dailydsa.db the
// running app uses.
func openTestApp(t *testing.T) *App {
	t.Helper()
	src, err := os.ReadFile("../../data/dailydsa.db")
	if err != nil {
		t.Fatalf("read seeded db: %v", err)
	}
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	if err := os.WriteFile(dbPath, src, 0o644); err != nil {
		t.Fatalf("copy seeded db: %v", err)
	}

	a, err := New(context.Background(), Config{DBPath: dbPath, ScratchDir: filepath.Join(dir, "scratch")})
	if err != nil {
		t.Fatalf("open app: %v", err)
	}
	t.Cleanup(func() { a.Close() })
	return a
}

func TestLanguagePreferenceRoundTrip(t *testing.T) {
	a := openTestApp(t)
	ctx := context.Background()

	if got := a.LanguagePreference(ctx); got != language.Go {
		t.Fatalf("default language = %q, want %q", got, language.Go)
	}
	if err := a.SetLanguagePreference(ctx, language.Java); err != nil {
		t.Fatalf("set: %v", err)
	}
	if got := a.LanguagePreference(ctx); got != language.Java {
		t.Fatalf("language after set = %q, want %q", got, language.Java)
	}
}

func TestEnsureScratchFileSeedsStatementAndStub(t *testing.T) {
	a := openTestApp(t)
	ctx := context.Background()

	p, err := a.NextProblem(ctx)
	if err != nil || p == nil {
		t.Fatalf("next problem: %v (nil=%v)", err, p == nil)
	}
	policy := mode.Arena()

	path, err := a.EnsureScratchFile(p, policy, language.Go)
	if err != nil {
		t.Fatalf("ensure scratch file: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read scratch file: %v", err)
	}
	content := string(data)
	fmt.Println("=== SCRATCH FILE ===")
	fmt.Println(content)

	if !contains(content, p.Title) {
		t.Errorf("scratch file missing problem title")
	}
	if !contains(content, "package main") {
		t.Errorf("scratch file missing go stub")
	}

	// Second call must not clobber an edited file.
	if err := os.WriteFile(path, []byte("package main\n\nfunc solve() { /* my code */ }\n"), 0o644); err != nil {
		t.Fatalf("simulate edit: %v", err)
	}
	if _, err := a.EnsureScratchFile(p, policy, language.Go); err != nil {
		t.Fatalf("ensure scratch file (2nd call): %v", err)
	}
	data, _ = os.ReadFile(path)
	if !contains(string(data), "my code") {
		t.Errorf("EnsureScratchFile clobbered an in-progress edit")
	}
}

func TestPlanDojoCourseFillsRealProblemsFromFakeAIResponse(t *testing.T) {
	a := openTestApp(t)
	ctx := context.Background()

	topics, err := a.Problems.Topics(ctx)
	if err != nil || len(topics) < 2 {
		t.Fatalf("topics: %v (n=%d)", err, len(topics))
	}

	fakeJSON := fmt.Sprintf(`[
		{"day": 1, "topic": %q, "problem_count": 2, "mode": "Arena"},
		{"day": 2, "topic": %q, "problem_count": 1, "mode": "Blitz"}
	]`, topics[0], topics[1])
	a.AI = fakeProvider{response: fakeJSON}

	plan, err := a.PlanDojoCourse(ctx, problem.PlanRequest{Days: 2, MinutesPerDay: 30, Target: "fundamentals"})
	if err != nil {
		t.Fatalf("plan dojo course: %v", err)
	}
	if plan.TotalDays() != 2 {
		t.Errorf("total days = %d, want 2", plan.TotalDays())
	}
	if len(plan.Items) == 0 {
		t.Fatalf("expected at least one resolved problem")
	}
	seen := make(map[int64]bool)
	for _, it := range plan.Items {
		if seen[it.ProblemID] {
			t.Errorf("problem %d scheduled more than once", it.ProblemID)
		}
		seen[it.ProblemID] = true
		if got, err := a.Problems.GetByID(ctx, it.ProblemID); err != nil || got == nil {
			t.Errorf("item on day %d references a problem that doesn't resolve: id=%d err=%v", it.Day, it.ProblemID, err)
		}
	}
	fmt.Printf("plan: %d items across %d days\n", len(plan.Items), plan.TotalDays())

	// Persistence round-trip.
	loaded, ok, err := a.LoadDojoPlan(ctx)
	if err != nil || !ok {
		t.Fatalf("load dojo plan: %v (ok=%v)", err, ok)
	}
	if len(loaded.Items) != len(plan.Items) {
		t.Errorf("loaded plan has %d items, want %d", len(loaded.Items), len(plan.Items))
	}

	day, items, finished := loaded.Today()
	fmt.Printf("today: day=%d items=%d finished=%v\n", day, len(items), finished)

	if err := a.ClearDojoPlan(ctx); err != nil {
		t.Fatalf("clear: %v", err)
	}
	if _, ok, err := a.LoadDojoPlan(ctx); err != nil || ok {
		t.Fatalf("expected no plan after clear, ok=%v err=%v", ok, err)
	}
}

func TestPlanDojoCourseWithoutAIProvider(t *testing.T) {
	a := openTestApp(t)
	if a.AI != nil {
		t.Skip("GEMINI_API_KEY is set in this environment; skipping the not-configured path")
	}
	_, err := a.PlanDojoCourse(context.Background(), problem.PlanRequest{Days: 5})
	if err != ErrAIProviderNotConfigured {
		t.Fatalf("expected ErrAIProviderNotConfigured, got %v", err)
	}
}

func contains(haystack, needle string) bool {
	return len(needle) == 0 || indexOf(haystack, needle) >= 0
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
