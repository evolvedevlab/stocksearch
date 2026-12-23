package main

import (
	"fmt"
	"sort"
	"strings"
)

func NewSearchQuery(text string, limit int, fmap ...map[string]string) ([]uint32, error) {
	parts := strings.Split(text, sep)
	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid query syntax")
	}
	if limit <= 0 {
		limit = 5000
	}

	prefix := parts[0]
	v := parts[1]

	tokens := tokenize(v)
	if len(tokens) == 0 {
		return nil, nil
	}

	var lists [][]uint32
	for _, tk := range tokens {
		ids, ok := inverted[getValue(prefix, tk)]
		if !ok {
			return nil, nil
		}
		lists = append(lists, ids)
	}
	if len(fmap) > 0 {
		for k, v := range fmap[0] {
			ids, ok := filters[getValue(k, v)]
			if !ok {
				return nil, nil
			}
			lists = append(lists, ids)
		}
	}

	sort.Slice(lists, func(i, j int) bool {
		return len(lists[i]) < len(lists[j])
	})
	if len(lists) == 0 {
		return nil, nil
	}

	results := lists[0]
	for i := 1; i < len(lists); i++ {
		if i == len(lists)-1 {
			results = intersectLimit(results, lists[i], limit)
		} else {
			results = intersect(results, lists[i])
		}
	}
	if len(results) > limit {
		results = results[:limit]
	}
	return results, nil
}
