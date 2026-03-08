package main

// estimate finds peaks from both sides and subtracts terrain height.
// Time complexity: O(n) - we traverse the array a few times, but each traversal is O(n).
// Memory complexity: O(n) - we use two additional arrays to store the left and right peaks.
func estimate(levels []uint) uint { // no sense to use int, as negative values are not expected
	numLevels := len(levels)
	if numLevels < 3 { // Need at least 3 points to form a reservoir
		return 0
	}

	leftMax := make([]uint, numLevels)
	rightMax := make([]uint, numLevels)

	// 1. Find the tallest bar to the left of each point
	leftMax[0] = levels[0]
	for i := 1; i < numLevels; i++ {
		leftMax[i] = max(leftMax[i-1], levels[i])
	}

	// 2. Find the tallest bar to the right of each point
	rightMax[numLevels-1] = levels[numLevels-1]
	for i := numLevels - 2; i >= 0; i-- {
		rightMax[i] = max(rightMax[i+1], levels[i])
	}

	// 3. Calculate total oil volume
	var totalOil uint
	for i := range numLevels {
		// Oil level is bounded by the lower of two surrounding peaks
		limit := min(leftMax[i], rightMax[i])
		// Add difference between limit and ground level
		totalOil += limit - levels[i]
	}

	return totalOil
}
