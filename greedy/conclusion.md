# 一些常用结论

## 数组交换问题
**问题**：给你一个数组，排成有序，求最小交换次数
**结论**：最小交换次数为 $n - c$，其中 $c$ 指数组中置换环个数

**问题**：给你一个数组，排成有序，**每次只允许交换相邻两个数字**，求最小交换次数
**结论**：最小交换次数为 **数组中逆序对个数**

**问题**：给你一个长度为 $L$ 的置换环，需要将其分解成若干个长度为 $1$ 或 $2$ 的置换环，最少交换次数
**结论**：最小交换次数为 $\dfrac{L\times (L - 1)}{2}$

## 相邻不同贪心
> 注：这部分版权为灵神所有，[原链接](https://leetcode.cn/discuss/post/3091107/fen-xiang-gun-ti-dan-tan-xin-ji-ben-tan-k58yb/)

以下问题，设 $n$ 是数组 $a$ 的长度，$m$ 是出现次数最多的元素的出现次数。

**问题一**：给定数组 $a$，能否重新排列其中的元素，使得所有相邻元素均不同？如果能，输出重排后的数组。

**答**：如果 $m\le n−m+1$，则可以做到，否则无法做到。

**问题二**：给定数组 $a$，每次操作，删除 $a$ 中的两个不同元素。最多能操作多少次？

**答**：最多操作 $\min(\left\lfloor \dfrac{n}{2} \right\rfloor, n - m)$ 次

**问题三**：给定数组 a，每次操作，删除 a 中的至多两个不同元素。删除所有元素，最少要操作多少次？

**答**：最少操作  $\max(\left\lceil \dfrac{n}{2} \right\rceil, m)$ 次

## 中位数贪心
> 以下理解参考灵神的证明方法一

**问**：给定一个数组 $[a_0, a_1,\dots, a_{n-1}]$，取一个 $x$ 使得 $\sum\limits_{i=0}^{n} \lvert a_i - x\rvert$ 最小，$x$ 可以不在数组中。

**答**：取中位数最小

**证明**：首先看 $a_0$ 和 $a_{n-1}$
1. 假设 $a$ 数组已升序排序，则 $x$ 满足 $a_0\le x\le a_{n-1}$。反证法，如果 $x > a_{n-1}$，则 $x$ 变小时，所有点距离 $x$ 的距离都变小，则距离和变小。
2. 其次，如果 $x$ 在 $[a_0, a_{n-1}]$ 之间，则 $x - a_0 + a_{n-1} - x = a_{n-1} - a_0$，因此无论 $x$ 取何值，$a_0$ 和 $a_1$ 的答案不变。

将上述两点相向移动，对于 $a_1$ 和 $a_{n-2}$，$x$ 同样在两数之间最小，且距离不变。则对于 $a_i$ 和 $a_{n-i-1}$，都满足这样的结论。

考虑收拢到最后
- 如果数组长度为奇数，则 $x$ 取最中间的数最好
- 如果数组长度为偶数，则中间会有两个数，$x$ 取任意一个数都可

最中间的数满足中位数定义，因此称为中位数贪心。

**计算**：0-base 数组，共 $sz$ 个元素
- 如果 $sz$ 为偶数，则一边有 $\dfrac{sz}{2}$ 个元素，$0$ 到 $\dfrac{sz}{2} - 1$ 共 $\dfrac{sz}{2}$ 个元素，因此下标 $\dfrac{sz}{2}$ 表示上中位数。
- 如果 $sz$ 为奇数，则 $\lfloor \dfrac{sz}{2}\rfloor = \dfrac{sz-1}{2}$，一边 $\dfrac{sz-1}{2}$ 个元素，因此下标 $\dfrac{sz}{2}$ 表示中位数。

**距离和**：数组有序见 [点集距离和](https://leetcode.cn/problems/allocate-mailboxes/solutions/3982690/xiao-bai-si-lu-jue-ce-dan-diao-xing-you-uzj2m/)，有直接公式

数组无序，则如图 ![lc-2602_1.svg](https://pic.leetcode.cn/1793337476-DaFXIU-lc-2602_1.svg)

我们需要求出左侧比 $q$ 小的数的和，以及比 $q$ 小的元素个数

## HH 的项链
**问**：给定一个数组，查询任意子数组中出现不同元素的个数

**做法**：将询问按照右端点排序，用 $last$ 数组维护值域内元素最后一次出现的下标，将 $last[x]$ 下标处的数视为 $1$，其左侧的 $x$ 视为 $0$
用树状数组维护区间和，即为答案

[leetcode 4033. 有效 K 个不同元素子数组 I 我的题解](https://leetcode.cn/problems/valid-k-unique-subarrays-i/solutions/4016712/xiao-bai-si-lu-chi-xian-cha-xun-mo-dui-s-y7h7/)

## 范德蒙德卷积
$$
\sum_{i = 0}^{k}\binom{n}{i}\binom{m}{k-i} = \binom{m + n}{k}
$$
[证明及推论](https://oi-wiki.org/math/combinatorics/vandermonde-convolution/)

## Abel 求和公式
分部积分法的离散形式

[导入即证明](https://leetcode.cn/problems/minimum-cost-to-divide-array-into-subarrays/solutions/3633352/hua-fen-xing-dp-shi-zi-bian-xing-pythonj-cwi9/)

对于形如 $\sum m\cdot(s[i]-s[j])$ 的可以用 $\sum s[n]-s[j]$ 代替，求和式子内部不同，但是求和结果一定相同

## 逆序对
**定理**：若原数组为 $[1,n]$ 的一个排列，则如果给定逆序对数组，则原数组固定。

**使用**：如果我们能确定 $x[i]\in [0, i-1]$，则我们能构造出多少个 $x$ 数组（逆序对数组），就可以构造出多少原数组。