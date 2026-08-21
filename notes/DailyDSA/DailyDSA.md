# 🧩 DailyDSA — Personalized DSA Practice TUI

---
**Tags:** #project #idea #tui #dsa #ai #leetcode #learning #cli
**Status:** Idea (Raw Notes)
**One-Line Pitch:** "A terminal-native LeetCode trainer that picks your next problem, coaches with nudges instead of answers, and tracks your growth like a chess rating tracks skill."

---

## 🌟 Overview
DailyDSA is a TUI for practicing LeetCode/NeetCode-style DSA problems as a **daily habit**, not a random grind. It picks problems for you in a personalized, dependency-aware order, hands you nothing but the exact function signature and return format ("**the Contract**"), and pairs every attempt with an AI coach that is only allowed to *nudge* you toward the answer — never hand it over. Every attempt is logged, complexity is auto-estimated, and progress renders as a GitHub-style daily heatmap over a personalized skill graph you're working through.

The chess framing is intentional and runs through the whole design: **Blitz Mode** is a puzzle-rush (fast, hint-assisted, pattern recognition), **Arena Mode** is a full timed game (no coaching crutch, wide test coverage), **Refine Mode** is an endgame study (take a solved position and find the better line), and **Dojo Mode** is opening theory (learn the structure before playing it).

## 🧱 The Contract
The core solving unit. For a given problem + chosen language, DailyDSA shows:
- The problem statement (from LeetCode/NeetCode).
- One locked function signature — exact parameter types and exact required return format. This mirrors LeetCode's own per-language starter snippet, so it's a natural scrape/cache target.
- An open Solve Pane below/around it.

The user can write all logic inside that one function or split into as many helper functions/classes as they want — the only rule is the Contract's name/signature/return type must stay intact, since the test harness calls it directly to run the test suite.

## 🎮 Practice Modes

### ⚡ Blitz Mode
Quick, hint-forward, chess-puzzle-style solving. Timer runs for pace/streak purposes, not punishment. Hints are cheap here — the point is speed and pattern recognition, not a clean-solve badge. Good for daily warm-ups.

### 🏟️ Arena Mode
The full session: timer on, wide auto-generated test cases (including edge cases and stress-size inputs), hints available but every hint used is flagged in the history log so a "clean solve" is distinguishable from a hinted one. This is the closest thing to real interview conditions.

### ♟️ Refine Mode
Pulls one of *your own* previously-solved problems back up, shows your own historical solution, and asks you to improve it — usually by tightening the constraints (bigger `n`, a lower time/memory ceiling, or an explicit "beat your last submission's complexity") until brute-force stops being viable. This is where brute-force → optimal actually gets practiced, using your own code as the starting position instead of an abstract one. Natural candidates for this mode are anything logged with a complexity worse than the "best known" tier (see Complexity Readout).

### 🧘 Dojo Mode
No timer pressure. Teaches the underlying data structure/algorithm for whatever Skill Map node you're on — theory, worked examples, and AI-guided walkthroughs — before or alongside attempting that node's problems. This is the "understand it, don't just pattern-match it" mode.

## 🤖 The Coach (AI Hint System)
- Bring-your-own API key (Anthropic/OpenAI/etc.) — cost and provider choice stay with the user.
- Strict system prompt: **never** produce solution code or state the final approach outright. Only nudges, always steering back toward the user reasoning it out themselves.
- **Nudge ladder** (each level logged with a timestamp, so hint depth is part of the history, not just a hint count):
  1. Clarifying question about the problem itself ("what does the input guarantee that you're not using yet?").
  2. Nudge toward the relevant category/data structure, phrased as a question, not a label ("what would let you check 'have I seen this before' in O(1)?").
  3. Nudge toward the shape of an approach — pseudocode-level, still no code.
  4. Last-resort, heavily obfuscated near-answer — only after a real time/attempt threshold, or if explicitly requested twice, and always recorded as a level-4 nudge so it's honestly reflected in stats.
- The Coach has access to the user's history, so nudges can be personalized ("you hit this same wall in sliding-window problems twice this month").

## 📈 Complexity Readout
Real static analysis of arbitrary code for asymptotic complexity is generally intractable, so this is done empirically:
1. Run the user's submitted function across a ramp of increasing input sizes drawn from the test-case generator.
2. Measure wall-clock time (and memory where the language/runtime makes that feasible).
3. Fit the growth curve against standard complexity classes (O(1), O(log n), O(n), O(n log n), O(n²), O(2ⁿ), …) and report best fit + confidence, not a guess dressed up as certainty.
4. Compare against the problem's known-optimal complexity (stored in problem metadata) and show the gap: *"Yours: O(n²) time / O(1) space — Best known: O(n) time / O(n) space."*

This readout is also what feeds Refine Mode's problem selection — anything sitting above "best known" tier is fair game to revisit.

## 🗺️ Skill Map
A personalized DSA curriculum rendered as a graph, seeded from something like NeetCode's pattern roadmap:
- Each node = a topic cluster (Arrays & Hashing → Two Pointers → Sliding Window → Stack → Binary Search → … → Graphs → DP) with its own curated, difficulty-ordered problem set.
- Users can traverse nodes in any order they like, but full mastery (all achievements) requires eventually clearing every node — open exploration, with a completionist end state.
- Node "mastery" = solving some threshold of that node's problems at an acceptable complexity/hint-usage bar (exact formula TBD — see Open Questions).
- Clearing a node fires a Milestone and can reveal/expand more of the map.
- DailyDSA's default "just give me a problem" flow (the **assisted order**) is a recommender over this graph: weighted by Skill Map progress plus a spaced-repetition-style pull toward nodes not touched recently, so day-to-day the user doesn't have to plan their own practice — they open the app and hit Next.

## 🗓️ The Timeframe Planner
The other entry point besides "just give me a problem": the user states a timeframe ("I have 6 weeks before interviews," "2 hours today," "3 months, no rush") and the AI turns that into a concrete ordered plan instead of a vague suggestion.
- Input is a time budget (days/weeks, or a daily-minutes commitment, or both) plus optionally a target (a specific company's interview, "just get through the fundamentals," a weak-topic focus).
- The planner walks the 18 Skill Map nodes in roadmap order and, for each node, pulls problems off that node's table in [[Project ideas/DailyDSA/Full DSA Problem Guide|Full DSA Problem Guide]] from the top down — Blind-75-tier rows first (highest signal-per-problem), then 150-tier, then 250-tier, only reaching into All-tier rows once the budget is generous or the user flags a topic as a known weak spot.
- Output is a day-by-day (or session-by-session) queue: which problem, which node, which mode (Blitz for quick reinforcement vs. Arena for the harder/newer ones), sized to fit the stated timeframe rather than a fixed 75/150/250 count.
- Re-plans on the fly: a day skipped, a topic taking longer than expected, or the user extending/shortening the deadline mid-way all reshuffle the remaining queue rather than silently falling behind schedule.
- This is the same AI selection mechanism the "assisted order" flow above uses day-to-day — the Timeframe Planner is just that selector given an explicit deadline to plan backward from, instead of picking one problem at a time with no end date in mind.

## 📊 Progress Hub
- **Grind Grid** — a GitHub-style daily activity heatmap. Cell intensity blends problems solved, minutes practiced, and hint usage (weighted down). Selecting a day drills into that day's attempts.
- **Milestones** — badges tied to Skill Map node completions, Grind Grid streaks, mode-specific achievements ("10 clean Blitz solves under 5 minutes," "5 brute-force solutions refined to optimal"), and **reinforcement badges** for independently re-solving a problem type weeks after first learning it in Dojo Mode — this is the concrete version of "lessons learnt and implemented."
- **History log** — the ground truth underneath both of the above: every attempt (success or not) stored with problem id, mode, language, time taken, hints used (and their levels), final complexity readout, and pass/fail per test case. This is also what the Coach reads to personalize nudges.

## 📚 Data Sourcing
- Problem bank: NeetCode's curated pattern list (feeds the Skill Map's seed graph and node problem sets) + LeetCode (problem statement, constraints, examples, and per-language starter signature — i.e. the Contract).
- Fetched once and cached locally rather than live-queried every session (a `dailydsa sync` step), both for speed and to keep this squarely a personal practice tool rather than a redistribution product.
- The actual Skill Map seed (18 roadmap nodes in recommended order, full NeetCode 150 problem list per node, Blind 75 / NeetCode 250 track sizes per node, the Core Skills implement-from-scratch tier, and the extended NeetCode All tag taxonomy for later growth) is scraped and recorded in [[Project ideas/DailyDSA/NeetCode Roadmap Data|NeetCode Roadmap Data]].
- The full deduplicated problem pool — all four tiers (Blind 75 / 150 / 250 / All, 973 unique problems total) merged per topic with a tier tag per problem — lives in [[Project ideas/DailyDSA/Full DSA Problem Guide|Full DSA Problem Guide]]. This is the actual pool the AI selector filters and the timeframe-based planner allocates from.

## 🌐 Language & Solve Pane
- Language is chosen per problem/session; v1 target is whatever set LeetCode exposes starter signatures for (Python/JS/Java/Go/C++ are the safe first picks).
- The Solve Pane is the actual code editor area in the TUI — syntax highlighted, with the Contract's signature visually locked/flagged so it's clear editing it breaks the test harness.

## ⏱️ The Clock
An optional visible timer, chess-clock-styled — counts down under pressure in Blitz/Arena, counts up (or is hidden) in Dojo/Refine where the point isn't speed.

## 🔒 BYOK & Privacy
- User supplies their own AI provider key in local config; DailyDSA itself never bills or proxies usage.
- All history, Skill Map progress, and achievements are stored locally (SQLite is a natural fit given the relational shape: problems ↔ nodes ↔ attempts ↔ badges) — local-first by default, no forced cloud sync.

## 🛠️ Possible Tech Stack (open, not decided)
- **TUI framework:** Go + Bubble Tea/Lipgloss (single static binary, feels snappy as a daily-driver launch) vs. Python + Textual (faster iteration, easier to lean on Python's AI/scraping ecosystem) vs. Rust + ratatui (fastest, more upfront cost). Leaning Go if "one binary I open every morning" matters most; Python if iteration speed matters more early on.
- **Storage:** SQLite for history/Skill Map/achievements.
- **Complexity profiling:** run submissions in a sandboxed subprocess per language, feed the input ramp, capture timing (+ memory where the runtime allows).
- **Data ingestion:** a separate sync job populating the local problem bank rather than fetching NeetCode/LeetCode live every run.

## ❓ Open Questions
- Skill Map prerequisites: hard-gated traversal, or just soft suggestions with the graph purely as a map?
- Exact per-node mastery formula — raw solve count vs. a hint-penalized score?
- Multi-language Contracts: require every problem to have a Contract in every supported language before it enters rotation, or roll out language-by-language?
- Empirical complexity fitting breaks down on problems with tiny bounded `n` (e.g. constraints capping n ≤ 20) — needs a fallback or an explicit "not meaningful for this problem" state.
- Where exactly the line is on caching LeetCode's problem text/starter snippets locally for personal-only use.

## 🚀 MVP Slice (Phase 1)
A smaller concrete starting point rather than building all of the above at once:
1. Local problem bank seeded from a NeetCode-150-style list, Contract in one language only (whichever is the daily driver).
2. Arena Mode only — timer, hints, generated test cases. Skip Blitz/Refine/Dojo for now.
3. The Coach wired to one AI provider (own key) with the nudge-ladder prompt.
4. Naive complexity readout via the timing-ramp fit — rough beats none.
5. Flat attempt history + Grind Grid in SQLite — no Skill Map graph yet, just a flat problem list.
6. Once solve → hint → complexity → log feels good as a daily loop, layer in the Skill Map graph, the remaining three modes, and Milestones.

---

## 🔗 Related Notes
- [[Project ideas/DailyDSA/NeetCode Roadmap Data|NeetCode Roadmap Data]] — Skill Map seed (roadmap order, NeetCode 150, Core Skills, tag taxonomy)
- [[Project ideas/DailyDSA/Full DSA Problem Guide|Full DSA Problem Guide]] — deduplicated 973-problem pool across all four NeetCode tiers
- [[Project ideas/DailyDSA/Problem Statements Seed|Problem Statements Seed]] — real LeetCode statements fetched for the full problem pool
- [[Project ideas/Index|⬅️ Back to Project Index]]
