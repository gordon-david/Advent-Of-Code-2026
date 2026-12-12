package main

func main() {
	part_1()
}

const MAX_DEPTH int = 8

func part_1() {
	part_1_recurse(0, [MAX_DEPTH]int{})
}

func part_1_recurse(currentDepth int, currentList [MAX_DEPTH]int) {
	if currentDepth > MAX_DEPTH || len(currentList) > MAX_DEPTH {
		return
	}

	// perform work for this node if list is complete
	if currentDepth == MAX_DEPTH {
		// fmt.Printf("%v\n", currentList)
		return
	}

	// iterate through values for current depth
	for i := 0; i < MAX_DEPTH; i++ {
		// copy list
		next := currentList

		// update at current depth
		next[currentDepth] = i
		part_1_recurse(currentDepth+1, next)
	}
}
