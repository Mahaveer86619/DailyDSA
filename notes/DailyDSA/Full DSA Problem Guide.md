# 🧩 Full DSA Problem Guide — Deduplicated

---
**Tags:** #project #reference #dailydsa #data #dsa
**Status:** Reference (Scraped + Deduplicated Data)
**Source:** All four of NeetCode's own curated lists — [Blind 75](https://neetcode.io/practice/practice/blind75), [NeetCode 150](https://neetcode.io/practice/practice/neetcode150), [NeetCode 250](https://neetcode.io/practice/practice/neetcode250), [NeetCode All](https://neetcode.io/practice/practice/allNC) — scraped 2026-08-20 via browser automation, deduplicated by exact problem title within each of the 18 roadmap topics (+ a 19th "JavaScript" bonus topic that's `All`-only). Personal-use reference only — do not redistribute in bulk.

---

## 🌟 What this is
This is the **complete, deduplicated problem pool** behind [[Project ideas/DailyDSA/DailyDSA|DailyDSA]] — every problem across all four of NeetCode's tiers, merged into one list per topic with no repeats. It supersedes the "NeetCode 150 only" seed in [[Project ideas/DailyDSA/NeetCode Roadmap Data|NeetCode Roadmap Data]] as the full pool DailyDSA's AI selector and personalized-plan-by-timeframe feature draw from.

**Verified structural fact:** every tier is an exact subset of the next — Blind 75 ⊆ NeetCode 150 ⊆ NeetCode 250 ⊆ NeetCode All. Deduplicating by exact title across all four and counting unique problems per topic reproduces each tier's published total exactly (75 / 150 / 250 / 973), which confirms none of NeetCode's own tiers quietly swap out problems as they grow — they only ever add.

Because of that nesting, every problem below only needs **one** tag: the *earliest* (smallest) tier it first appears in. That single tag fully implies membership in every larger tier too — a problem tagged "🧠 B75" is automatically also in 150, 250, and All; a problem tagged "🌎 All" is *only* in the 973-problem pool, not in any curated tier.

| Tag | Tier | Meaning |
|---|---|---|
| 🧠 B75 | Blind 75 | Also in 150, 250, and All — the tightest, most load-bearing 75 |
| 🚀 150 | NeetCode 150 | Also in 250 and All — the standard "learn the patterns" set |
| 🦄 250 | NeetCode 250 | Also in All — broader beginner-friendly coverage |
| 🌎 All | NeetCode All only | The 723-problem overflow pool NeetCode itself calls "not structured, just for picking random problems" |

## 🤖 How this feeds the AI selector + personalized plan
This table is the raw material for two DailyDSA features from the original idea note:

- **AI question selection.** The AI picking "what's next" isn't guessing blind — it filters this pool by topic (current Skill Map node), difficulty, and tier, then picks. A tight timeframe biases toward low-index rows (Blind 75 / 150 tier, i.e. the highest-leverage problems per topic); a longer timeframe or a request to "go deep" on a topic pulls further down the same topic's table into 250/All-tier rows.
- **Personalized plan from a timeframe input.** Given "I have 6 weeks," the planner's job becomes: walk the 18 topics in [[Project ideas/DailyDSA/NeetCode Roadmap Data|roadmap order]], and for each topic take as many rows from the top of that topic's table as the time budget allows — Blind 75 rows first (highest signal-per-problem), then 150-tier, then 250-tier, only reaching into All-tier rows if the timeframe is generous or the user explicitly wants extra reps on a weak topic. Short timeframe → mostly Blind-75-tagged rows across all 18 topics (a true 75-problem sprint); long timeframe → the planner can go all the way down into All-tagged rows for topics the user is weak on.
- **Refine Mode's source of "harder version of a problem you already solved."** Within one topic, an All-tier or 250-tier row is a natural "now do a less standard one" follow-up to a Blind-75/150 row the user already cleared.

## ⚠️ What this file does *not* have yet
Only **topic, title, difficulty, and tier** — the structural skeleton. Still missing per-problem: the actual statement/constraints/examples, and the per-language starter signature (the Contract). Those get pulled from LeetCode/NeetCode only for whichever problem is actually about to enter rotation, not pre-fetched for all 973 up front.

---

## 📊 Per-Topic Totals

| Topic | Blind 75 | NeetCode 150 | NeetCode 250 | NeetCode All |
|---|---|---|---|---|
| Arrays & Hashing | 8 | 9 | 22 | 175 |
| Two Pointers | 3 | 5 | 13 | 43 |
| Sliding Window | 4 | 6 | 9 | 41 |
| Stack | 1 | 6 | 14 | 39 |
| Binary Search | 2 | 7 | 14 | 43 |
| Linked List | 6 | 11 | 14 | 40 |
| Trees | 11 | 15 | 23 | 93 |
| Heap / Priority Queue | 1 | 7 | 12 | 33 |
| Backtracking | 2 | 10 | 17 | 36 |
| Tries | 3 | 3 | 4 | 12 |
| Graphs | 6 | 13 | 21 | 71 |
| Advanced Graphs | 1 | 6 | 10 | 30 |
| 1-D Dynamic Programming | 10 | 12 | 17 | 55 |
| 2-D Dynamic Programming | 2 | 11 | 16 | 50 |
| Greedy | 2 | 8 | 14 | 67 |
| Intervals | 5 | 6 | 7 | 21 |
| Math & Geometry | 3 | 8 | 13 | 63 |
| Bit Manipulation | 5 | 7 | 10 | 31 |
| JavaScript | 0 | 0 | 0 | 30 |
| **Total (unique)** | **75** | **150** | **250** | **973** |

## 🧩 Full Problem List by Topic

Each row's tier badge is the *earliest* tier the problem appears in — since every tier is a strict superset of the smaller ones (Blind 75 ⊆ 150 ⊆ 250 ⊆ All, verified by exact-title dedup), that single badge fully implies membership in every larger tier too.

### Arrays & Hashing (175)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Contains Duplicate | 🟢 Easy | 🧠 B75 |
| 2 | Two Sum | 🟢 Easy | 🧠 B75 |
| 3 | Valid Anagram | 🟢 Easy | 🧠 B75 |
| 4 | Encode and Decode Strings | 🟡 Medium | 🧠 B75 |
| 5 | Group Anagrams | 🟡 Medium | 🧠 B75 |
| 6 | Longest Consecutive Sequence | 🟡 Medium | 🧠 B75 |
| 7 | Product of Array Except Self | 🟡 Medium | 🧠 B75 |
| 8 | Top K Frequent Elements | 🟡 Medium | 🧠 B75 |
| 9 | Valid Sudoku | 🟡 Medium | 🚀 150 |
| 10 | Concatenation of Array | 🟢 Easy | 🦄 250 |
| 11 | Design HashMap | 🟢 Easy | 🦄 250 |
| 12 | Design HashSet | 🟢 Easy | 🦄 250 |
| 13 | Longest Common Prefix | 🟢 Easy | 🦄 250 |
| 14 | Majority Element | 🟢 Easy | 🦄 250 |
| 15 | Remove Element | 🟢 Easy | 🦄 250 |
| 16 | Best Time to Buy And Sell Stock II | 🟡 Medium | 🦄 250 |
| 17 | Majority Element II | 🟡 Medium | 🦄 250 |
| 18 | Range Sum Query 2D Immutable | 🟡 Medium | 🦄 250 |
| 19 | Sort Colors | 🟡 Medium | 🦄 250 |
| 20 | Sort an Array | 🟡 Medium | 🦄 250 |
| 21 | Subarray Sum Equals K | 🟡 Medium | 🦄 250 |
| 22 | First Missing Positive | 🔴 Hard | 🦄 250 |
| 23 | Array Transformation | 🟢 Easy | 🌎 All |
| 24 | Can Place Flowers | 🟢 Easy | 🌎 All |
| 25 | Check if Array Is Sorted and Rotated | 🟢 Easy | 🌎 All |
| 26 | Circular Sentence | 🟢 Easy | 🌎 All |
| 27 | Confusing Number | 🟢 Easy | 🌎 All |
| 28 | Count the Number of Consistent Strings | 🟢 Easy | 🌎 All |
| 29 | Counting Elements | 🟢 Easy | 🌎 All |
| 30 | Design Compressed String Iterator | 🟢 Easy | 🌎 All |
| 31 | Design Parking System | 🟢 Easy | 🌎 All |
| 32 | Destination City | 🟢 Easy | 🌎 All |
| 33 | Divide Array Into Equal Pairs | 🟢 Easy | 🌎 All |
| 34 | Find All Numbers Disappeared in An Array | 🟢 Easy | 🌎 All |
| 35 | Find Anagram Mappings | 🟢 Easy | 🌎 All |
| 36 | Find Common Characters | 🟢 Easy | 🌎 All |
| 37 | Find Lucky Integer in an Array | 🟢 Easy | 🌎 All |
| 38 | Find Missing and Repeated Values | 🟢 Easy | 🌎 All |
| 39 | Find Pivot Index | 🟢 Easy | 🌎 All |
| 40 | Find The Index of The First Occurrence in a String | 🟢 Easy | 🌎 All |
| 41 | Find Words That Can Be Formed by Characters | 🟢 Easy | 🌎 All |
| 42 | Find the Difference of Two Arrays | 🟢 Easy | 🌎 All |
| 43 | First Unique Character in a String | 🟢 Easy | 🌎 All |
| 44 | Height Checker | 🟢 Easy | 🌎 All |
| 45 | Intersection of Two Arrays | 🟢 Easy | 🌎 All |
| 46 | Is Subsequence | 🟢 Easy | 🌎 All |
| 47 | Isomorphic Strings | 🟢 Easy | 🌎 All |
| 48 | Kth Distinct String in an Array | 🟢 Easy | 🌎 All |
| 49 | Largest 3-Same-Digit Number in String | 🟢 Easy | 🌎 All |
| 50 | Largest Substring Between Two Equal Characters | 🟢 Easy | 🌎 All |
| 51 | Largest Unique Number | 🟢 Easy | 🌎 All |
| 52 | Length of Last Word | 🟢 Easy | 🌎 All |
| 53 | Logger Rate Limiter | 🟢 Easy | 🌎 All |
| 54 | Longest Palindrome | 🟢 Easy | 🌎 All |
| 55 | Longest Strictly Increasing or Strictly Decreasing Subarray | 🟢 Easy | 🌎 All |
| 56 | Max Consecutive Ones | 🟢 Easy | 🌎 All |
| 57 | Maximum Ascending Subarray Sum | 🟢 Easy | 🌎 All |
| 58 | Maximum Difference Between Even and Odd Frequency I | 🟢 Easy | 🌎 All |
| 59 | Maximum Number of Balloons | 🟢 Easy | 🌎 All |
| 60 | Maximum Product Difference Between Two Pairs | 🟢 Easy | 🌎 All |
| 61 | Maximum Score After Splitting a String | 🟢 Easy | 🌎 All |
| 62 | Minimum Changes To Make Alternating Binary String | 🟢 Easy | 🌎 All |
| 63 | Monotonic Array | 🟢 Easy | 🌎 All |
| 64 | Moving Average from Data Stream | 🟢 Easy | 🌎 All |
| 65 | Next Greater Element I | 🟢 Easy | 🌎 All |
| 66 | Number of Good Pairs | 🟢 Easy | 🌎 All |
| 67 | Number of Senior Citizens | 🟢 Easy | 🌎 All |
| 68 | Number of Students Unable to Eat Lunch | 🟢 Easy | 🌎 All |
| 69 | Palindrome Permutation | 🟢 Easy | 🌎 All |
| 70 | Pascal's Triangle II | 🟢 Easy | 🌎 All |
| 71 | Pascals Triangle | 🟢 Easy | 🌎 All |
| 72 | Path Crossing | 🟢 Easy | 🌎 All |
| 73 | Perform String Shifts | 🟢 Easy | 🌎 All |
| 74 | Range Sum Query - Immutable | 🟢 Easy | 🌎 All |
| 75 | Ransom Note | 🟢 Easy | 🌎 All |
| 76 | Redistribute Characters to Make All Strings Equal | 🟢 Easy | 🌎 All |
| 77 | Relative Sort Array | 🟢 Easy | 🌎 All |
| 78 | Replace Elements With Greatest Element On Right Side | 🟢 Easy | 🌎 All |
| 79 | Score of a String | 🟢 Easy | 🌎 All |
| 80 | Sentence Similarity | 🟢 Easy | 🌎 All |
| 81 | Set Mismatch | 🟢 Easy | 🌎 All |
| 82 | Shortest Word Distance | 🟢 Easy | 🌎 All |
| 83 | Sign of the Product of an Array | 🟢 Easy | 🌎 All |
| 84 | Single-Row Keyboard | 🟢 Easy | 🌎 All |
| 85 | Sort Array by Increasing Frequency | 🟢 Easy | 🌎 All |
| 86 | Sort the People | 🟢 Easy | 🌎 All |
| 87 | Special Array I | 🟢 Easy | 🌎 All |
| 88 | Special Array with X Elements Greater than or Equal X | 🟢 Easy | 🌎 All |
| 89 | String Matching in an Array | 🟢 Easy | 🌎 All |
| 90 | Time Needed to Buy Tickets | 🟢 Easy | 🌎 All |
| 91 | Uncommon Words from Two Sentences | 🟢 Easy | 🌎 All |
| 92 | Unique Email Addresses | 🟢 Easy | 🌎 All |
| 93 | Valid Word Square | 🟢 Easy | 🌎 All |
| 94 | Word Pattern | 🟢 Easy | 🌎 All |
| 95 | Analyze User Website Visit Pattern | 🟡 Medium | 🌎 All |
| 96 | Append Characters to String to Make Subsequence | 🟡 Medium | 🌎 All |
| 97 | Apply Substitutions | 🟡 Medium | 🌎 All |
| 98 | Average Waiting Time | 🟡 Medium | 🌎 All |
| 99 | Brick Wall | 🟡 Medium | 🌎 All |
| 100 | Brightest Position on Street | 🟡 Medium | 🌎 All |
| 101 | Candy Crush | 🟡 Medium | 🌎 All |
| 102 | Champagne Tower | 🟡 Medium | 🌎 All |
| 103 | Check if a String Contains all Binary Codes of Size K | 🟡 Medium | 🌎 All |
| 104 | Contiguous Array | 🟡 Medium | 🌎 All |
| 105 | Continuous Subarray Sum | 🟡 Medium | 🌎 All |
| 106 | Convert an Array Into a 2D Array With Conditions | 🟡 Medium | 🌎 All |
| 107 | Count Number of Bad Pairs | 🟡 Medium | 🌎 All |
| 108 | Count Unguarded Cells in the Grid | 🟡 Medium | 🌎 All |
| 109 | Count Vowel Strings in Ranges | 🟡 Medium | 🌎 All |
| 110 | Custom Sort String | 🟡 Medium | 🌎 All |
| 111 | Design A Leaderboard | 🟡 Medium | 🌎 All |
| 112 | Design Hit Counter | 🟡 Medium | 🌎 All |
| 113 | Design Log Storage System | 🟡 Medium | 🌎 All |
| 114 | Design Phone Directory | 🟡 Medium | 🌎 All |
| 115 | Design Snake Game | 🟡 Medium | 🌎 All |
| 116 | Design Tic-Tac-Toe | 🟡 Medium | 🌎 All |
| 117 | Design Underground System | 🟡 Medium | 🌎 All |
| 118 | Design a Food Rating System | 🟡 Medium | 🌎 All |
| 119 | Divide Array Into Arrays With Max Difference | 🟡 Medium | 🌎 All |
| 120 | Dot Product of Two Sparse Vectors | 🟡 Medium | 🌎 All |
| 121 | Encode and Decode TinyURL | 🟡 Medium | 🌎 All |
| 122 | Find All Anagrams in a String | 🟡 Medium | 🌎 All |
| 123 | Find All Duplicates in an Array | 🟡 Medium | 🌎 All |
| 124 | Find Polygon with the Largest Perimeter | 🟡 Medium | 🌎 All |
| 125 | Find Smallest Common Element in All Rows | 🟡 Medium | 🌎 All |
| 126 | Find the Length of the Longest Common Prefix | 🟡 Medium | 🌎 All |
| 127 | First Unique Number | 🟡 Medium | 🌎 All |
| 128 | Grid Game | 🟡 Medium | 🌎 All |
| 129 | Group Shifted Strings | 🟡 Medium | 🌎 All |
| 130 | Insert Delete Get Random O(1) | 🟡 Medium | 🌎 All |
| 131 | Largest Number | 🟡 Medium | 🌎 All |
| 132 | Lonely Pixel I | 🟡 Medium | 🌎 All |
| 133 | Make Sum Divisible by P | 🟡 Medium | 🌎 All |
| 134 | Maximum Distance in Arrays | 🟡 Medium | 🌎 All |
| 135 | Maximum Product of The Length of Two Palindromic Subsequences | 🟡 Medium | 🌎 All |
| 136 | Minimum Index of a Valid Split | 🟡 Medium | 🌎 All |
| 137 | Minimum Number of Operations to Make Array Empty | 🟡 Medium | 🌎 All |
| 138 | Minimum Number of Operations to Move All Balls to Each Box | 🟡 Medium | 🌎 All |
| 139 | Minimum Number of Swaps to Make The String Balanced | 🟡 Medium | 🌎 All |
| 140 | Minimum Penalty for a Shop | 🟡 Medium | 🌎 All |
| 141 | Minimum Remove to Make Valid Parentheses | 🟡 Medium | 🌎 All |
| 142 | Non Decreasing Array | 🟡 Medium | 🌎 All |
| 143 | Number of Pairs of Interchangeable Rectangles | 🟡 Medium | 🌎 All |
| 144 | Number of Sub-arrays With Odd Sum | 🟡 Medium | 🌎 All |
| 145 | Number of Ways to Split Array | 🟡 Medium | 🌎 All |
| 146 | Number of Zero-Filled Subarrays | 🟡 Medium | 🌎 All |
| 147 | One Edit Distance | 🟡 Medium | 🌎 All |
| 148 | Optimal Partition of String | 🟡 Medium | 🌎 All |
| 149 | Push Dominoes | 🟡 Medium | 🌎 All |
| 150 | Range Sum Query 2D - Mutable | 🟡 Medium | 🌎 All |
| 151 | Repeated DNA Sequences | 🟡 Medium | 🌎 All |
| 152 | Reverse Words in a String II | 🟡 Medium | 🌎 All |
| 153 | Sequential Digits | 🟡 Medium | 🌎 All |
| 154 | Shifting Letters II | 🟡 Medium | 🌎 All |
| 155 | Shortest Way to Form String | 🟡 Medium | 🌎 All |
| 156 | Shortest Word Distance II | 🟡 Medium | 🌎 All |
| 157 | Sort Characters By Frequency | 🟡 Medium | 🌎 All |
| 158 | Sort the Jumbled Numbers | 🟡 Medium | 🌎 All |
| 159 | Sparse Matrix Multiplication | 🟡 Medium | 🌎 All |
| 160 | Split Concatenated Strings | 🟡 Medium | 🌎 All |
| 161 | Subarray Sums Divisible by K | 🟡 Medium | 🌎 All |
| 162 | Sum of Absolute Differences in a Sorted Array | 🟡 Medium | 🌎 All |
| 163 | Synonymous Sentences | 🟡 Medium | 🌎 All |
| 164 | The Earliest Moment When Everyone Become Friends | 🟡 Medium | 🌎 All |
| 165 | Unique Length 3 Palindromic Subsequences | 🟡 Medium | 🌎 All |
| 166 | Wiggle Sort | 🟡 Medium | 🌎 All |
| 167 | Word Subsets | 🟡 Medium | 🌎 All |
| 168 | Zigzag Iterator | 🟡 Medium | 🌎 All |
| 169 | Design Excel Sum Formula | 🔴 Hard | 🌎 All |
| 170 | Naming a Company | 🔴 Hard | 🌎 All |
| 171 | Number of Ships in a Rectangle | 🔴 Hard | 🌎 All |
| 172 | Number of Submatrices that Sum to Target | 🔴 Hard | 🌎 All |
| 173 | Shortest Palindrome | 🔴 Hard | 🌎 All |
| 174 | Text Justification | 🔴 Hard | 🌎 All |
| 175 | Time Taken to Cross the Door | 🔴 Hard | 🌎 All |

### Two Pointers (43)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Valid Palindrome | 🟢 Easy | 🧠 B75 |
| 2 | 3Sum | 🟡 Medium | 🧠 B75 |
| 3 | Container With Most Water | 🟡 Medium | 🧠 B75 |
| 4 | Two Sum II Input Array Is Sorted | 🟡 Medium | 🚀 150 |
| 5 | Trapping Rain Water | 🔴 Hard | 🚀 150 |
| 6 | Merge Sorted Array | 🟢 Easy | 🦄 250 |
| 7 | Merge Strings Alternately | 🟢 Easy | 🦄 250 |
| 8 | Remove Duplicates From Sorted Array | 🟢 Easy | 🦄 250 |
| 9 | Reverse String | 🟢 Easy | 🦄 250 |
| 10 | Valid Palindrome II | 🟢 Easy | 🦄 250 |
| 11 | 4Sum | 🟡 Medium | 🦄 250 |
| 12 | Boats to Save People | 🟡 Medium | 🦄 250 |
| 13 | Rotate Array | 🟡 Medium | 🦄 250 |
| 14 | Apply Operations to an Array | 🟢 Easy | 🌎 All |
| 15 | Assign Cookies | 🟢 Easy | 🌎 All |
| 16 | Backspace String Compare | 🟢 Easy | 🌎 All |
| 17 | Check If Two String Arrays are Equivalent | 🟢 Easy | 🌎 All |
| 18 | Find First Palindromic String in the Array | 🟢 Easy | 🌎 All |
| 19 | Merge Two 2D Arrays by Summing Values | 🟢 Easy | 🌎 All |
| 20 | Move Zeroes | 🟢 Easy | 🌎 All |
| 21 | Reverse Words in a String III | 🟢 Easy | 🌎 All |
| 22 | Sort Array by Parity | 🟢 Easy | 🌎 All |
| 23 | Squares of a Sorted Array | 🟢 Easy | 🌎 All |
| 24 | Strobogrammatic Number | 🟢 Easy | 🌎 All |
| 25 | Two Sum Less Than K | 🟢 Easy | 🌎 All |
| 26 | Valid Word Abbreviation | 🟢 Easy | 🌎 All |
| 27 | 3Sum Smaller | 🟡 Medium | 🌎 All |
| 28 | Adding Spaces to a String | 🟡 Medium | 🌎 All |
| 29 | Array With Elements Not Equal to Average of Neighbors | 🟡 Medium | 🌎 All |
| 30 | Bag of Tokens | 🟡 Medium | 🌎 All |
| 31 | Divide Players Into Teams of Equal Skill | 🟡 Medium | 🌎 All |
| 32 | K-th Symbol in Grammar | 🟡 Medium | 🌎 All |
| 33 | Meeting Scheduler | 🟡 Medium | 🌎 All |
| 34 | Minimum Length of String after Deleting Similar Ends | 🟡 Medium | 🌎 All |
| 35 | Minimum Time To Make Rope Colorful | 🟡 Medium | 🌎 All |
| 36 | Number of Subsequences That Satisfy The Given Sum Condition | 🟡 Medium | 🌎 All |
| 37 | Partition Array According to Given Pivot | 🟡 Medium | 🌎 All |
| 38 | Product of Two Run Length Encoded Arrays | 🟡 Medium | 🌎 All |
| 39 | Rearrange Array Elements by Sign | 🟡 Medium | 🌎 All |
| 40 | Remove Duplicates From Sorted Array II | 🟡 Medium | 🌎 All |
| 41 | Sentence Similarity III | 🟡 Medium | 🌎 All |
| 42 | Sort Transformed Array | 🟡 Medium | 🌎 All |
| 43 | String Compression | 🟡 Medium | 🌎 All |

### Sliding Window (41)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Best Time to Buy And Sell Stock | 🟢 Easy | 🧠 B75 |
| 2 | Longest Repeating Character Replacement | 🟡 Medium | 🧠 B75 |
| 3 | Longest Substring Without Repeating Characters | 🟡 Medium | 🧠 B75 |
| 4 | Minimum Window Substring | 🔴 Hard | 🧠 B75 |
| 5 | Permutation In String | 🟡 Medium | 🚀 150 |
| 6 | Sliding Window Maximum | 🔴 Hard | 🚀 150 |
| 7 | Contains Duplicate II | 🟢 Easy | 🦄 250 |
| 8 | Find K Closest Elements | 🟡 Medium | 🦄 250 |
| 9 | Minimum Size Subarray Sum | 🟡 Medium | 🦄 250 |
| 10 | Defuse the Bomb | 🟢 Easy | 🌎 All |
| 11 | Minimum Difference Between Highest And Lowest of K Scores | 🟢 Easy | 🌎 All |
| 12 | Minimum Recolors to Get K Consecutive Black Blocks | 🟢 Easy | 🌎 All |
| 13 | Alternating Groups II | 🟡 Medium | 🌎 All |
| 14 | Binary Subarrays with Sum | 🟡 Medium | 🌎 All |
| 15 | Count Number of Nice Subarrays | 🟡 Medium | 🌎 All |
| 16 | Count Subarrays Where Max Element Appears at Least K Times | 🟡 Medium | 🌎 All |
| 17 | Count of Substrings Containing Every Vowel and K Consonants II | 🟡 Medium | 🌎 All |
| 18 | Find K-Length Substrings With No Repeated Characters | 🟡 Medium | 🌎 All |
| 19 | Find the Power of K-Size Subarrays I | 🟡 Medium | 🌎 All |
| 20 | Frequency of The Most Frequent Element | 🟡 Medium | 🌎 All |
| 21 | Fruit into Basket | 🟡 Medium | 🌎 All |
| 22 | Get Equal Substrings Within Budget | 🟡 Medium | 🌎 All |
| 23 | Grumpy Bookstore Owner | 🟡 Medium | 🌎 All |
| 24 | Length of Longest Subarray With at Most K Frequency | 🟡 Medium | 🌎 All |
| 25 | Longest Continuous Subarray With Absolute Diff Less Than or Equal to Limit | 🟡 Medium | 🌎 All |
| 26 | Longest Substring with At Most K Distinct Characters | 🟡 Medium | 🌎 All |
| 27 | Longest Substring with At Most Two Distinct Characters | 🟡 Medium | 🌎 All |
| 28 | Max Consecutive Ones II | 🟡 Medium | 🌎 All |
| 29 | Max Consecutive Ones III | 🟡 Medium | 🌎 All |
| 30 | Maximum Beauty of an Array After Applying Operation | 🟡 Medium | 🌎 All |
| 31 | Maximum Number of Vowels in a Substring of Given Length | 🟡 Medium | 🌎 All |
| 32 | Maximum Sum of Distinct Subarrays With Length K | 🟡 Medium | 🌎 All |
| 33 | Minimum Number of Flips to Make The Binary String Alternating | 🟡 Medium | 🌎 All |
| 34 | Minimum Operations to Reduce X to Zero | 🟡 Medium | 🌎 All |
| 35 | Number of Sub Arrays of Size K and Avg Greater than or Equal to Threshold | 🟡 Medium | 🌎 All |
| 36 | Number of Substrings Containing All Three Characters | 🟡 Medium | 🌎 All |
| 37 | Subarray Product Less Than K | 🟡 Medium | 🌎 All |
| 38 | Take K of Each Character From Left and Right | 🟡 Medium | 🌎 All |
| 39 | Minimum Number of Operations to Make Array Continuous | 🔴 Hard | 🌎 All |
| 40 | Smallest Range Covering Elements from K Lists | 🔴 Hard | 🌎 All |
| 41 | Subarrays with K Different Integers | 🔴 Hard | 🌎 All |

### Stack (39)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Valid Parentheses | 🟢 Easy | 🧠 B75 |
| 2 | Car Fleet | 🟡 Medium | 🚀 150 |
| 3 | Daily Temperatures | 🟡 Medium | 🚀 150 |
| 4 | Evaluate Reverse Polish Notation | 🟡 Medium | 🚀 150 |
| 5 | Min Stack | 🟡 Medium | 🚀 150 |
| 6 | Largest Rectangle In Histogram | 🔴 Hard | 🚀 150 |
| 7 | Baseball Game | 🟢 Easy | 🦄 250 |
| 8 | Implement Queue using Stacks | 🟢 Easy | 🦄 250 |
| 9 | Implement Stack Using Queues | 🟢 Easy | 🦄 250 |
| 10 | Asteroid Collision | 🟡 Medium | 🦄 250 |
| 11 | Decode String | 🟡 Medium | 🦄 250 |
| 12 | Online Stock Span | 🟡 Medium | 🦄 250 |
| 13 | Simplify Path | 🟡 Medium | 🦄 250 |
| 14 | Maximum Frequency Stack | 🔴 Hard | 🦄 250 |
| 15 | Clear Digits | 🟢 Easy | 🌎 All |
| 16 | Crawler Log Folder | 🟢 Easy | 🌎 All |
| 17 | Final Prices With a Special Discount in a Shop | 🟢 Easy | 🌎 All |
| 18 | Make The String Great | 🟢 Easy | 🌎 All |
| 19 | Minimum String Length After Removing Substrings | 🟢 Easy | 🌎 All |
| 20 | 132 Pattern | 🟡 Medium | 🌎 All |
| 21 | Basic Calculator II | 🟡 Medium | 🌎 All |
| 22 | Find Permutation | 🟡 Medium | 🌎 All |
| 23 | Flatten Nested List Iterator | 🟡 Medium | 🌎 All |
| 24 | Maximum Width Ramp | 🟡 Medium | 🌎 All |
| 25 | Minimum Add to Make Parentheses Valid | 🟡 Medium | 🌎 All |
| 26 | Remove All Adjacent Duplicates In String II | 🟡 Medium | 🌎 All |
| 27 | Remove K Digits | 🟡 Medium | 🌎 All |
| 28 | Removing Stars From a String | 🟡 Medium | 🌎 All |
| 29 | Reverse Substrings Between Each Pair of Parentheses | 🟡 Medium | 🌎 All |
| 30 | Sum of Subarray Minimums | 🟡 Medium | 🌎 All |
| 31 | Ternary Expression Parser | 🟡 Medium | 🌎 All |
| 32 | Validate Stack Sequences | 🟡 Medium | 🌎 All |
| 33 | Basic Calculator III | 🔴 Hard | 🌎 All |
| 34 | Max Stack | 🔴 Hard | 🌎 All |
| 35 | Number of Atoms | 🔴 Hard | 🌎 All |
| 36 | Number of Visible People in a Queue | 🔴 Hard | 🌎 All |
| 37 | Parsing A Boolean Expression | 🔴 Hard | 🌎 All |
| 38 | Robot Collisions | 🔴 Hard | 🌎 All |
| 39 | Shortest Subarray with Sum at Least K | 🔴 Hard | 🌎 All |

### Binary Search (43)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Find Minimum In Rotated Sorted Array | 🟡 Medium | 🧠 B75 |
| 2 | Search In Rotated Sorted Array | 🟡 Medium | 🧠 B75 |
| 3 | Binary Search | 🟢 Easy | 🚀 150 |
| 4 | Koko Eating Bananas | 🟡 Medium | 🚀 150 |
| 5 | Search a 2D Matrix | 🟡 Medium | 🚀 150 |
| 6 | Time Based Key Value Store | 🟡 Medium | 🚀 150 |
| 7 | Median of Two Sorted Arrays | 🔴 Hard | 🚀 150 |
| 8 | Guess Number Higher Or Lower | 🟢 Easy | 🦄 250 |
| 9 | Search Insert Position | 🟢 Easy | 🦄 250 |
| 10 | Sqrt(x) | 🟢 Easy | 🦄 250 |
| 11 | Capacity to Ship Packages Within D Days | 🟡 Medium | 🦄 250 |
| 12 | Search In Rotated Sorted Array II | 🟡 Medium | 🦄 250 |
| 13 | Find in Mountain Array | 🔴 Hard | 🦄 250 |
| 14 | Split Array Largest Sum | 🔴 Hard | 🦄 250 |
| 15 | Arranging Coins | 🟢 Easy | 🌎 All |
| 16 | Check If a Number Is Majority Element in a Sorted Array | 🟢 Easy | 🌎 All |
| 17 | Missing Number In Arithmetic Progression | 🟢 Easy | 🌎 All |
| 18 | Valid Perfect Square | 🟢 Easy | 🌎 All |
| 19 | Binary Searchable Numbers in an Unsorted Array | 🟡 Medium | 🌎 All |
| 20 | Count the Number of Fair Pairs | 🟡 Medium | 🌎 All |
| 21 | Cutting Ribbons | 🟡 Medium | 🌎 All |
| 22 | Find First And Last Position of Element In Sorted Array | 🟡 Medium | 🌎 All |
| 23 | Find Peak Element | 🟡 Medium | 🌎 All |
| 24 | Find the Index of the Large Integer | 🟡 Medium | 🌎 All |
| 25 | House Robber IV | 🟡 Medium | 🌎 All |
| 26 | Leftmost Column With at Least a One | 🟡 Medium | 🌎 All |
| 27 | Maximum Candies Allocated to K Children | 🟡 Medium | 🌎 All |
| 28 | Maximum Number of Removable Characters | 🟡 Medium | 🌎 All |
| 29 | Minimize the Maximum Difference of Pairs | 🟡 Medium | 🌎 All |
| 30 | Minimized Maximum of Products Distributed to Any Store | 🟡 Medium | 🌎 All |
| 31 | Minimum Limit of Balls in a Bag | 🟡 Medium | 🌎 All |
| 32 | Minimum Time to Repair Cars | 🟡 Medium | 🌎 All |
| 33 | Missing Element in Sorted Array | 🟡 Medium | 🌎 All |
| 34 | Most Beautiful Item for Each Query | 🟡 Medium | 🌎 All |
| 35 | Random Pick with Weight | 🟡 Medium | 🌎 All |
| 36 | Search Suggestions System | 🟡 Medium | 🌎 All |
| 37 | Single Element in a Sorted Array | 🟡 Medium | 🌎 All |
| 38 | Successful Pairs of Spells and Potions | 🟡 Medium | 🌎 All |
| 39 | Divide Chocolate | 🔴 Hard | 🌎 All |
| 40 | Find K-th Smallest Pair Distance | 🔴 Hard | 🌎 All |
| 41 | Kth Smallest Product of Two Sorted Arrays | 🔴 Hard | 🌎 All |
| 42 | Maximum Average Subarray II | 🔴 Hard | 🌎 All |
| 43 | Minimize Max Distance to Gas Station | 🔴 Hard | 🌎 All |

### Linked List (40)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Linked List Cycle | 🟢 Easy | 🧠 B75 |
| 2 | Merge Two Sorted Lists | 🟢 Easy | 🧠 B75 |
| 3 | Reverse Linked List | 🟢 Easy | 🧠 B75 |
| 4 | Remove Nth Node From End of List | 🟡 Medium | 🧠 B75 |
| 5 | Reorder List | 🟡 Medium | 🧠 B75 |
| 6 | Merge K Sorted Lists | 🔴 Hard | 🧠 B75 |
| 7 | Add Two Numbers | 🟡 Medium | 🚀 150 |
| 8 | Copy List With Random Pointer | 🟡 Medium | 🚀 150 |
| 9 | Find The Duplicate Number | 🟡 Medium | 🚀 150 |
| 10 | LRU Cache | 🟡 Medium | 🚀 150 |
| 11 | Reverse Nodes In K Group | 🔴 Hard | 🚀 150 |
| 12 | Design Circular Queue | 🟡 Medium | 🦄 250 |
| 13 | Reverse Linked List II | 🟡 Medium | 🦄 250 |
| 14 | LFU Cache | 🔴 Hard | 🦄 250 |
| 15 | Delete N Nodes After M Nodes of a Linked List | 🟢 Easy | 🌎 All |
| 16 | Intersection of Two Linked Lists | 🟢 Easy | 🌎 All |
| 17 | Middle of the Linked List | 🟢 Easy | 🌎 All |
| 18 | Palindrome Linked List | 🟢 Easy | 🌎 All |
| 19 | Remove Duplicates From Sorted List | 🟢 Easy | 🌎 All |
| 20 | Remove Linked List Elements | 🟢 Easy | 🌎 All |
| 21 | Add Two Numbers II | 🟡 Medium | 🌎 All |
| 22 | Delete Nodes From Linked List Present in Array | 🟡 Medium | 🌎 All |
| 23 | Design Browser History | 🟡 Medium | 🌎 All |
| 24 | Design Linked List | 🟡 Medium | 🌎 All |
| 25 | Find the Minimum and Maximum Number of Nodes Between Critical Points | 🟡 Medium | 🌎 All |
| 26 | Insert into a Sorted Circular Linked List | 🟡 Medium | 🌎 All |
| 27 | Insertion Sort List | 🟡 Medium | 🌎 All |
| 28 | Maximum Twin Sum Of A Linked List | 🟡 Medium | 🌎 All |
| 29 | Merge Nodes in Between Zeros | 🟡 Medium | 🌎 All |
| 30 | Merge in Between Linked Lists | 🟡 Medium | 🌎 All |
| 31 | Partition List | 🟡 Medium | 🌎 All |
| 32 | Plus One Linked List | 🟡 Medium | 🌎 All |
| 33 | Print Immutable Linked List in Reverse | 🟡 Medium | 🌎 All |
| 34 | Remove Duplicates From an Unsorted Linked List | 🟡 Medium | 🌎 All |
| 35 | Remove Nodes From Linked List | 🟡 Medium | 🌎 All |
| 36 | Rotate List | 🟡 Medium | 🌎 All |
| 37 | Sort List | 🟡 Medium | 🌎 All |
| 38 | Split Linked List in Parts | 🟡 Medium | 🌎 All |
| 39 | Swap Nodes In Pairs | 🟡 Medium | 🌎 All |
| 40 | Swapping Nodes in a Linked List | 🟡 Medium | 🌎 All |

### Trees (93)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Invert Binary Tree | 🟢 Easy | 🧠 B75 |
| 2 | Maximum Depth of Binary Tree | 🟢 Easy | 🧠 B75 |
| 3 | Same Tree | 🟢 Easy | 🧠 B75 |
| 4 | Subtree of Another Tree | 🟢 Easy | 🧠 B75 |
| 5 | Binary Tree Level Order Traversal | 🟡 Medium | 🧠 B75 |
| 6 | Construct Binary Tree From Preorder And Inorder Traversal | 🟡 Medium | 🧠 B75 |
| 7 | Kth Smallest Element In a Bst | 🟡 Medium | 🧠 B75 |
| 8 | Lowest Common Ancestor of a Binary Search Tree | 🟡 Medium | 🧠 B75 |
| 9 | Validate Binary Search Tree | 🟡 Medium | 🧠 B75 |
| 10 | Binary Tree Maximum Path Sum | 🔴 Hard | 🧠 B75 |
| 11 | Serialize And Deserialize Binary Tree | 🔴 Hard | 🧠 B75 |
| 12 | Balanced Binary Tree | 🟢 Easy | 🚀 150 |
| 13 | Diameter of Binary Tree | 🟢 Easy | 🚀 150 |
| 14 | Binary Tree Right Side View | 🟡 Medium | 🚀 150 |
| 15 | Count Good Nodes In Binary Tree | 🟡 Medium | 🚀 150 |
| 16 | Binary Tree Inorder Traversal | 🟢 Easy | 🦄 250 |
| 17 | Binary Tree Postorder Traversal | 🟢 Easy | 🦄 250 |
| 18 | Binary Tree Preorder Traversal | 🟢 Easy | 🦄 250 |
| 19 | Construct Quad Tree | 🟡 Medium | 🦄 250 |
| 20 | Delete Leaves With a Given Value | 🟡 Medium | 🦄 250 |
| 21 | Delete Node in a BST | 🟡 Medium | 🦄 250 |
| 22 | House Robber III | 🟡 Medium | 🦄 250 |
| 23 | Insert into a Binary Search Tree | 🟡 Medium | 🦄 250 |
| 24 | Closest Binary Search Tree Value | 🟢 Easy | 🌎 All |
| 25 | Convert Sorted Array to Binary Search Tree | 🟢 Easy | 🌎 All |
| 26 | Evaluate Boolean Binary Tree | 🟢 Easy | 🌎 All |
| 27 | Leaf-Similar Trees | 🟢 Easy | 🌎 All |
| 28 | Merge Two Binary Trees | 🟢 Easy | 🌎 All |
| 29 | Minimum Distance between BST Nodes | 🟢 Easy | 🌎 All |
| 30 | N-ary Tree Postorder Traversal | 🟢 Easy | 🌎 All |
| 31 | Path Sum | 🟢 Easy | 🌎 All |
| 32 | Range Sum of BST | 🟢 Easy | 🌎 All |
| 33 | Symmetric Tree | 🟢 Easy | 🌎 All |
| 34 | All Possible Full Binary Trees | 🟡 Medium | 🌎 All |
| 35 | Binary Search Tree Iterator | 🟡 Medium | 🌎 All |
| 36 | Binary Tree Longest Consecutive Sequence | 🟡 Medium | 🌎 All |
| 37 | Binary Tree Longest Consecutive Sequence II | 🟡 Medium | 🌎 All |
| 38 | Binary Tree Upside Down | 🟡 Medium | 🌎 All |
| 39 | Binary Tree Vertical Order Traversal | 🟡 Medium | 🌎 All |
| 40 | Binary Tree Zigzag Level Order Traversal | 🟡 Medium | 🌎 All |
| 41 | Boundary of Binary Tree | 🟡 Medium | 🌎 All |
| 42 | Check Completeness of a Binary Tree | 🟡 Medium | 🌎 All |
| 43 | Clone N-ary Tree | 🟡 Medium | 🌎 All |
| 44 | Construct Binary Tree from Inorder and Postorder Traversal | 🟡 Medium | 🌎 All |
| 45 | Construct Binary Tree from Preorder and Postorder Traversal | 🟡 Medium | 🌎 All |
| 46 | Construct String From Binary Tree | 🟡 Medium | 🌎 All |
| 47 | Convert Binary Search Tree to Sorted Doubly Linked List | 🟡 Medium | 🌎 All |
| 48 | Convert Bst to Greater Tree | 🟡 Medium | 🌎 All |
| 49 | Count Univalue Subtrees | 🟡 Medium | 🌎 All |
| 50 | Cousins in Binary Tree II | 🟡 Medium | 🌎 All |
| 51 | Create Binary Tree From Descriptions | 🟡 Medium | 🌎 All |
| 52 | Delete Nodes And Return Forest | 🟡 Medium | 🌎 All |
| 53 | Diameter of N-Ary Tree | 🟡 Medium | 🌎 All |
| 54 | Distribute Coins in Binary Tree | 🟡 Medium | 🌎 All |
| 55 | Even Odd Tree | 🟡 Medium | 🌎 All |
| 56 | Find Bottom Left Tree Value | 🟡 Medium | 🌎 All |
| 57 | Find Duplicate Subtrees | 🟡 Medium | 🌎 All |
| 58 | Find Largest Value in Tree Row | 🟡 Medium | 🌎 All |
| 59 | Find Leaves of Binary Tree | 🟡 Medium | 🌎 All |
| 60 | Find Root of N-Ary Tree | 🟡 Medium | 🌎 All |
| 61 | Flip Equivalent Binary Trees | 🟡 Medium | 🌎 All |
| 62 | Inorder Successor in BST II | 🟡 Medium | 🌎 All |
| 63 | Kth Largest Sum in a Binary Tree | 🟡 Medium | 🌎 All |
| 64 | Largest BST Subtree | 🟡 Medium | 🌎 All |
| 65 | Linked List in Binary Tree | 🟡 Medium | 🌎 All |
| 66 | Lowest Common Ancestor of a Binary Tree | 🟡 Medium | 🌎 All |
| 67 | Lowest Common Ancestor of a Binary Tree III | 🟡 Medium | 🌎 All |
| 68 | Maximum Average Subtree | 🟡 Medium | 🌎 All |
| 69 | Maximum Width of Binary Tree | 🟡 Medium | 🌎 All |
| 70 | Minimum Number of Operations to Sort a Binary Tree by Level | 🟡 Medium | 🌎 All |
| 71 | Minimum Time to Collect All Apples in a Tree | 🟡 Medium | 🌎 All |
| 72 | Nested List Weight Sum II | 🟡 Medium | 🌎 All |
| 73 | Number of Good Leaf Nodes Pairs | 🟡 Medium | 🌎 All |
| 74 | Operations On Tree | 🟡 Medium | 🌎 All |
| 75 | Populating Next Right Pointers In Each Node | 🟡 Medium | 🌎 All |
| 76 | Pseudo-Palindromic Paths in a Binary Tree | 🟡 Medium | 🌎 All |
| 77 | Recover Binary Search Tree | 🟡 Medium | 🌎 All |
| 78 | Reverse Odd Levels of Binary Tree | 🟡 Medium | 🌎 All |
| 79 | Smallest String Starting From Leaf | 🟡 Medium | 🌎 All |
| 80 | Step-By-Step Directions From a Binary Tree Node to Another | 🟡 Medium | 🌎 All |
| 81 | Sum Root to Leaf Numbers | 🟡 Medium | 🌎 All |
| 82 | Time Needed to Inform All Employees | 🟡 Medium | 🌎 All |
| 83 | Tree Diameter | 🟡 Medium | 🌎 All |
| 84 | Trim a Binary Search Tree | 🟡 Medium | 🌎 All |
| 85 | Two Sum BSTs | 🟡 Medium | 🌎 All |
| 86 | Unique Binary Search Trees | 🟡 Medium | 🌎 All |
| 87 | Unique Binary Search Trees II | 🟡 Medium | 🌎 All |
| 88 | Validate Binary Tree Nodes | 🟡 Medium | 🌎 All |
| 89 | Verify Preorder Sequence in Binary Search Tree | 🟡 Medium | 🌎 All |
| 90 | Closest Binary Search Tree Value II | 🔴 Hard | 🌎 All |
| 91 | Encode N-ary Tree to Binary Tree | 🔴 Hard | 🌎 All |
| 92 | Recover a Tree From Preorder Traversal | 🔴 Hard | 🌎 All |
| 93 | Serialize and Deserialize N-ary Tree | 🔴 Hard | 🌎 All |

### Heap / Priority Queue (33)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Find Median From Data Stream | 🔴 Hard | 🧠 B75 |
| 2 | Kth Largest Element In a Stream | 🟢 Easy | 🚀 150 |
| 3 | Last Stone Weight | 🟢 Easy | 🚀 150 |
| 4 | Design Twitter | 🟡 Medium | 🚀 150 |
| 5 | K Closest Points to Origin | 🟡 Medium | 🚀 150 |
| 6 | Kth Largest Element In An Array | 🟡 Medium | 🚀 150 |
| 7 | Task Scheduler | 🟡 Medium | 🚀 150 |
| 8 | Car Pooling | 🟡 Medium | 🦄 250 |
| 9 | Longest Happy String | 🟡 Medium | 🦄 250 |
| 10 | Reorganize String | 🟡 Medium | 🦄 250 |
| 11 | Single Threaded CPU | 🟡 Medium | 🦄 250 |
| 12 | IPO | 🔴 Hard | 🦄 250 |
| 13 | Final Array State After K Multiplication Operations I | 🟢 Easy | 🌎 All |
| 14 | High Five | 🟢 Easy | 🌎 All |
| 15 | Take Gifts From the Richest Pile | 🟢 Easy | 🌎 All |
| 16 | Campus Bikes | 🟡 Medium | 🌎 All |
| 17 | Find The Kth Largest Integer In The Array | 🟡 Medium | 🌎 All |
| 18 | Furthest Building You Can Reach | 🟡 Medium | 🌎 All |
| 19 | Least Number of Unique Integers after K Removal | 🟡 Medium | 🌎 All |
| 20 | Maximum Subsequence Score | 🟡 Medium | 🌎 All |
| 21 | Maximum Transactions Without Negative Balance | 🟡 Medium | 🌎 All |
| 22 | Minimum Cost to Connect Sticks | 🟡 Medium | 🌎 All |
| 23 | Path With Maximum Minimum Value | 🟡 Medium | 🌎 All |
| 24 | Process Tasks Using Servers | 🟡 Medium | 🌎 All |
| 25 | Range Sum of Sorted Subarray Sums | 🟡 Medium | 🌎 All |
| 26 | Seat Reservation Manager | 🟡 Medium | 🌎 All |
| 27 | Constrained Subsequence Sum | 🔴 Hard | 🌎 All |
| 28 | Find Building Where Alice and Bob Can Meet | 🔴 Hard | 🌎 All |
| 29 | Maximum Performance of a Team | 🔴 Hard | 🌎 All |
| 30 | Minimize Deviation in Array | 🔴 Hard | 🌎 All |
| 31 | Minimum Cost to Hire K Workers | 🔴 Hard | 🌎 All |
| 32 | Number of Flowers in Full Bloom | 🔴 Hard | 🌎 All |
| 33 | Rearrange String k Distance Apart | 🔴 Hard | 🌎 All |

### Backtracking (36)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Combination Sum | 🟡 Medium | 🧠 B75 |
| 2 | Word Search | 🟡 Medium | 🧠 B75 |
| 3 | Combination Sum II | 🟡 Medium | 🚀 150 |
| 4 | Generate Parentheses | 🟡 Medium | 🚀 150 |
| 5 | Letter Combinations of a Phone Number | 🟡 Medium | 🚀 150 |
| 6 | Palindrome Partitioning | 🟡 Medium | 🚀 150 |
| 7 | Permutations | 🟡 Medium | 🚀 150 |
| 8 | Subsets | 🟡 Medium | 🚀 150 |
| 9 | Subsets II | 🟡 Medium | 🚀 150 |
| 10 | N Queens | 🔴 Hard | 🚀 150 |
| 11 | Sum of All Subsets XOR Total | 🟢 Easy | 🦄 250 |
| 12 | Combinations | 🟡 Medium | 🦄 250 |
| 13 | Matchsticks to Square | 🟡 Medium | 🦄 250 |
| 14 | Partition to K Equal Sum Subsets | 🟡 Medium | 🦄 250 |
| 15 | Permutations II | 🟡 Medium | 🦄 250 |
| 16 | N Queens II | 🔴 Hard | 🦄 250 |
| 17 | Word Break II | 🔴 Hard | 🦄 250 |
| 18 | Android Unlock Patterns | 🟡 Medium | 🌎 All |
| 19 | Brace Expansion | 🟡 Medium | 🌎 All |
| 20 | Construct Smallest Number From DI String | 🟡 Medium | 🌎 All |
| 21 | Construct the Lexicographically Largest Valid Sequence | 🟡 Medium | 🌎 All |
| 22 | Count Number of Maximum Bitwise-OR Subsets | 🟡 Medium | 🌎 All |
| 23 | Different Ways to Add Parentheses | 🟡 Medium | 🌎 All |
| 24 | Factor Combinations | 🟡 Medium | 🌎 All |
| 25 | Find Unique Binary String | 🟡 Medium | 🌎 All |
| 26 | Letter Tile Possibilities | 🟡 Medium | 🌎 All |
| 27 | Maximum Length of a Concatenated String With Unique Characters | 🟡 Medium | 🌎 All |
| 28 | Restore IP Addresses | 🟡 Medium | 🌎 All |
| 29 | Split a String Into the Max Number of Unique Substrings | 🟡 Medium | 🌎 All |
| 30 | Splitting a String Into Descending Consecutive Values | 🟡 Medium | 🌎 All |
| 31 | Strobogrammatic Number II | 🟡 Medium | 🌎 All |
| 32 | The Number of Beautiful Subsets | 🟡 Medium | 🌎 All |
| 33 | The k-th Lexicographical String of All Happy Strings of Length n | 🟡 Medium | 🌎 All |
| 34 | Word Pattern II | 🟡 Medium | 🌎 All |
| 35 | Maximum Score Words Formed By Letters | 🔴 Hard | 🌎 All |
| 36 | Robot Room Cleaner | 🔴 Hard | 🌎 All |

### Tries (12)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Design Add And Search Words Data Structure | 🟡 Medium | 🧠 B75 |
| 2 | Implement Trie Prefix Tree | 🟡 Medium | 🧠 B75 |
| 3 | Word Search II | 🔴 Hard | 🧠 B75 |
| 4 | Extra Characters in a String | 🟡 Medium | 🦄 250 |
| 5 | Count Prefix and Suffix Pairs I | 🟢 Easy | 🌎 All |
| 6 | Counting Words With a Given Prefix | 🟢 Easy | 🌎 All |
| 7 | Design File System | 🟡 Medium | 🌎 All |
| 8 | Remove Sub-Folders from the Filesystem | 🟡 Medium | 🌎 All |
| 9 | Count Prefix and Suffix Pairs II | 🔴 Hard | 🌎 All |
| 10 | Design In-Memory File System | 🔴 Hard | 🌎 All |
| 11 | Design Search Autocomplete System | 🔴 Hard | 🌎 All |
| 12 | Sum of Prefix Scores of Strings | 🔴 Hard | 🌎 All |

### Graphs (71)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Clone Graph | 🟡 Medium | 🧠 B75 |
| 2 | Course Schedule | 🟡 Medium | 🧠 B75 |
| 3 | Graph Valid Tree | 🟡 Medium | 🧠 B75 |
| 4 | Number of Connected Components In An Undirected Graph | 🟡 Medium | 🧠 B75 |
| 5 | Number of Islands | 🟡 Medium | 🧠 B75 |
| 6 | Pacific Atlantic Water Flow | 🟡 Medium | 🧠 B75 |
| 7 | Course Schedule II | 🟡 Medium | 🚀 150 |
| 8 | Max Area of Island | 🟡 Medium | 🚀 150 |
| 9 | Redundant Connection | 🟡 Medium | 🚀 150 |
| 10 | Rotting Oranges | 🟡 Medium | 🚀 150 |
| 11 | Surrounded Regions | 🟡 Medium | 🚀 150 |
| 12 | Walls And Gates | 🟡 Medium | 🚀 150 |
| 13 | Word Ladder | 🔴 Hard | 🚀 150 |
| 14 | Find the Town Judge | 🟢 Easy | 🦄 250 |
| 15 | Island Perimeter | 🟢 Easy | 🦄 250 |
| 16 | Verifying An Alien Dictionary | 🟢 Easy | 🦄 250 |
| 17 | Accounts Merge | 🟡 Medium | 🦄 250 |
| 18 | Course Schedule IV | 🟡 Medium | 🦄 250 |
| 19 | Evaluate Division | 🟡 Medium | 🦄 250 |
| 20 | Minimum Height Trees | 🟡 Medium | 🦄 250 |
| 21 | Open The Lock | 🟡 Medium | 🦄 250 |
| 22 | Flood Fill | 🟢 Easy | 🌎 All |
| 23 | All Paths from Source Lead to Destination | 🟡 Medium | 🌎 All |
| 24 | As Far from Land as Possible | 🟡 Medium | 🌎 All |
| 25 | Check if Move Is Legal | 🟡 Medium | 🌎 All |
| 26 | Count Servers that Communicate | 🟡 Medium | 🌎 All |
| 27 | Count Sub Islands | 🟡 Medium | 🌎 All |
| 28 | Count the Number of Complete Components | 🟡 Medium | 🌎 All |
| 29 | Detonate the Maximum Bombs | 🟡 Medium | 🌎 All |
| 30 | Find All Possible Recipes from Given Supplies | 🟡 Medium | 🌎 All |
| 31 | Find Champion II | 🟡 Medium | 🌎 All |
| 32 | Find Closest Node to Given Two Nodes | 🟡 Medium | 🌎 All |
| 33 | Find Eventual Safe States | 🟡 Medium | 🌎 All |
| 34 | Find the Celebrity | 🟡 Medium | 🌎 All |
| 35 | Is Graph Bipartite? | 🟡 Medium | 🌎 All |
| 36 | Kill Process | 🟡 Medium | 🌎 All |
| 37 | Maximum Number of Fish in a Grid | 🟡 Medium | 🌎 All |
| 38 | Minimum Fuel Cost to Report to the Capital | 🟡 Medium | 🌎 All |
| 39 | Minimum Knight Moves | 🟡 Medium | 🌎 All |
| 40 | Minimum Number of Vertices to Reach all Nodes | 🟡 Medium | 🌎 All |
| 41 | Minimum Score of a Path Between Two Cities | 🟡 Medium | 🌎 All |
| 42 | Most Profitable Path in a Tree | 🟡 Medium | 🌎 All |
| 43 | Nested List Weight Sum | 🟡 Medium | 🌎 All |
| 44 | Number of Closed Islands | 🟡 Medium | 🌎 All |
| 45 | Number of Distinct Islands | 🟡 Medium | 🌎 All |
| 46 | Number of Enclaves | 🟡 Medium | 🌎 All |
| 47 | Number of Provinces | 🟡 Medium | 🌎 All |
| 48 | Parallel Courses | 🟡 Medium | 🌎 All |
| 49 | Path with Maximum Gold | 🟡 Medium | 🌎 All |
| 50 | Regions Cut By Slashes | 🟡 Medium | 🌎 All |
| 51 | Reorder Routes to Make All Paths Lead to The City Zero | 🟡 Medium | 🌎 All |
| 52 | Sentence Similarity II | 🟡 Medium | 🌎 All |
| 53 | Shortest Bridge | 🟡 Medium | 🌎 All |
| 54 | Shortest Distance After Road Addition Queries I | 🟡 Medium | 🌎 All |
| 55 | Shortest Path in Binary Matrix | 🟡 Medium | 🌎 All |
| 56 | Shortest Path with Alternating Colors | 🟡 Medium | 🌎 All |
| 57 | Snakes And Ladders | 🟡 Medium | 🌎 All |
| 58 | The Maze | 🟡 Medium | 🌎 All |
| 59 | The Maze II | 🟡 Medium | 🌎 All |
| 60 | Web Crawler | 🟡 Medium | 🌎 All |
| 61 | Find All People With Secret | 🔴 Hard | 🌎 All |
| 62 | Largest Color Value in a Directed Graph | 🔴 Hard | 🌎 All |
| 63 | Maximum Number of K-Divisible Components | 🔴 Hard | 🌎 All |
| 64 | Maximum Number of Points From Grid Queries | 🔴 Hard | 🌎 All |
| 65 | Minimum Number of Days to Eat N Oranges | 🔴 Hard | 🌎 All |
| 66 | Number of Distinct Islands II | 🔴 Hard | 🌎 All |
| 67 | Number of Islands II | 🔴 Hard | 🌎 All |
| 68 | Parallel Courses III | 🔴 Hard | 🌎 All |
| 69 | Shortest Distance from All Buildings | 🔴 Hard | 🌎 All |
| 70 | Sliding Puzzle | 🔴 Hard | 🌎 All |
| 71 | The Maze III | 🔴 Hard | 🌎 All |

### Advanced Graphs (30)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Alien Dictionary | 🔴 Hard | 🧠 B75 |
| 2 | Cheapest Flights Within K Stops | 🟡 Medium | 🚀 150 |
| 3 | Min Cost to Connect All Points | 🟡 Medium | 🚀 150 |
| 4 | Network Delay Time | 🟡 Medium | 🚀 150 |
| 5 | Reconstruct Itinerary | 🔴 Hard | 🚀 150 |
| 6 | Swim In Rising Water | 🔴 Hard | 🚀 150 |
| 7 | Path with Minimum Effort | 🟡 Medium | 🦄 250 |
| 8 | Build a Matrix With Conditions | 🔴 Hard | 🦄 250 |
| 9 | Find Critical and Pseudo Critical Edges in Minimum Spanning Tree | 🔴 Hard | 🦄 250 |
| 10 | Greatest Common Divisor Traversal | 🔴 Hard | 🦄 250 |
| 11 | Find the City With the Smallest Number of Neighbors at a Threshold Distance | 🟡 Medium | 🌎 All |
| 12 | Find the Safest Path in a Grid | 🟡 Medium | 🌎 All |
| 13 | Minimum Cost to Convert String I | 🟡 Medium | 🌎 All |
| 14 | Number of Ways to Arrive at Destination | 🟡 Medium | 🌎 All |
| 15 | Path with Maximum Probability | 🟡 Medium | 🌎 All |
| 16 | Sequence Reconstruction | 🟡 Medium | 🌎 All |
| 17 | Bus Routes | 🔴 Hard | 🌎 All |
| 18 | Divide Nodes Into the Maximum Number of Groups | 🔴 Hard | 🌎 All |
| 19 | Find Minimum Diameter After Merging Two Trees | 🔴 Hard | 🌎 All |
| 20 | Making A Large Island | 🔴 Hard | 🌎 All |
| 21 | Maximum Employees to Be Invited to a Meeting | 🔴 Hard | 🌎 All |
| 22 | Minimum Cost Walk in Weighted Graph | 🔴 Hard | 🌎 All |
| 23 | Minimum Cost to Make at Least One Valid Path in a Grid | 🔴 Hard | 🌎 All |
| 24 | Minimum Number of Days to Disconnect Island | 🔴 Hard | 🌎 All |
| 25 | Minimum Obstacle Removal to Reach Corner | 🔴 Hard | 🌎 All |
| 26 | Minimum Time to Visit a Cell In a Grid | 🔴 Hard | 🌎 All |
| 27 | Number of Good Paths | 🔴 Hard | 🌎 All |
| 28 | Remove Max Number of Edges to Keep Graph Fully Traversable | 🔴 Hard | 🌎 All |
| 29 | Second Minimum Time to Reach Destination | 🔴 Hard | 🌎 All |
| 30 | Trapping Rain Water II | 🔴 Hard | 🌎 All |

### 1-D Dynamic Programming (55)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Climbing Stairs | 🟢 Easy | 🧠 B75 |
| 2 | Coin Change | 🟡 Medium | 🧠 B75 |
| 3 | Decode Ways | 🟡 Medium | 🧠 B75 |
| 4 | House Robber | 🟡 Medium | 🧠 B75 |
| 5 | House Robber II | 🟡 Medium | 🧠 B75 |
| 6 | Longest Increasing Subsequence | 🟡 Medium | 🧠 B75 |
| 7 | Longest Palindromic Substring | 🟡 Medium | 🧠 B75 |
| 8 | Maximum Product Subarray | 🟡 Medium | 🧠 B75 |
| 9 | Palindromic Substrings | 🟡 Medium | 🧠 B75 |
| 10 | Word Break | 🟡 Medium | 🧠 B75 |
| 11 | Min Cost Climbing Stairs | 🟢 Easy | 🚀 150 |
| 12 | Partition Equal Subset Sum | 🟡 Medium | 🚀 150 |
| 13 | N-th Tribonacci Number | 🟢 Easy | 🦄 250 |
| 14 | Combination Sum IV | 🟡 Medium | 🦄 250 |
| 15 | Integer Break | 🟡 Medium | 🦄 250 |
| 16 | Perfect Squares | 🟡 Medium | 🦄 250 |
| 17 | Stone Game III | 🔴 Hard | 🦄 250 |
| 18 | 4 Keys Keyboard | 🟡 Medium | 🌎 All |
| 19 | Best Team with no Conflicts | 🟡 Medium | 🌎 All |
| 20 | Check if There is a Valid Partition For The Array | 🟡 Medium | 🌎 All |
| 21 | Count Strictly Increasing Subarrays | 🟡 Medium | 🌎 All |
| 22 | Count Ways to Build Good Strings | 🟡 Medium | 🌎 All |
| 23 | Delete And Earn | 🟡 Medium | 🌎 All |
| 24 | Filling Bookcase Shelves | 🟡 Medium | 🌎 All |
| 25 | Knight Dialer | 🟡 Medium | 🌎 All |
| 26 | Largest Divisible Subset | 🟡 Medium | 🌎 All |
| 27 | Longest String Chain | 🟡 Medium | 🌎 All |
| 28 | Maximum Subarray Min Product | 🟡 Medium | 🌎 All |
| 29 | Minimum Cost For Tickets | 🟡 Medium | 🌎 All |
| 30 | New 21 Game | 🟡 Medium | 🌎 All |
| 31 | Number of Longest Increasing Subsequence | 🟡 Medium | 🌎 All |
| 32 | Paint Fence | 🟡 Medium | 🌎 All |
| 33 | Paint House | 🟡 Medium | 🌎 All |
| 34 | Partition Array for Maximum Sum | 🟡 Medium | 🌎 All |
| 35 | Sentence Screen Fitting | 🟡 Medium | 🌎 All |
| 36 | Solving Questions With Brainpower | 🟡 Medium | 🌎 All |
| 37 | Triangle | 🟡 Medium | 🌎 All |
| 38 | Ugly Number II | 🟡 Medium | 🌎 All |
| 39 | Uncrossed Lines | 🟡 Medium | 🌎 All |
| 40 | Coin Path | 🔴 Hard | 🌎 All |
| 41 | Concatenated Words | 🔴 Hard | 🌎 All |
| 42 | Count all Valid Pickup and Delivery Options | 🔴 Hard | 🌎 All |
| 43 | Encode String with Shortest Length | 🔴 Hard | 🌎 All |
| 44 | Find the Longest Valid Obstacle Course at Each Position | 🔴 Hard | 🌎 All |
| 45 | Handshakes That Don't Cross | 🔴 Hard | 🌎 All |
| 46 | Maximize Score after N Operations | 🔴 Hard | 🌎 All |
| 47 | Maximum Profit in Job Scheduling | 🔴 Hard | 🌎 All |
| 48 | Maximum Sum of 3 Non-Overlapping Subarrays | 🔴 Hard | 🌎 All |
| 49 | Minimum Number of Removals to Make Mountain Array | 🔴 Hard | 🌎 All |
| 50 | Number of Ways to Divide a Long Corridor | 🔴 Hard | 🌎 All |
| 51 | Optimal Account Balancing | 🔴 Hard | 🌎 All |
| 52 | Russian Doll Envelopes | 🔴 Hard | 🌎 All |
| 53 | Stickers to Spell Word | 🔴 Hard | 🌎 All |
| 54 | Student Attendance Record II | 🔴 Hard | 🌎 All |
| 55 | Valid Palindrome III | 🔴 Hard | 🌎 All |

### 2-D Dynamic Programming (50)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Longest Common Subsequence | 🟡 Medium | 🧠 B75 |
| 2 | Unique Paths | 🟡 Medium | 🧠 B75 |
| 3 | Best Time to Buy And Sell Stock With Cooldown | 🟡 Medium | 🚀 150 |
| 4 | Coin Change II | 🟡 Medium | 🚀 150 |
| 5 | Edit Distance | 🟡 Medium | 🚀 150 |
| 6 | Interleaving String | 🟡 Medium | 🚀 150 |
| 7 | Target Sum | 🟡 Medium | 🚀 150 |
| 8 | Burst Balloons | 🔴 Hard | 🚀 150 |
| 9 | Distinct Subsequences | 🔴 Hard | 🚀 150 |
| 10 | Longest Increasing Path In a Matrix | 🔴 Hard | 🚀 150 |
| 11 | Regular Expression Matching | 🔴 Hard | 🚀 150 |
| 12 | Last Stone Weight II | 🟡 Medium | 🦄 250 |
| 13 | Minimum Path Sum | 🟡 Medium | 🦄 250 |
| 14 | Stone Game | 🟡 Medium | 🦄 250 |
| 15 | Stone Game II | 🟡 Medium | 🦄 250 |
| 16 | Unique Paths II | 🟡 Medium | 🦄 250 |
| 17 | 2 Keys Keyboard | 🟡 Medium | 🌎 All |
| 18 | Count Number of Teams | 🟡 Medium | 🌎 All |
| 19 | Count Square Submatrices with All Ones | 🟡 Medium | 🌎 All |
| 20 | Flip String to Monotone Increasing | 🟡 Medium | 🌎 All |
| 21 | Length of Longest Fibonacci Subsequence | 🟡 Medium | 🌎 All |
| 22 | Longest Ideal Subsequence | 🟡 Medium | 🌎 All |
| 23 | Longest Palindromic Subsequence | 🟡 Medium | 🌎 All |
| 24 | Maximal Square | 🟡 Medium | 🌎 All |
| 25 | Maximum Alternating Subsequence Sum | 🟡 Medium | 🌎 All |
| 26 | Maximum Number of Points with Cost | 🟡 Medium | 🌎 All |
| 27 | Minimum Falling Path Sum | 🟡 Medium | 🌎 All |
| 28 | Number of Dice Rolls with Target Sum | 🟡 Medium | 🌎 All |
| 29 | Ones and Zeroes | 🟡 Medium | 🌎 All |
| 30 | Out of Boundary Paths | 🟡 Medium | 🌎 All |
| 31 | Arithmetic Slices II | 🔴 Hard | 🌎 All |
| 32 | Cherry Pickup | 🔴 Hard | 🌎 All |
| 33 | Cherry Pickup II | 🔴 Hard | 🌎 All |
| 34 | Count Vowels Permutation | 🔴 Hard | 🌎 All |
| 35 | Freedom Trail | 🔴 Hard | 🌎 All |
| 36 | K Inverse Pairs Array | 🔴 Hard | 🌎 All |
| 37 | Maximum Value of K Coins from Piles | 🔴 Hard | 🌎 All |
| 38 | Minimum Cost to Cut a Stick | 🔴 Hard | 🌎 All |
| 39 | Minimum Difficulty of a Job Schedule | 🔴 Hard | 🌎 All |
| 40 | Minimum Falling Path Sum II | 🔴 Hard | 🌎 All |
| 41 | Number of Music Playlists | 🔴 Hard | 🌎 All |
| 42 | Number of Ways to Form a Target String Given a Dictionary | 🔴 Hard | 🌎 All |
| 43 | Number of Ways to Rearrange Sticks With K Sticks Visible | 🔴 Hard | 🌎 All |
| 44 | Number of Ways to Stay in the Same Place After Some Steps | 🔴 Hard | 🌎 All |
| 45 | Paint House II | 🔴 Hard | 🌎 All |
| 46 | Painting the Walls | 🔴 Hard | 🌎 All |
| 47 | Profitable Schemes | 🔴 Hard | 🌎 All |
| 48 | Shortest Common Supersequence | 🔴 Hard | 🌎 All |
| 49 | Split Array With Same Average | 🔴 Hard | 🌎 All |
| 50 | String Compression II | 🔴 Hard | 🌎 All |

### Greedy (67)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Jump Game | 🟡 Medium | 🧠 B75 |
| 2 | Maximum Subarray | 🟡 Medium | 🧠 B75 |
| 3 | Gas Station | 🟡 Medium | 🚀 150 |
| 4 | Hand of Straights | 🟡 Medium | 🚀 150 |
| 5 | Jump Game II | 🟡 Medium | 🚀 150 |
| 6 | Merge Triplets to Form Target Triplet | 🟡 Medium | 🚀 150 |
| 7 | Partition Labels | 🟡 Medium | 🚀 150 |
| 8 | Valid Parenthesis String | 🟡 Medium | 🚀 150 |
| 9 | Lemonade Change | 🟢 Easy | 🦄 250 |
| 10 | Dota2 Senate | 🟡 Medium | 🦄 250 |
| 11 | Jump Game VII | 🟡 Medium | 🦄 250 |
| 12 | Longest Turbulent Subarray | 🟡 Medium | 🦄 250 |
| 13 | Maximum Sum Circular Subarray | 🟡 Medium | 🦄 250 |
| 14 | Candy | 🔴 Hard | 🦄 250 |
| 15 | Buy Two Chocolates | 🟢 Easy | 🌎 All |
| 16 | Check if One String Swap Can Make Strings Equal | 🟢 Easy | 🌎 All |
| 17 | How Many Apples Can You Put into the Basket | 🟢 Easy | 🌎 All |
| 18 | Make Two Arrays Equal by Reversing Subarrays | 🟢 Easy | 🌎 All |
| 19 | Maximum Nesting Depth of the Parentheses | 🟢 Easy | 🌎 All |
| 20 | Maximum Odd Binary Number | 🟢 Easy | 🌎 All |
| 21 | Minimum Number of Moves to Seat Everyone | 🟢 Easy | 🌎 All |
| 22 | Best Sightseeing Pair | 🟡 Medium | 🌎 All |
| 23 | Buildings With an Ocean View | 🟡 Medium | 🌎 All |
| 24 | Check if a Parentheses String Can Be Valid | 🟡 Medium | 🌎 All |
| 25 | Construct K Palindrome Strings | 🟡 Medium | 🌎 All |
| 26 | Construct String With Repeat Limit | 🟡 Medium | 🌎 All |
| 27 | Eliminate Maximum Number of Monsters | 🟡 Medium | 🌎 All |
| 28 | Find Valid Matrix Given Row and Column Sums | 🟡 Medium | 🌎 All |
| 29 | Flip Columns For Maximum Number of Equal Rows | 🟡 Medium | 🌎 All |
| 30 | Make Lexicographically Smallest Array by Swapping Elements | 🟡 Medium | 🌎 All |
| 31 | Max Chunks To Make Sorted | 🟡 Medium | 🌎 All |
| 32 | Maximal Score After Applying K Operations | 🟡 Medium | 🌎 All |
| 33 | Maximize Y-Sum by Picking a Triplet of Distinct X-Values | 🟡 Medium | 🌎 All |
| 34 | Maximum Absolute Sum of Any Subarray | 🟡 Medium | 🌎 All |
| 35 | Maximum Element After Decreasing and Rearranging | 🟡 Medium | 🌎 All |
| 36 | Maximum Frequency After Subarray Operation | 🟡 Medium | 🌎 All |
| 37 | Maximum Length of Pair Chain | 🟡 Medium | 🌎 All |
| 38 | Maximum Matrix Sum | 🟡 Medium | 🌎 All |
| 39 | Maximum Points You Can Obtain From Cards | 🟡 Medium | 🌎 All |
| 40 | Maximum Score From Removing Substrings | 🟡 Medium | 🌎 All |
| 41 | Maximum Swap | 🟡 Medium | 🌎 All |
| 42 | Maximum Total Importance of Roads | 🟡 Medium | 🌎 All |
| 43 | Minimize Maximum of Array | 🟡 Medium | 🌎 All |
| 44 | Minimum Deletions to Make Character Frequencies Unique | 🟡 Medium | 🌎 All |
| 45 | Minimum Deletions to Make String Balanced | 🟡 Medium | 🌎 All |
| 46 | Minimum Difference Between Largest and Smallest Value in Three Moves | 🟡 Medium | 🌎 All |
| 47 | Minimum Increment to Make Array Unique | 🟡 Medium | 🌎 All |
| 48 | Minimum Length of String After Operations | 🟡 Medium | 🌎 All |
| 49 | Minimum Number of Changes to Make Binary String Beautiful | 🟡 Medium | 🌎 All |
| 50 | Minimum Number of Pushes to Type Word II | 🟡 Medium | 🌎 All |
| 51 | Minimum Operations to Make Binary Array Elements Equal to One I | 🟡 Medium | 🌎 All |
| 52 | Minimum Swaps to Group All 1's Together II | 🟡 Medium | 🌎 All |
| 53 | Next Permutation | 🟡 Medium | 🌎 All |
| 54 | Number of Laser Beams in a Bank | 🟡 Medium | 🌎 All |
| 55 | Put Boxes Into the Warehouse I | 🟡 Medium | 🌎 All |
| 56 | Remove Colored Pieces if Both Neighbors are the Same Color | 🟡 Medium | 🌎 All |
| 57 | Reveal Cards In Increasing Order | 🟡 Medium | 🌎 All |
| 58 | Score After Flipping Matrix | 🟡 Medium | 🌎 All |
| 59 | Separate Black and White Balls | 🟡 Medium | 🌎 All |
| 60 | Shortest Subarray to be Removed to Make Array Sorted | 🟡 Medium | 🌎 All |
| 61 | Two City Scheduling | 🟡 Medium | 🌎 All |
| 62 | Apply Operations to Maximize Score | 🔴 Hard | 🌎 All |
| 63 | Find the Maximum Sum of Node Values | 🔴 Hard | 🌎 All |
| 64 | Maximum Score of a Good Subarray | 🔴 Hard | 🌎 All |
| 65 | Minimum Number of Increments on Subarrays to Form a Target Array | 🔴 Hard | 🌎 All |
| 66 | Minimum Number of K Consecutive Bit Flips | 🔴 Hard | 🌎 All |
| 67 | Put Marbles in Bags | 🔴 Hard | 🌎 All |

### Intervals (21)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Meeting Rooms | 🟢 Easy | 🧠 B75 |
| 2 | Insert Interval | 🟡 Medium | 🧠 B75 |
| 3 | Meeting Rooms II | 🟡 Medium | 🧠 B75 |
| 4 | Merge Intervals | 🟡 Medium | 🧠 B75 |
| 5 | Non Overlapping Intervals | 🟡 Medium | 🧠 B75 |
| 6 | Minimum Interval to Include Each Query | 🔴 Hard | 🚀 150 |
| 7 | Meeting Rooms III | 🔴 Hard | 🦄 250 |
| 8 | Missing Ranges | 🟢 Easy | 🌎 All |
| 9 | Add Bold Tag in String | 🟡 Medium | 🌎 All |
| 10 | Check if Grid can be Cut into Sections | 🟡 Medium | 🌎 All |
| 11 | Count Days Without Meetings | 🟡 Medium | 🌎 All |
| 12 | Divide Intervals Into Minimum Number of Groups | 🟡 Medium | 🌎 All |
| 13 | Interval List Intersections | 🟡 Medium | 🌎 All |
| 14 | Minimum Number of Arrows to Burst Balloons | 🟡 Medium | 🌎 All |
| 15 | My Calendar I | 🟡 Medium | 🌎 All |
| 16 | My Calendar II | 🟡 Medium | 🌎 All |
| 17 | Remove Covered Intervals | 🟡 Medium | 🌎 All |
| 18 | Remove Interval | 🟡 Medium | 🌎 All |
| 19 | The Number of the Smallest Unoccupied Chair | 🟡 Medium | 🌎 All |
| 20 | Data Stream as Disjoint Intervals | 🔴 Hard | 🌎 All |
| 21 | Employee Free Time | 🔴 Hard | 🌎 All |

### Math & Geometry (63)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Rotate Image | 🟡 Medium | 🧠 B75 |
| 2 | Set Matrix Zeroes | 🟡 Medium | 🧠 B75 |
| 3 | Spiral Matrix | 🟡 Medium | 🧠 B75 |
| 4 | Happy Number | 🟢 Easy | 🚀 150 |
| 5 | Plus One | 🟢 Easy | 🚀 150 |
| 6 | Detect Squares | 🟡 Medium | 🚀 150 |
| 7 | Multiply Strings | 🟡 Medium | 🚀 150 |
| 8 | Pow(x, n) | 🟡 Medium | 🚀 150 |
| 9 | Excel Sheet Column Title | 🟢 Easy | 🦄 250 |
| 10 | Greatest Common Divisor of Strings | 🟢 Easy | 🦄 250 |
| 11 | Roman to Integer | 🟢 Easy | 🦄 250 |
| 12 | Transpose Matrix | 🟢 Easy | 🦄 250 |
| 13 | Insert Greatest Common Divisors in Linked List | 🟡 Medium | 🦄 250 |
| 14 | Armstrong Number | 🟢 Easy | 🌎 All |
| 15 | Calculate Money in Leetcode Bank | 🟢 Easy | 🌎 All |
| 16 | Convert 1D Array Into 2D Array | 🟢 Easy | 🌎 All |
| 17 | Count Odd Numbers in an Interval Range | 🟢 Easy | 🌎 All |
| 18 | Count Substrings with Only One Distinct Letter | 🟢 Easy | 🌎 All |
| 19 | Count of Matches in Tournament | 🟢 Easy | 🌎 All |
| 20 | Image Smoother | 🟢 Easy | 🌎 All |
| 21 | Largest Local Values in a Matrix | 🟢 Easy | 🌎 All |
| 22 | Largest Odd Number in String | 🟢 Easy | 🌎 All |
| 23 | Lucky Numbers in a Matrix | 🟢 Easy | 🌎 All |
| 24 | Matrix Diagonal Sum | 🟢 Easy | 🌎 All |
| 25 | Palindrome Number | 🟢 Easy | 🌎 All |
| 26 | Power of Four | 🟢 Easy | 🌎 All |
| 27 | Shift 2D Grid | 🟢 Easy | 🌎 All |
| 28 | Ugly Number | 🟢 Easy | 🌎 All |
| 29 | Water Bottles | 🟢 Easy | 🌎 All |
| 30 | Wildest Vertical Area Between Two Points Containing No Points | 🟢 Easy | 🌎 All |
| 31 | Check if Number is a Sum of Powers of Three | 🟡 Medium | 🌎 All |
| 32 | Closest Prime Numbers in Range | 🟡 Medium | 🌎 All |
| 33 | Count Primes | 🟡 Medium | 🌎 All |
| 34 | Count Total Number of Colored Cells | 🟡 Medium | 🌎 All |
| 35 | Distribute Candies Among Children II | 🟡 Medium | 🌎 All |
| 36 | Find Missing Observations | 🟡 Medium | 🌎 All |
| 37 | Find the Punishment Number of an Integer | 🟡 Medium | 🌎 All |
| 38 | Find the Winner of the Circular Game | 🟡 Medium | 🌎 All |
| 39 | Guess the Majority in a Hidden Array | 🟡 Medium | 🌎 All |
| 40 | Integer to Roman | 🟡 Medium | 🌎 All |
| 41 | Largest Submatrix With Rearrangements | 🟡 Medium | 🌎 All |
| 42 | Lexicographical Numbers | 🟡 Medium | 🌎 All |
| 43 | Line Reflection | 🟡 Medium | 🌎 All |
| 44 | Magic Squares In Grid | 🟡 Medium | 🌎 All |
| 45 | Minimum Factorization | 🟡 Medium | 🌎 All |
| 46 | Minimum Operations to Make a Uni-Value Grid | 🟡 Medium | 🌎 All |
| 47 | Minimum Time Difference | 🟡 Medium | 🌎 All |
| 48 | Prime Subtraction Operation | 🟡 Medium | 🌎 All |
| 49 | Robot Bounded In Circle | 🟡 Medium | 🌎 All |
| 50 | Rotating the Box | 🟡 Medium | 🌎 All |
| 51 | Spiral Matrix II | 🟡 Medium | 🌎 All |
| 52 | Spiral Matrix III | 🟡 Medium | 🌎 All |
| 53 | Spiral Matrix IV | 🟡 Medium | 🌎 All |
| 54 | Sum of Square Numbers | 🟡 Medium | 🌎 All |
| 55 | Tuple with Same Product | 🟡 Medium | 🌎 All |
| 56 | Walking Robot Simulation | 🟡 Medium | 🌎 All |
| 57 | Zigzag Conversion | 🟡 Medium | 🌎 All |
| 58 | Best Meeting Point | 🔴 Hard | 🌎 All |
| 59 | Integer to English Words | 🔴 Hard | 🌎 All |
| 60 | K-th Smallest in Lexicographical Order | 🔴 Hard | 🌎 All |
| 61 | Maximum Number of Ones | 🔴 Hard | 🌎 All |
| 62 | Maximum Points on a Line | 🔴 Hard | 🌎 All |
| 63 | Minimum Number of One Bit Operations to Make Integers Zero | 🔴 Hard | 🌎 All |

### Bit Manipulation (31)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Counting Bits | 🟢 Easy | 🧠 B75 |
| 2 | Missing Number | 🟢 Easy | 🧠 B75 |
| 3 | Number of 1 Bits | 🟢 Easy | 🧠 B75 |
| 4 | Reverse Bits | 🟢 Easy | 🧠 B75 |
| 5 | Sum of Two Integers | 🟡 Medium | 🧠 B75 |
| 6 | Single Number | 🟢 Easy | 🚀 150 |
| 7 | Reverse Integer | 🟡 Medium | 🚀 150 |
| 8 | Add Binary | 🟢 Easy | 🦄 250 |
| 9 | Bitwise AND of Numbers Range | 🟡 Medium | 🦄 250 |
| 10 | Minimum Array End | 🟡 Medium | 🦄 250 |
| 11 | Add to Array-Form of Integer | 🟢 Easy | 🌎 All |
| 12 | Count Triplets with Even XOR Set Bits I | 🟢 Easy | 🌎 All |
| 13 | Find the Difference | 🟢 Easy | 🌎 All |
| 14 | Minimum Bit Flips to Convert Number | 🟢 Easy | 🌎 All |
| 15 | Power of Two | 🟢 Easy | 🌎 All |
| 16 | Shuffle the Array | 🟢 Easy | 🌎 All |
| 17 | Bitwise XOR of All Pairings | 🟡 Medium | 🌎 All |
| 18 | Count Triplets That Can Form Two Arrays of Equal XOR | 🟡 Medium | 🌎 All |
| 19 | Find Kth Bit in Nth Binary String | 🟡 Medium | 🌎 All |
| 20 | Find if Array Can Be Sorted | 🟡 Medium | 🌎 All |
| 21 | Find the Longest Substring Containing Vowels in Even Counts | 🟡 Medium | 🌎 All |
| 22 | IP to CIDR | 🟡 Medium | 🌎 All |
| 23 | Largest Combination With Bitwise AND Greater Than Zero | 🟡 Medium | 🌎 All |
| 24 | Longest Nice Subarray | 🟡 Medium | 🌎 All |
| 25 | Longest Subarray With Maximum Bitwise AND | 🟡 Medium | 🌎 All |
| 26 | Maximum XOR for Each Query | 🟡 Medium | 🌎 All |
| 27 | Minimize XOR | 🟡 Medium | 🌎 All |
| 28 | Neighboring Bitwise XOR | 🟡 Medium | 🌎 All |
| 29 | Shortest Subarray With OR at Least K II | 🟡 Medium | 🌎 All |
| 30 | Single Number III | 🟡 Medium | 🌎 All |
| 31 | XOR Queries of a Subarray | 🟡 Medium | 🌎 All |

### JavaScript (30)

| # | Problem | Difficulty | First Tier |
|---|---|---|---|
| 1 | Allow One Function Call | 🟢 Easy | 🌎 All |
| 2 | Apply Transform over each Element in Array | 🟢 Easy | 🌎 All |
| 3 | Array Prototype Last | 🟢 Easy | 🌎 All |
| 4 | Array Reduce Transformation | 🟢 Easy | 🌎 All |
| 5 | Array Wrapper | 🟢 Easy | 🌎 All |
| 6 | Chunk Array | 🟢 Easy | 🌎 All |
| 7 | Counter | 🟢 Easy | 🌎 All |
| 8 | Counter II | 🟢 Easy | 🌎 All |
| 9 | Create Hello World Function | 🟢 Easy | 🌎 All |
| 10 | Filter Elements from Array | 🟢 Easy | 🌎 All |
| 11 | Function Composition | 🟢 Easy | 🌎 All |
| 12 | Generate Fibonacci Sequence | 🟢 Easy | 🌎 All |
| 13 | Promise Time Limit | 🟢 Easy | 🌎 All |
| 14 | Sleep | 🟢 Easy | 🌎 All |
| 15 | Array of Objects to Matrix | 🟡 Medium | 🌎 All |
| 16 | Cache With Time Limit | 🟡 Medium | 🌎 All |
| 17 | Call Function with Custom Context | 🟡 Medium | 🌎 All |
| 18 | Check if Object Instance of Class | 🟡 Medium | 🌎 All |
| 19 | Convert Object to JSON String | 🟡 Medium | 🌎 All |
| 20 | Curry | 🟡 Medium | 🌎 All |
| 21 | Debounce | 🟡 Medium | 🌎 All |
| 22 | Difference Between Two Objects | 🟡 Medium | 🌎 All |
| 23 | Event Emitter | 🟡 Medium | 🌎 All |
| 24 | Flatten Deeply Nested Array | 🟡 Medium | 🌎 All |
| 25 | Group By | 🟡 Medium | 🌎 All |
| 26 | JSON Deep Equal | 🟡 Medium | 🌎 All |
| 27 | Memoize | 🟡 Medium | 🌎 All |
| 28 | Nested Array Generator | 🟡 Medium | 🌎 All |
| 29 | Promise Pool | 🟡 Medium | 🌎 All |
| 30 | Throttle | 🟡 Medium | 🌎 All |

---

## 🔗 Related Notes
- [[Project ideas/DailyDSA/DailyDSA|DailyDSA — main project note]]
- [[Project ideas/DailyDSA/NeetCode Roadmap Data|NeetCode Roadmap Data]] — Skill Map seed this guide's tiers were built from
- [[Project ideas/DailyDSA/Problem Statements Seed|Problem Statements Seed]] — this guide's problems with real fetched LeetCode statements attached
- [[Project ideas/Index|⬅️ Back to Project Index]]
