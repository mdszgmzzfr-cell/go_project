package main

import "fmt"

func main() {
	arr := []int{4, 10, 3, 5, 1, 2}
	heapSort(arr)
	fmt.Println(arr)
}

// 主函数
func heapSort(arr []int) {
	heapSize := len(arr)

	// 1. 建堆阶段
	// 逻辑：从“最后一个父节点”开始，往前遍历到 0
	// 公式：lastParent = n/2 - 1
	for i := heapSize/2 - 1; i >= 0; i-- {
		// TODO: 在这里调用 heapify，对 i 进行下沉
		heapify(arr, heapSize, i)
	}

	// 2. 排序阶段
	// 逻辑：不断把堆顶(arr[0])换到末尾，然后缩小堆的范围
	for i := heapSize - 1; i > 0; i-- {
		// TODO: 把堆顶元素(arr[0]) 和 当前末尾元素(arr[i]) 交换
		arr[0], arr[i] = arr[i], arr[0]

		// TODO: 交换后，0号位置乱了。
		// 调用 heapify 对 0 号位置进行下沉。
		// 注意：现在的堆长度变成了 i (因为 i 后面的是排好的)
		heapify(arr, i, 0)
	}
}

// 核心引擎：下沉操作
// heapSize  是当前堆的大小（防止越界），down 是要下沉的节点下标
func heapify(arr []int, heapSize int, down int) {
	largest := down // 先假设父节点最大
	left := 2*down + 1
	right := 2*down + 2
	// TODO: 如果左孩子存在(left < n) 且 左孩子 > 当前最大值(arr[largest])
	// 更新 largest = left
	if left < heapSize && arr[left] > arr[largest] {
		largest = left
	}

	// TODO: 如果右孩子存在(right < n) 且 右孩子 > 当前最大值(arr[largest])
	// 更新 largest = right
	if right < heapSize && arr[right] > arr[largest] {
		largest = right
	}

	// 如果最大值不是父节点本身，说明需要交换
	if largest != down {
		// TODO: 交换 arr[i] 和 arr[largest]
		arr[down], arr[largest] = arr[largest], arr[down]

		// TODO: 递归调用 heapify，继续对 largest 位置进行下沉
		// heapify(arr, n, largest)
		heapify(arr, heapSize, largest)
	}
}
