package main

import (
	"path/filepath"
	"strings"
)

// searchHistoryLimit is how many of the latest searches the search page
// keeps. Short dramas are searched by the same names often; a short list
// stays useful where a long one becomes noise.
const searchHistoryLimit = 10

// searchHistory keeps the queries typed on the search page, the latest
// first, in search-history.json. It belongs to the main thread.
type searchHistory struct {
	store *store[string]
	list  []string
}

func loadSearchHistory(dir string) *searchHistory {
	h := &searchHistory{}
	h.store, h.list = openStore[string](filepath.Join(dir, "search-history.json"))
	return h
}

// add puts q at the front, dropping an earlier copy and keeping the latest
// few. Case and runs of spaces do not make a second entry.
func (h *searchHistory) add(q string) {
	q = strings.Join(strings.Fields(q), " ")
	if q == "" {
		return
	}
	list := []string{q}
	for _, old := range h.list {
		old = strings.TrimSpace(old)
		if old != "" && !strings.EqualFold(old, q) {
			list = append(list, old)
		}
	}
	if len(list) > searchHistoryLimit {
		list = list[:searchHistoryLimit]
	}
	h.list = list
	h.store.put(list)
}

func (h *searchHistory) clear() {
	if len(h.list) == 0 {
		return
	}
	h.list = nil
	h.store.put([]string{})
}
