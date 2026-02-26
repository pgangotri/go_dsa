package array

import (
	"fmt"
	"math"
)

func FindSecondLargestAndSmallest() {

	arr := []int{3, 2, 5, 0, 1, 4}

	if len(arr) < 2 {
		fmt.Println("\n No Possible Answer!")
		return
	}

	largest := int(math.Inf(-1))
	sLargest := int(math.Inf(-1))

	smallest := int(math.Inf(1))
	secSmallest := int(math.Inf(1))

	for i := 0; i < len(arr); i++ {
		ele := arr[i]

		if ele < secSmallest {
			if ele < smallest {
				secSmallest = smallest
				smallest = ele
			} else {
				secSmallest = ele
			}
		}

		if ele > sLargest {
			if ele > largest {
				sLargest = largest
				largest = ele
			} else {
				sLargest = ele
			}
		}
	}

	fmt.Println("\nSmallest, SecSmallest, SecLargest, largest", smallest, secSmallest, sLargest, largest)
}
