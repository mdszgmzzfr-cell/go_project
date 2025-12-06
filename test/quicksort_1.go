package main

import "fmt"

func main2() {
	// 示例：找第 2 大的数。
	// 排序后应该是 [1, 2, 3, 4, 5, 6]，第2大是 5，对应下标 4 (n-k = 6-2 = 4)
	nums := []int{3, 5, 2, 1, 2, 4}
	k := 2
	fmt.Printf("🔍 原始数组: %v, 目标: 找第 %d 大 (即排序后下标 %d)\n", nums, k, len(nums)-k)
	fmt.Println("--------------------------------------------------")

	result := findKthLargest(nums, k)
	fmt.Println("--------------------------------------------------")
	fmt.Printf("🎉 最终结果: %d\n", result)
}

func findKthLargest(nums []int, k int) int {
	n := len(nums)
	// 注意：第 k 大 = 排序后下标为 n-k 的元素
	return quickselect(nums, 0, n-1, n-k)
}

func quickselect(nums []int, l, r, k int) int {
	// 打印当前递归层级的信息
	fmt.Printf("\n【进入递归】范围 [%d, %d], 当前数组: %v\n", l, r, nums)

	if l == r {
		fmt.Printf("  🛑 范围缩小到 1 个数，找到目标: %d\n", nums[k])
		return nums[k]
	}

	partition := nums[l] // 选取最左边的数为基准
	i := l - 1
	j := r + 1

	fmt.Printf("  ⚖️ 基准值 (Pivot): %d, i初始: %d, j初始: %d\n", partition, i, j)

	for i < j {
		// i 从左往右找，只要比基准小就一直走，直到找到一个 >= 基准的
		for {
			i++
			if nums[i] >= partition {
				break
			}
		}

		// j 从右往左找，只要比基准大就一直走，直到找到一个 <= 基准的
		for {
			j--
			if nums[j] <= partition {
				break
			}
		}

		fmt.Printf("    -> 🔎 寻找中: i停在下标%d(值%d), j停在下标%d(值%d) ", i, nums[i], j, nums[j])

		if i < j {
			fmt.Printf("=> ⚡️交换!\n")
			nums[i], nums[j] = nums[j], nums[i]
			fmt.Printf("       (交换后数组: %v)\n", nums)
		} else {
			fmt.Printf("=> ❌相遇或错过，停止循环\n")
		}
	}

	// 此时 j 是左右两半的分界线
	// 左半部分是 [l, j] (都 <= partition)
	// 右半部分是 [j+1, r] (都 >= partition)
	fmt.Printf("  ✂️ 分区结束，分界线 j=%d。左边[%d-%d], 右边[%d-%d]\n", j, l, j, j+1, r)

	// 判断目标 k 在哪一边
	if k <= j {
		fmt.Printf("  👈 目标下标 %d 在左半边，递归左边...\n", k)
		return quickselect(nums, l, j, k)
	} else {
		fmt.Printf("  👉 目标下标 %d 在右半边，递归右边...\n", k)
		return quickselect(nums, j+1, r, k)
	}
}
