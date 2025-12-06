package main

import "fmt"

func main1() {
	arr := []int{5, 1, 9, 3, 7, 4, 8, 6, 2}
	fmt.Println("初始数组:", arr)
	fmt.Println("--------------------------------------------------")
	quickSort(arr, 0, len(arr)-1)
	fmt.Println("--------------------------------------------------")
	fmt.Println("最终结果:", arr)
}

func quickSort(arr []int, low, high int) {
	if low < high {
		pivotIndex := partition(arr, low, high)
		quickSort(arr, low, pivotIndex-1)
		quickSort(arr, pivotIndex+1, high)
	}
}

func partition(arr []int, low, high int) int {
	pivot := arr[high]
	i := low - 1

	fmt.Printf("【分区开始】基准: %d\n", pivot)

	for j := low; j < high; j++ {
		isSmaller := arr[j] < pivot

		fmt.Printf("  [检查] j=%d (值:%d) | i=%d | 比较: %d < %d? %v",
			j, arr[j], i, arr[j], pivot, isSmaller)

		if isSmaller {
			i++ // 守门员进一位
			fmt.Printf(" -> ⚡️交换! (i变%d, 换 arr[%d]和arr[%d])\n", i, i, j)
			arr[i], arr[j] = arr[j], arr[i]
		} else {
			fmt.Printf(" -> 💤不动\n")
		}
	}

	// 基准归位
	fmt.Printf("  [结束] 把基准 %d 换到 i+1 (位置 %d)\n", pivot, i+1)
	arr[i+1], arr[high] = arr[high], arr[i+1]
	fmt.Printf("  当前数组状态: %v\n\n", arr)

	return i + 1
}
