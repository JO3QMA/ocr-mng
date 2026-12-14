package web

import (
	"sort"
	"strconv"
)

const paginationSibling = 1

type paginationItem struct {
	Page     int
	URL      string
	Current  bool
	Ellipsis bool
	Label    string
}

func buildPaginationItems(q runsListQuery, current, totalPages int) []paginationItem {
	pages := paginationPageNumbers(current, totalPages, paginationSibling)
	var out []paginationItem
	for _, p := range pages {
		if p == 0 {
			out = append(out, paginationItem{Ellipsis: true, Label: "…"})
			continue
		}
		out = append(out, paginationItem{
			Page:    p,
			URL:     runsListURL(runsListQueryWithPage(q, p)),
			Current: p == current,
			Label:   strconv.Itoa(p),
		})
	}
	return out
}

func paginationPageNumbers(current, total, sibling int) []int {
	if total <= 0 {
		return nil
	}
	if total == 1 {
		return []int{1}
	}
	set := map[int]struct{}{1: {}, total: {}}
	for i := current - sibling; i <= current+sibling; i++ {
		if i >= 1 && i <= total {
			set[i] = struct{}{}
		}
	}
	ordered := make([]int, 0, len(set))
	for p := range set {
		ordered = append(ordered, p)
	}
	sort.Ints(ordered)

	var out []int
	for i, p := range ordered {
		out = append(out, p)
		if i+1 < len(ordered) && ordered[i+1]-p > 1 {
			out = append(out, 0)
		}
	}
	return out
}