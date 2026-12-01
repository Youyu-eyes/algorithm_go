package dataStructure

type tree struct {}

func (*tree) heavyLightDecomposition(root int, g [][]int, vals []int) {
	n := len(g)
	type node struct { depth, size, hson, fa, top, dfn int }
	nodes := make([]node, n)

	var build func(int, int, int) int
	build = func(u, fa, dep int) int {
		size, hsz, hson := 1, 0, -1
		for _, v := range g[u] {
			if v != fa {
				sz := build(v, u, dep+1)
				size += sz
				if sz > hsz {
					hsz = sz
					hson = v
				}
			}
		}
		nodes[u] = node{depth: dep, size: size, hson: hson, fa: fa}
		return size
	}
	build(root, -1, 0)

	dfn := 0
	var markTop func(int, int)
	markTop = func(u, top int) {
		o := &nodes[u]
		o.top = top
		o.dfn = dfn
		dfn++
		if o.hson != -1 {
			markTop(o.hson, top)
			for _, v := range g[u] {
				if v != o.fa && v != o.hson {
					markTop(v, v)
				}
			}
		}
	}
	markTop(root, root)

	dfnVals := make([]int, n)
	for i, x := range vals {
		dfnVals[nodes[i].dfn] = x
	}
	lzSgt := newLazySegmentTree(dfnVals)

	doPath := func(u, v int, do func(l, r int)) {
		ou, ov := nodes[u], nodes[v]
		for ; ou.top != ov.top; ou, ov = nodes[u], nodes[v] {
			topu, topv := nodes[ou.top], nodes[ov.top]
			if topu.depth < topv.depth {
				ou, ov = ov, ou
				u, v = v, u
				topu, topv = topv, topu
			}
			do(topu.dfn, ou.dfn)
			u = topu.fa
		}
		if ou.depth > ov.depth {
			ou, ov = ov, ou
		}
		do(ou.dfn, ov.dfn)
	}
	
	updatePath := func(u, v, f int) { doPath(u, v, func(l, r int) { lzSgt.update(1, l, r, f) }) }
	queryPath := func(u, v int) (sum int) { doPath(u, v, func(l, r int) { sum += lzSgt.query(1, l, r) }); return }
	updateSubtree := func(u, f int) { o := nodes[u]; lzSgt.update(1, o.dfn, o.dfn + o.size - 1, f) }
	querySubtree := func(u int) int { o := nodes[u]; return lzSgt.query(1, o.dfn, o.dfn + o.size - 1)}

	_ = []any{updatePath, queryPath, updateSubtree, querySubtree}
}