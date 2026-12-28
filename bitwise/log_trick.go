package bitwise

import (
	"fmt"
	"slices"
)

// 对于每个右端点 i，计算所有子数组的或值，打印这些或值的分布范围（子数组左端点范围）
// 时间复杂度 O(nlogU)，其中 U = max(nums)
func logTrick(nums []int) {
	type pair struct{ or, left int }
	data := []pair{}
	for i, x := range nums {
		for j := range data {
			data[j].or |= x // **根据题目修改**
		}
		data = append(data, pair{x, i})

		data = slices.CompactFunc(data, func(p, q pair) bool {
			return p.or == q.or
		})

		fmt.Println(i, x)
		for j, p := range data {
			val := p.or
			left := p.left
			right := i
			if j < len(data)-1 {
				right = data[j+1].left - 1
			}
			fmt.Println(left, right, val)
		}
	}
}