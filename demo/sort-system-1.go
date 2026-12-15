package demo

import (
	"slices"
	"sort"
)

type sortSystem1 struct {
	items         []string
	sortDirection string
}

func (s *sortSystem1) getItems() []string {
	return []string{
		"Monkey D Luffy",
		"Roronoa Zoro",
		"Nami",
		"Usopp",
		"Sanji",
		"Chopper",
		"Robin",
		"Franky",
		"Brook",
		"Jimbei",
	}
}

func (s *sortSystem1) sortItems() {
	switch s.sortDirection {
	case "ascending":
		sort.Strings(s.items)
	case "descending":
		sort.Strings(s.items)
		slices.Reverse(s.items)
	}
}

func (s *sortSystem1) stats() map[string]any {
	return map[string]any{
		"items":         len(s.items),
		"sortDirection": s.sortDirection,
	}
}
