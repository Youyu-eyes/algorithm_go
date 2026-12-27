package bitwise

import (
	"fmt"
	"slices"
)

// 对于每个右端点 i，计算所有子数组的或值，打印这些或值的分布范围（子数组左端点范围）
// 时间复杂度 O(nlogU)，其中 U = max(nums)
func logTrick(nums []int) {
	type pair struct{ or, left int } // 子数组或值，最小左端点
	data := []pair{}
	for i, x := range nums {
		// 计算右端点为 i 的子数组或值
		for j := range data {
			data[j].or |= x // **根据题目修改**
		}
		// x 单独一个数作为子数组
		data = append(data, pair{x, i})

		data = slices.CompactFunc(data, func(p, q pair) bool {
			return p.or == q.or
		})

		fmt.Println(i, x)
		for k, p := range data {
			orVal := p.or
			left := p.left
			right := i
			if k < len(data)-1 {
				right = data[k+1].left - 1
			}
			// 对于左端点在 [left, right]，右端点为 i 的子数组，或值都是 orVal
			fmt.Println(left, right, orVal)
		}
	}
}