package sortodd

func SelectionSortOdds(arr []int) {
	// Collecting the indices of all odd elements
	oddIdx := make([]int, 0, len(arr))
	for i, v := range arr {
		if v%2 != 0 {
			oddIdx = append(oddIdx, i)
		}
	}

	// Selection sort by odd indices, look for the next minimum element
	// and replace it with the current one
	for i := 0; i < len(oddIdx)-1; i++ {
		minId := i
		for j := i + 1; j < len(oddIdx); j++ {
			if arr[oddIdx[j]] < arr[oddIdx[minId]] {
				minId = j
			}
		}
		if minId != i {
			arr[oddIdx[i]], arr[oddIdx[minId]] = arr[oddIdx[minId]], arr[oddIdx[i]]
		}
	}
}
