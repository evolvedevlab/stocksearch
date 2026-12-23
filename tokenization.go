package main

import (
	"strings"
	"unicode"
)

func tokenize(s string) []string {
	lower := strings.ToLower(s)
	tokens := strings.FieldsFunc(lower, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	var word strings.Builder
	for _, r := range lower {
		if unicode.IsLetter(r) {
			word.WriteRune(r)
			tokens = append(tokens, word.String())
		} else {
			word.Reset()
		}
	}
	seen := make(map[string]struct{}, len(tokens))
	for _, t := range tokens {
		seen[t] = struct{}{}
	}
	final := make([]string, 0)
	for k := range seen {
		final = append(final, k)
	}
	return final
}

func intersectLimit(a, b []uint32, limit int) []uint32 {
	if limit <= 0 {
		return nil
	}
	res := make([]uint32, 0, limit)
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			res = append(res, a[i])
			if len(res) == limit {
				return res
			}
			i++
			j++
		} else if a[i] < b[j] {
			i++
		} else {
			j++
		}
	}
	return res
}

func intersect(a, b []uint32) []uint32 {
	res := make([]uint32, 0)
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] == b[j] {
			res = append(res, a[i])
			i++
			j++
		} else if a[i] < b[j] {
			i++
		} else {
			j++
		}
	}
	return res
}
