package repository

import "sort"

// RoadmapOrder is the canonical Skill Map node order, matching NeetCode's
// pattern roadmap (see notes/DailyDSA/NeetCode Roadmap Data.md). Any topic
// found in the problem pool that isn't in this list is appended
// alphabetically after it, so seeding never silently drops a topic.
var RoadmapOrder = []string{
	"Arrays & Hashing",
	"Two Pointers",
	"Sliding Window",
	"Stack",
	"Binary Search",
	"Linked List",
	"Trees",
	"Tries",
	"Heap / Priority Queue",
	"Backtracking",
	"Graphs",
	"Advanced Graphs",
	"1-D Dynamic Programming",
	"2-D Dynamic Programming",
	"Greedy",
	"Intervals",
	"Math & Geometry",
	"Bit Manipulation",
}

// OrderTopics returns topics in RoadmapOrder, followed by any unrecognized
// topic (alphabetically), each paired with its 1-based Skill Map position.
func OrderTopics(topics []string) []string {
	seen := make(map[string]bool, len(topics))
	for _, t := range topics {
		seen[t] = true
	}

	ordered := make([]string, 0, len(topics))
	for _, t := range RoadmapOrder {
		if seen[t] {
			ordered = append(ordered, t)
			delete(seen, t)
		}
	}

	rest := make([]string, 0, len(seen))
	for t := range seen {
		rest = append(rest, t)
	}
	sort.Strings(rest)

	return append(ordered, rest...)
}
