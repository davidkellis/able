package clr

import (
	"slices"
	"sort"
)

// Several loops after each other may use the same array. When nothing between
// them can change it either, they share one view: the rule of views.go for the
// part of the method from the first loop to the last.

// share joins the views of a method where that is so.
func (pl *plan) share(p *Program, b *Body) {
	groups := map[*Value][]*view{}
	for _, w := range pl.views {
		groups[w.array] = append(groups[w.array], w)
	}
	var views []*view
	for _, w := range pl.views {
		group := groups[w.array]
		if group == nil {
			continue // joined
		}
		groups[w.array] = nil
		sort.Slice(group, func(i, j int) bool {
			return b.Flow.Blocks[group[i].loop.Header].order < b.Flow.Blocks[group[j].loop.Header].order
		})
		if first := group[0]; len(group) > 1 && pl.joins(p, b, group) {
			for k, x := range pl.at {
				if x.array == first.array {
					pl.at[k] = first
				}
			}
			group = group[:1]
		}
		views = append(views, group...)
	}
	pl.views, pl.entry = views, map[int][]*view{}
	for i, w := range views {
		w.id = i
		pl.entry[w.loop.Header] = append(pl.entry[w.loop.Header], w)
	}
}

// joins makes the first view of a group hold for the whole group if it may.
func (pl *plan) joins(p *Program, b *Body, group []*view) bool {
	f := b.Flow
	first := group[0].loop.Header
	from, taken := []int{first}, first
	if at, second := b.twice(group[0].loop); at >= 0 && !second {
		// The view is taken before the branch to the two copies, for both (ask).
		taken = f.Of[at]
		from = f.Blocks[taken].Succs
	}
	for _, w := range group[1:] {
		if !f.Dominates(taken, w.loop.Header) {
			return false
		}
	}
	c := p.check(b, f.between(first, from, group))
	if !b.Values.outsideOf(c.l, group[0].array) || c.why(group[0].array) != "" {
		return false
	}
	for _, p := range f.Blocks[first].Preds {
		if c.l.Blocks[p] && !group[0].loop.Blocks[p] {
			return false // a loop around them: the view would not be taken again
		}
	}
	group[0].loop = c.l
	return true
}

// between are the blocks on the ways from some to the loops of views, these
// loops included, as a loop that begins with the first. Nothing but those is
// entered from elsewhere, as they or the branch to them dominate the loops.
func (f *Flow) between(first int, from []int, group []*view) *Loop {
	walk := func(from []int, next func(*Block) []int) map[int]bool {
		from = slices.Clone(from)
		seen := map[int]bool{}
		for len(from) > 0 {
			i := from[len(from)-1]
			from = from[:len(from)-1]
			if !seen[i] && f.Blocks[i].order >= 0 {
				seen[i] = true
				from = append(from, next(f.Blocks[i])...)
			}
		}
		return seen
	}
	var ends []int
	for _, w := range group {
		for i := range w.loop.Blocks {
			ends = append(ends, i)
		}
	}
	after := walk(from, func(b *Block) []int { return b.Succs })
	before := walk(ends, func(b *Block) []int { return b.Preds })
	l := &Loop{Header: first, Blocks: map[int]bool{}}
	for i := range after {
		if before[i] {
			l.Blocks[i] = true
		}
	}
	return l
}
