package hole

import (
	"fmt"
	"strings"
)

var _ = answerFunc("billiards", func() []Answer {
	tests := []test{}
	addTest := func(height, width int) {
		common := gcd(height, width)
		patternSize := common * 2
		var answer strings.Builder
		for y := range height {
			if y > 0 {
				answer.WriteByte('\n')
			}
			for x := range width {
				if x%patternSize == y%patternSize {
					answer.WriteByte('\\')
				} else if x%patternSize == patternSize-1-y%patternSize {
					answer.WriteByte('/')
				} else {
					answer.WriteByte(' ')
				}
			}
		}
		tests = append(tests, test{fmt.Sprint(height, width), answer.String()})
	}
	for i := range 32 {
		common := i%5 + 1
		for {
			height := common * randInt(1, 2)
			width := common * randInt(1, 5)
			if gcd(height, width) == common {
				addTest(height, width)
				break
			}
		}
	}
	// Include a single column and both coprime and non-coprime
	// dimensions with multiple reflections. Preserve the number
	// of tests for each height.
	addTest(6, 4)
	addTest(7, 3)
	addTest(8, 1)
	for i := range 29 {
		addTest(i%8+1, randInt(1, 20))
	}

	return outputTestsWithSep("\n\n", shuffle(tests))
})
