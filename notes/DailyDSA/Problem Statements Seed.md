# 📜 Problem Statements Seed

---
**Tags:** #project #reference #dailydsa #data #dsa
**Status:** Reference (Scraped Data)
**Source:** Real LeetCode problem statements, fetched per-problem from each problem's LeetCode URL (linked from NeetCode's practice pages), for every entry in [[Project ideas/DailyDSA/Full DSA Problem Guide|Full DSA Problem Guide]] (973 problems across all four NeetCode tiers). Personal-use reference only — do not redistribute in bulk.

---

## 🌟 What this is
The actual **seed data** for [[Project ideas/DailyDSA/DailyDSA|DailyDSA]]: real problem descriptions, examples, and constraints pulled directly from LeetCode for the full deduplicated problem pool, not just titles. Stored as structured JSON at `Project ideas/DailyDSA/data/problem_statements.json` (973 records) — this note is the human-readable summary/index over that file.

Each record: `{id, topic, title, difficulty, tier, leetcode_url, status, statement_markdown, note}`. `status` is `"ok"` (real statement fetched and title-verified) or `"failed"` (see below — almost entirely LeetCode Premium-locked problems, never fabricated).

**Design intent (per the original ask):** these are the *original* LeetCode statements, used as-is by default. DailyDSA's AI is expected to rewrite/reskin a statement per-session as needed (renamed variables, a different cover story, tightened constraints for Refine Mode, etc.) — the original in this seed is always the fallback / ground truth to rewrite from, never edited in place here.

## 📊 Coverage
**805 / 973** problems have a real fetched statement (**168** failed — see breakdown below).

### By tier
| Tier | OK | Failed | Total |
|---|---|---|---|
| Blind 75 | 0 | 0 | 0 |
| NeetCode 150 | 74 | 1 | 75 |
| NeetCode 250 | 100 | 0 | 100 |
| NeetCode All | 562 | 161 | 723 |

### By topic
| Topic | OK | Failed | Total |
|---|---|---|---|
| Arrays & Hashing | 131 | 44 | 175 |
| Two Pointers | 36 | 7 | 43 |
| Sliding Window | 37 | 4 | 41 |
| Stack | 35 | 4 | 39 |
| Binary Search | 33 | 10 | 43 |
| Linked List | 35 | 5 | 40 |
| Trees | 70 | 23 | 93 |
| Heap / Priority Queue | 27 | 6 | 33 |
| Backtracking | 30 | 6 | 36 |
| Tries | 9 | 3 | 12 |
| Graphs | 53 | 18 | 71 |
| Advanced Graphs | 28 | 2 | 30 |
| 1-D Dynamic Programming | 45 | 10 | 55 |
| 2-D Dynamic Programming | 49 | 1 | 50 |
| Greedy | 64 | 3 | 67 |
| Intervals | 15 | 6 | 21 |
| Math & Geometry | 56 | 7 | 63 |
| Bit Manipulation | 29 | 2 | 31 |
| JavaScript | 23 | 7 | 30 |

## ⚠️ Why fetches fail
Failures are overwhelmingly **LeetCode Premium-locked problems** — the page shows a subscribe wall instead of the description, so no statement exists to fetch without a paid LeetCode subscription. These are marked `status: "failed"` with a note explaining why, and the statement is left empty rather than fabricated. A small remainder may be slug-resolution misses; those are noted individually.

<details><summary>Full list of failed/premium-locked problems (click to expand)</summary>

- Encode and Decode Strings (Arrays & Hashing) — Premium-locked problem on LeetCode; description not accessible without a subscription (verified with basic and stealth fetch modes).
- Array Transformation (Arrays & Hashing) — Premium-locked problem on LeetCode; description not accessible without a subscription (verified with basic and stealth fetch modes).
- Confusing Number (Arrays & Hashing) — Premium-locked problem on LeetCode; description not accessible without a subscription (verified with basic and stealth fetch modes).
- Counting Elements (Arrays & Hashing) — Premium-locked problem on LeetCode; description not accessible without a subscription (verified with basic and stealth fetch modes).
- Design Compressed String Iterator (Arrays & Hashing) — Premium-locked problem on LeetCode; description not accessible without a subscription (verified with basic and stealth fetch modes).
- Find Anagram Mappings (Arrays & Hashing) — Question is premium/locked on LeetCode; full statement not publicly accessible.
- Largest Unique Number (Arrays & Hashing) — Question is premium/locked on LeetCode; full statement not publicly accessible.
- Logger Rate Limiter (Arrays & Hashing) — Question is premium/locked on LeetCode; full statement not publicly accessible.
- Moving Average from Data Stream (Arrays & Hashing) — Premium-locked problem; full statement not accessible without subscription.
- Palindrome Permutation (Arrays & Hashing) — Premium-locked problem; full statement not accessible without subscription.
- Perform String Shifts (Arrays & Hashing) — Premium-locked problem; full statement not accessible without subscription.
- Sentence Similarity (Arrays & Hashing) — Premium-locked problem; full statement not accessible without subscription.
- Shortest Word Distance (Arrays & Hashing) — Premium-locked problem; full statement not accessible without subscription.
- Single-Row Keyboard (Arrays & Hashing) — Premium-locked problem (slug 'singlerow-keyboard' 404s; correct slug 'single-row-keyboard' hits subscribe wall); full statement not accessible without subscription.
- Valid Word Square (Arrays & Hashing) — Premium-locked problem; description not accessible without subscription.
- Analyze User Website Visit Pattern (Arrays & Hashing) — Premium-locked problem; description not accessible without subscription.
- Apply Substitutions (Arrays & Hashing) — Premium-locked problem; description not accessible without subscription.
- Brightest Position on Street (Arrays & Hashing) — Premium-locked problem; description not accessible without subscription.
- Candy Crush (Arrays & Hashing) — Premium-locked problem; description not accessible without subscription.
- Design A Leaderboard (Arrays & Hashing) — Premium-locked problem; description not accessible without subscription.
- Design Hit Counter (Arrays & Hashing) — Premium-locked problem; description not accessible without subscription.
- Design Log Storage System (Arrays & Hashing) — Premium-locked problem; description not accessible without subscription.
- Design Phone Directory (Arrays & Hashing) — Premium-locked problem; description not accessible without subscription.
- Design Snake Game (Arrays & Hashing) — Premium-locked problem; description not accessible without subscription.
- Design Tic-Tac-Toe (Arrays & Hashing) — Original slug design-tictactoe 404s; correct slug design-tic-tac-toe found, but problem is premium-locked and description not accessible without subscription.
- Dot Product of Two Sparse Vectors (Arrays & Hashing) — Premium-locked problem; description not accessible without subscription.
- Find Smallest Common Element in All Rows (Arrays & Hashing) — Premium-only problem; description not accessible without subscription.
- First Unique Number (Arrays & Hashing) — Premium-only problem; description not accessible without subscription.
- Group Shifted Strings (Arrays & Hashing) — Premium-only problem; description not accessible without subscription.
- Lonely Pixel I (Arrays & Hashing) — Premium-only problem; description not accessible without subscription.
- One Edit Distance (Arrays & Hashing) — Premium-only problem; description not accessible without subscription.
- Range Sum Query 2D - Mutable (Arrays & Hashing) — Premium-only problem; description not accessible without subscription.
- Reverse Words in a String II (Arrays & Hashing) — Question is premium/subscriber-only on LeetCode; description not accessible.
- Shortest Way to Form String (Arrays & Hashing) — Question is premium/subscriber-only on LeetCode; description not accessible.
- Shortest Word Distance II (Arrays & Hashing) — Question is premium/subscriber-only on LeetCode; description not accessible.
- Sparse Matrix Multiplication (Arrays & Hashing) — Question is premium/subscriber-only on LeetCode; description not accessible.
- Split Concatenated Strings (Arrays & Hashing) — Question is premium/subscriber-only on LeetCode; description not accessible.
- Synonymous Sentences (Arrays & Hashing) — Question is premium/subscriber-only on LeetCode; description not accessible.
- The Earliest Moment When Everyone Become Friends (Arrays & Hashing) — Question is premium/subscriber-only on LeetCode; description not accessible.
- Wiggle Sort (Arrays & Hashing) — Question is premium/subscriber-only on LeetCode; description not accessible.
- Zigzag Iterator (Arrays & Hashing) — Question is premium/subscriber-only on LeetCode; description not accessible.
- Design Excel Sum Formula (Arrays & Hashing) — Question is premium/subscriber-only on LeetCode; description not accessible.
- Number of Ships in a Rectangle (Arrays & Hashing) — Question is premium/subscriber-only on LeetCode; description not accessible.
- Time Taken to Cross the Door (Arrays & Hashing) — Question is premium/subscriber-only on LeetCode; description not accessible.
- Strobogrammatic Number (Two Pointers) — Premium-only problem; full statement not accessible without a LeetCode subscription (page returned a subscribe/paywall notice instead of content).
- Two Sum Less Than K (Two Pointers) — Premium-only problem; full statement not accessible without a LeetCode subscription (page returned a subscribe/paywall notice instead of content).
- Valid Word Abbreviation (Two Pointers) — Premium-only problem; full statement not accessible without a LeetCode subscription (page returned a subscribe/paywall notice instead of content).
- 3Sum Smaller (Two Pointers) — Premium-only problem; full statement not accessible without a LeetCode subscription (page returned a subscribe/paywall notice instead of content).
- Meeting Scheduler (Two Pointers) — Premium-only problem; full statement not accessible without a LeetCode subscription (page returned a subscribe/paywall notice instead of content).
- Product of Two Run Length Encoded Arrays (Two Pointers) — Premium/subscriber-only problem; page returned a subscribe wall instead of the statement.
- Sort Transformed Array (Two Pointers) — Premium/subscriber-only problem; page returned a subscribe wall instead of the statement.
- Find K-Length Substrings With No Repeated Characters (Sliding Window) — Premium/subscriber-only problem; page returned a subscribe wall instead of the statement (slug find-k-length-substrings-with-no-repeated-characters).
- Longest Substring with At Most K Distinct Characters (Sliding Window) — Premium-locked problem; description not accessible.
- Longest Substring with At Most Two Distinct Characters (Sliding Window) — Premium-locked problem; description not accessible.
- Max Consecutive Ones II (Sliding Window) — Premium-locked problem; description not accessible.
- Find Permutation (Stack) — Premium-locked problem; description not accessible.
- Ternary Expression Parser (Stack) — Premium-locked problem; description not accessible.
- Basic Calculator III (Stack) — Premium-locked problem; description not accessible.
- Max Stack (Stack) — Premium-locked problem; description not accessible.
- Check If a Number Is Majority Element in a Sorted Array (Binary Search) — Premium-locked problem; description not accessible.
- Missing Number In Arithmetic Progression (Binary Search) — Premium-locked problem; description not accessible.
- Binary Searchable Numbers in an Unsorted Array (Binary Search) — Premium-locked problem; description not accessible.
- Cutting Ribbons (Binary Search) — Premium-locked problem; description not accessible.
- Find the Index of the Large Integer (Binary Search) — Premium-locked problem; description not accessible.
- Leftmost Column With at Least a One (Binary Search) — Premium-locked problem; description not accessible.
- Missing Element in Sorted Array (Binary Search) — Premium-locked problem; description not accessible.
- Divide Chocolate (Binary Search) — Premium-locked problem; description not accessible.
- Maximum Average Subarray II (Binary Search) — Premium-locked problem; description not accessible.
- Minimize Max Distance to Gas Station (Binary Search) — Premium-locked problem; description not accessible.
- Delete N Nodes After M Nodes of a Linked List (Linked List) — Premium-locked problem; description not accessible.
- Insert into a Sorted Circular Linked List (Linked List) — Premium-locked problem; description not accessible.
- Plus One Linked List (Linked List) — Premium-locked problem; description not accessible.
- Print Immutable Linked List in Reverse (Linked List) — Premium-locked problem; description not accessible.
- Remove Duplicates From an Unsorted Linked List (Linked List) — Premium-locked problem; description not accessible.
- Closest Binary Search Tree Value (Trees) — Premium-locked problem; description not accessible.
- Binary Tree Longest Consecutive Sequence (Trees) — Premium-locked problem; description not accessible.
- Binary Tree Longest Consecutive Sequence II (Trees) — Premium-locked problem; description not accessible.
- Binary Tree Upside Down (Trees) — Premium-locked problem; description not accessible.
- Binary Tree Vertical Order Traversal (Trees) — Premium-locked problem; description not accessible.
- Boundary of Binary Tree (Trees) — Premium-locked problem; description not accessible.
- Clone N-ary Tree (Trees) — Premium-locked problem; description not accessible.
- Convert Binary Search Tree to Sorted Doubly Linked List (Trees) — Premium-locked problem; description not accessible.
- Count Univalue Subtrees (Trees) — Premium-locked problem; description not accessible.
- Diameter of N-Ary Tree (Trees) — Premium-locked problem; description not accessible.
- Find Leaves of Binary Tree (Trees) — Premium-locked problem; description not accessible.
- Find Root of N-Ary Tree (Trees) — Premium-locked problem; description not accessible.
- Inorder Successor in BST II (Trees) — Premium-locked problem; description not accessible.
- Largest BST Subtree (Trees) — Premium-locked problem; description not accessible.
- Lowest Common Ancestor of a Binary Tree III (Trees) — Premium-locked problem; description not accessible.
- Maximum Average Subtree (Trees) — Premium-locked problem; description not accessible.
- Nested List Weight Sum II (Trees) — Premium-locked problem; description not accessible.
- Tree Diameter (Trees) — Premium-locked problem; description not accessible.
- Two Sum BSTs (Trees) — Premium-locked problem; description not accessible.
- Verify Preorder Sequence in Binary Search Tree (Trees) — Premium-locked problem; description not accessible.
- Closest Binary Search Tree Value II (Trees) — Premium-locked problem; description not accessible.
- Encode N-ary Tree to Binary Tree (Trees) — Premium-locked problem; description not accessible. (Correct slug is encode-n-ary-tree-to-binary-tree.)
- Serialize and Deserialize N-ary Tree (Trees) — Premium-locked problem; description not accessible. (Correct slug is serialize-and-deserialize-n-ary-tree.)
- High Five (Heap / Priority Queue) — Premium-locked problem; description not accessible.
- Campus Bikes (Heap / Priority Queue) — Premium-locked problem; description not accessible.
- Maximum Transactions Without Negative Balance (Heap / Priority Queue) — Premium-locked problem; description not accessible.
- Minimum Cost to Connect Sticks (Heap / Priority Queue) — Premium-locked problem; description not accessible.
- Path With Maximum Minimum Value (Heap / Priority Queue) — Premium-locked problem; description not accessible.
- Rearrange String k Distance Apart (Heap / Priority Queue) — Premium-locked problem; description not accessible.
- Android Unlock Patterns (Backtracking) — Premium-locked problem; description not accessible.
- Brace Expansion (Backtracking) — Premium-locked problem; description not accessible.
- Factor Combinations (Backtracking) — Premium-locked problem; description not accessible.
- Strobogrammatic Number II (Backtracking) — Premium-locked problem; description not accessible.
- Word Pattern II (Backtracking) — Premium-locked problem; description not accessible.
- Robot Room Cleaner (Backtracking) — Premium-locked problem; description not accessible.
- Design File System (Tries) — Premium-locked problem; description not accessible.
- Design In-Memory File System (Tries) — Premium-locked problem; description not accessible.
- Design Search Autocomplete System (Tries) — Premium-locked problem; description not accessible.
- Graph Valid Tree (Graphs) — Premium-locked problem; description not accessible.
- Number of Connected Components In An Undirected Graph (Graphs) — Premium-locked problem; description not accessible.
- Walls And Gates (Graphs) — Premium-locked problem; description not accessible.
- All Paths from Source Lead to Destination (Graphs) — Premium-locked problem; description not accessible.
- Find the Celebrity (Graphs) — Premium-locked problem; description not accessible.
- Kill Process (Graphs) — Premium-locked problem; description not accessible.
- Minimum Knight Moves (Graphs) — Premium-locked problem; description not accessible.
- Nested List Weight Sum (Graphs) — Premium-locked problem; description not accessible.
- Number of Distinct Islands (Graphs) — Premium-locked problem; description not accessible.
- Parallel Courses (Graphs) — Premium-locked problem; description not accessible.
- Sentence Similarity II (Graphs) — Premium-locked problem; description not accessible.
- The Maze (Graphs) — Premium-locked problem; description not accessible.
- The Maze II (Graphs) — Premium-locked problem; description not accessible.
- Web Crawler (Graphs) — Premium-locked problem; description not accessible.
- Number of Distinct Islands II (Graphs) — Premium-locked problem; description not accessible.
- Number of Islands II (Graphs) — Premium-locked problem; description not accessible.
- Shortest Distance from All Buildings (Graphs) — Premium-locked problem; description not accessible.
- The Maze III (Graphs) — Premium-locked problem; description not accessible.
- Alien Dictionary (Advanced Graphs) — Premium-locked problem; description not accessible.
- Sequence Reconstruction (Advanced Graphs) — Premium-locked problem; description not accessible.
- 4 Keys Keyboard (1-D Dynamic Programming) — Premium-locked problem; description not accessible.
- Count Strictly Increasing Subarrays (1-D Dynamic Programming) — Premium-locked problem; description not accessible.
- Paint Fence (1-D Dynamic Programming) — Premium-locked problem; description not accessible.
- Paint House (1-D Dynamic Programming) — Premium-locked problem; description not accessible.
- Sentence Screen Fitting (1-D Dynamic Programming) — Premium-locked problem; description not accessible.
- Coin Path (1-D Dynamic Programming) — Premium-locked problem; description not accessible.
- Encode String with Shortest Length (1-D Dynamic Programming) — Premium-locked problem; description not accessible.
- Handshakes That Don't Cross (1-D Dynamic Programming) — Premium-locked problem; description not accessible.
- Optimal Account Balancing (1-D Dynamic Programming) — Premium-locked problem; description not accessible.
- Valid Palindrome III (1-D Dynamic Programming) — Premium-locked problem; description not accessible.
- Paint House II (2-D Dynamic Programming) — Premium-locked problem; description not accessible.
- How Many Apples Can You Put into the Basket (Greedy) — Premium-locked problem; description not accessible.
- Buildings With an Ocean View (Greedy) — Premium-locked problem; description not accessible.
- Put Boxes Into the Warehouse I (Greedy) — Premium-locked problem; description not accessible.
- Meeting Rooms (Intervals) — Premium-locked problem; description not accessible.
- Meeting Rooms II (Intervals) — Premium-locked problem; description not accessible.
- Missing Ranges (Intervals) — Premium-locked problem; description not accessible.
- Add Bold Tag in String (Intervals) — Premium-locked problem; description not accessible.
- Remove Interval (Intervals) — Premium-locked problem; description not accessible.
- Employee Free Time (Intervals) — Premium-locked problem; description not accessible.
- Armstrong Number (Math & Geometry) — Premium-locked problem; description not accessible.
- Count Substrings with Only One Distinct Letter (Math & Geometry) — Premium-locked problem; description not accessible.
- Guess the Majority in a Hidden Array (Math & Geometry) — Premium-locked problem; description not accessible.
- Line Reflection (Math & Geometry) — Premium-locked problem; description not accessible.
- Minimum Factorization (Math & Geometry) — Premium-locked problem; description not accessible.
- Best Meeting Point (Math & Geometry) — Premium-locked problem; description not accessible.
- Maximum Number of Ones (Math & Geometry) — Premium-locked problem; description not accessible.
- Count Triplets with Even XOR Set Bits I (Bit Manipulation) — Premium-locked problem; description not accessible.
- IP to CIDR (Bit Manipulation) — Premium-locked problem; description not accessible.
- Array of Objects to Matrix (JavaScript) — Premium-locked problem; description not accessible.
- Convert Object to JSON String (JavaScript) — Premium-locked problem; description not accessible.
- Curry (JavaScript) — Premium-locked problem; description not accessible.
- Difference Between Two Objects (JavaScript) — Premium-locked problem; description not accessible. (Correct slug is 'differences-between-two-objects'; original URL 404s.)
- JSON Deep Equal (JavaScript) — Premium-locked problem; description not accessible.
- Promise Pool (JavaScript) — Premium-locked problem; description not accessible.
- Throttle (JavaScript) — Premium-locked problem; description not accessible.

</details>

## 🧩 Using this data
- Load `data/problem_statements.json`, filter by `topic`/`tier`/`difficulty`/`status == "ok"` exactly like [[Project ideas/DailyDSA/Full DSA Problem Guide|Full DSA Problem Guide]]'s tables — this file is that same pool with `statement_markdown` filled in.
- For a `status: "failed"` (Premium-locked) problem the AI selector should either skip it or fall back to NeetCode's own free written explanation where available — never invent a LeetCode statement for a paywalled problem.
- The Contract (function signature + return format) is still separate — not scraped here. This file only carries statement/examples/constraints text, not per-language starter code.

---

## 🔗 Related Notes
- [[Project ideas/DailyDSA/DailyDSA|DailyDSA — main project note]]
- [[Project ideas/DailyDSA/Full DSA Problem Guide|Full DSA Problem Guide]] — the structural pool (titles/difficulty/tier) this file adds real statements to
- [[Project ideas/DailyDSA/NeetCode Roadmap Data|NeetCode Roadmap Data]] — Skill Map seed
- [[Project ideas/Index|⬅️ Back to Project Index]]