package hole

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Use visible mnemonics to assemble programs, then translate to literal bytes
// before passing them to the runner. Labels are already strings of S and T.
const (
	wsPush    = "SS"
	wsDup     = "SLS"
	wsCopy    = "STS"
	wsSwap    = "SLT"
	wsDiscard = "SLL"
	wsSlide   = "STL"
	wsAdd     = "TSSS"
	wsSub     = "TSST"
	wsMul     = "TSSL"
	wsDiv     = "TSTS"
	wsMod     = "TSTT"
	wsStore   = "TTS"
	wsLoad    = "TTT"
	wsLabel   = "LSS"
	wsCall    = "LST"
	wsJump    = "LSL"
	wsZero    = "LTS"
	wsNeg     = "LTT"
	wsReturn  = "LTL"
	wsEnd     = "LLL"
	wsChar    = "TLSS"
	wsNumber  = "TLST"
)

var wsSourceBytes = strings.NewReplacer("S", " ", "T", "\t", "L", "\n")
var wsBinaryDigits = strings.NewReplacer("0", "S", "1", "T")

func wsInteger(op string, n, width int) string {
	sign := "S"
	value := int64(n)
	if value < 0 {
		sign = "T"
		value = -value
	}

	var bits string
	if value != 0 {
		bits = strconv.FormatInt(value, 2)
	}
	return op + sign + strings.Repeat("S", max(0, width-len(bits))) + wsBinaryDigits.Replace(bits) + "L"
}

func wsTarget(op, label string) string { return op + label + "L" }
func wsValue(n int) string             { return wsInteger(wsPush, n, 0) }

func wsText(s string) string {
	var source strings.Builder
	for _, c := range s {
		source.WriteString(wsValue(int(c)))
		source.WriteString(wsChar)
	}
	return source.String()
}

var _ = answerFunc("whitespace", func() []Answer {
	return []Answer{whitespaceRun(), whitespaceRun()}
})

func whitespaceRun() Answer {
	word := randChoice([]string{"Hello", "Tabs", "Spaces", "Golf"})
	greeting := word + ", World!"
	layout := fmt.Sprintf("%c \t %c\n\n\t%c %c", randInt('A', 'Z'), randInt('A', 'Z'), randInt('A', 'Z'), randInt('A', 'Z'))
	before, after := randInt(10, 99), randInt(100, 999)
	stride := randInt(2, 94)
	for gcd(stride, 95) != 1 {
		stride = randInt(2, 94)
	}
	start := randInt(0, 94)
	// Space is a valid result but must appear before the end of the line.
	if (start+94*stride)%95 == 0 {
		start = (start + 1) % 95
	}

	tests := shuffle([]test{
		{wsText(greeting) + wsEnd, greeting},
		{wsText(layout) + wsEnd, layout},
		whitespaceASCII(0, 1, "", "T"),
		{wsValue(before) + wsNumber + wsEnd + wsValue(after) + wsNumber + wsEnd, strconv.Itoa(before)},
		whitespaceASCII(start, stride, "T"+strings.Repeat("S", randInt(1, 6)), "TSST"),
		whitespaceLiterals(),
		whitespaceArithmetic(),
		whitespaceStack(),
		whitespaceHeap(),
		whitespaceBranches(),
		whitespaceRecursion(),
		whitespaceRandomStack(),
		whitespaceMixed(),
	})

	// The usual outputTests helper omits empty results. Keep this result between
	// nonempty ones so the ordinary output judge preserves its newline.
	emptyAt := randInt(1, len(tests)-1)
	emptySource := randChoice([]string{wsEnd, wsValue(randInt(-999, 999)) + wsEnd})
	args := make([]string, 0, len(tests)+1)
	var answer strings.Builder
	for i, t := range tests {
		if i == emptyAt {
			args = append(args, wsSourceBytes.Replace(emptySource))
			answer.WriteByte('\n')
		}
		args = append(args, wsSourceBytes.Replace(t.in))
		answer.WriteString(t.out)
		answer.WriteByte('\n')
	}
	return Answer{Args: args, Answer: answer.String()}
}

func whitespaceASCII(start, stride int, loop, done string) test {
	// For each i in [0, 95), emit (start+i*stride)%95 + 32.
	var in, out strings.Builder
	in.WriteString(wsValue(0) + wsTarget(wsLabel, loop))
	in.WriteString(wsDup + wsValue(stride) + wsMul + wsValue(start) + wsAdd + wsValue(95) + wsMod + wsValue(32) + wsAdd + wsChar)
	in.WriteString(wsValue(1) + wsAdd + wsDup + wsValue(95) + wsSub + wsTarget(wsZero, done))
	in.WriteString(wsTarget(wsJump, loop) + wsTarget(wsLabel, done) + wsEnd)
	for i := range 95 {
		out.WriteByte(byte(32 + (start+i*stride)%95))
	}
	return test{in.String(), out.String()}
}

func whitespaceLiterals() test {
	value := randInt(2, 9000)
	width := randInt(15, 27)
	values := shuffle([]struct {
		source string
		value  int
	}{
		{wsValue(0), 0},
		{wsPush + "TL", 0}, // Negative sign with no magnitude digits.
		{wsInteger(wsPush, 0, width), 0},
		{wsInteger(wsPush, 1, width), 1},
		{wsInteger(wsPush, -1, width), -1},
		{wsInteger(wsPush, value, width), value},
		{wsInteger(wsPush, -value, width), -value},
		{wsValue(math.MinInt32), math.MinInt32},
		{wsValue(math.MaxInt32), math.MaxInt32},
	})
	var in strings.Builder
	out := make([]string, 0, len(values))
	for i, value := range values {
		if i > 0 {
			in.WriteString(wsText(","))
		}
		in.WriteString(value.source + wsNumber)
		out = append(out, strconv.Itoa(value.value))
	}
	return test{in.String() + wsEnd, strings.Join(out, ",")}
}

func whitespaceArithmetic() test {
	a, b := randInt(40, 90), randInt(2, 13)
	q, r := randInt(2, 30), randInt(1, b-1)
	n := b*q + r
	operations := shuffle([]struct {
		a, b int
		op   string
		out  int
	}{
		{a, b, wsAdd, a + b},
		{a, b, wsSub, a - b},
		{b, a, wsSub, b - a},
		{-a, b, wsMul, -a * b},
		{n, b, wsDiv, q},
		{n, b, wsMod, r},
		{-n, b, wsDiv, -q - 1},
		{-n, b, wsMod, b - r},
		{n, -b, wsDiv, -q - 1},
		{n, -b, wsMod, r - b},
		{-n, -b, wsDiv, q},
		{-n, -b, wsMod, -r},
		{b * q, -b, wsDiv, -q},
		{b * q, -b, wsMod, 0},
		{0, b, wsDiv, 0},
		{0, b, wsMod, 0},
	})
	var in strings.Builder
	out := make([]string, 0, len(operations))
	for i, op := range operations {
		if i > 0 {
			in.WriteString(wsText(","))
		}
		in.WriteString(wsValue(op.a) + wsValue(op.b) + op.op + wsNumber)
		out = append(out, strconv.Itoa(op.out))
	}
	return test{in.String() + wsEnd, strings.Join(out, ",")}
}

func whitespaceStack() test {
	// Disjoint ranges keep a copy from the wrong depth observable.
	a, b, c, d := randInt(1, 25), randInt(26, 50), randInt(51, 75), randInt(76, 99)
	in := wsValue(a) + wsValue(b) + wsValue(c) + wsValue(d)
	// [a,b,c,d] -> [a,b,c,d,a,a] -> [a,b,c,a].
	in += wsInteger(wsCopy, 3, 0) + wsInteger(wsCopy, 0, randInt(0, 5)) + wsInteger(wsSlide, 2, 0)
	in += wsSwap + wsSub + wsNumber + wsText(",")
	// [a,b] -> [a,b] -> [b,a] -> [b].
	in += wsInteger(wsSlide, 0, 0) + wsSwap + wsDiscard + wsNumber + wsText(",")
	in += wsValue(a) + wsValue(b) + wsValue(c) + wsInteger(wsSlide, 2, 0) + wsNumber + wsEnd
	return test{in, fmt.Sprintf("%d,%d,%d", a-c, b, c)}
}

func whitespaceHeap() test {
	large, negative := randInt(1<<29, 1<<30), -randInt(1, 250)
	x, y, z, replacement := randInt(-500, -251), randInt(-250, -1), randInt(0, 249), randInt(250, 499)
	sub := strings.Repeat("S", randInt(1, 8)) + "T"
	in := wsValue(0) + wsValue(x) + wsStore
	in += wsValue(negative) + wsValue(y) + wsStore
	in += wsValue(large) + wsValue(z) + wsStore
	in += wsValue(negative) + wsValue(replacement) + wsStore
	in += wsValue(large-1) + wsValue(1) + wsAdd + wsTarget(wsCall, sub) + wsText(",")
	in += wsValue(negative) + wsTarget(wsCall, sub) + wsText(",")
	in += wsValue(0) + wsTarget(wsCall, sub) + wsEnd
	in += wsTarget(wsLabel, sub) + wsLoad + wsNumber + wsReturn
	return test{in, fmt.Sprintf("%d,%d,%d", z, replacement, x)}
}

func whitespaceBranches() test {
	// Empty and zero-padded labels must remain distinct.
	labels := shuffle([]string{"", "S", "SS", "T", "ST"})
	classify, zero, negative, positive, done := labels[0], labels[1], labels[2], labels[3], labels[4]
	values := shuffle([]int{-randInt(2, 99), 0, randInt(2, 99), 0, 1, -1})
	var in, out strings.Builder
	for i, value := range values {
		in.WriteString(wsValue(i+1) + wsValue(value) + wsTarget(wsCall, classify) + wsNumber)
		switch {
		case value == 0:
			out.WriteByte('Z')
		case value < 0:
			out.WriteByte('N')
		default:
			out.WriteByte('P')
		}
		out.WriteString(strconv.Itoa(i + 1))
	}
	in.WriteString(wsEnd + wsTarget(wsLabel, classify) + wsDup + wsTarget(wsZero, zero) + wsTarget(wsNeg, negative) + wsTarget(wsJump, positive))
	for _, block := range shuffle([]string{
		wsTarget(wsLabel, zero) + wsDiscard + wsText("Z"),
		wsTarget(wsLabel, negative) + wsText("N"),
		wsTarget(wsLabel, positive) + wsText("P"),
	}) {
		in.WriteString(block + wsTarget(wsJump, done))
	}
	in.WriteString(wsTarget(wsLabel, done) + wsReturn)
	return test{in.String(), out.String()}
}

func whitespaceRecursion() test {
	factorial := strings.Repeat("T", randInt(1, 10))
	base := "S" + factorial
	var in strings.Builder
	var out []string
	for i, value := range shuffle([]int{0, randInt(4, 7), randInt(8, 10)}) {
		if i > 0 {
			in.WriteString(wsText(","))
		}
		in.WriteString(wsValue(value) + wsTarget(wsCall, factorial) + wsNumber)
		result := 1
		for n := 2; n <= value; n++ {
			result *= n
		}
		out = append(out, strconv.Itoa(result))
	}
	in.WriteString(wsEnd + wsTarget(wsLabel, factorial) + wsDup + wsTarget(wsZero, base))
	in.WriteString(wsDup + wsValue(1) + wsSub + wsTarget(wsCall, factorial) + wsMul + wsReturn)
	in.WriteString(wsTarget(wsLabel, base) + wsDiscard + wsValue(1) + wsReturn)
	return test{in.String(), strings.Join(out, ",")}
}

func whitespaceExpression(depth int) (string, int) {
	if depth == 0 || randInt(0, 4) == 0 {
		value := randInt(-12, 12)
		return wsInteger(wsPush, value, randInt(0, 12)), value
	}
	left, a := whitespaceExpression(depth - 1)
	right, b := whitespaceExpression(depth - 1)
	switch randInt(0, 2) {
	case 0:
		return left + right + wsAdd, a + b
	case 1:
		return left + right + wsSub, a - b
	default:
		return left + right + wsMul, a * b
	}
}

func whitespaceRandomStack() test {
	var in strings.Builder
	var out []string
	stack := []int{}
	push := func() {
		source, value := whitespaceExpression(3)
		in.WriteString(source)
		stack = append(stack, value)
	}
	printTop := func() {
		if len(out) > 0 {
			in.WriteString(wsText(","))
		}
		in.WriteString(wsNumber)
		out = append(out, strconv.Itoa(stack[len(stack)-1]))
		stack = stack[:len(stack)-1]
	}

	push()
	for range 40 {
		top := len(stack) - 1
		switch randInt(0, 6) {
		case 0:
			push()
		case 1:
			in.WriteString(wsDup)
			stack = append(stack, stack[top])
		case 2:
			depth := randInt(0, top)
			in.WriteString(wsInteger(wsCopy, depth, randInt(0, 5)))
			stack = append(stack, stack[top-depth])
		case 3:
			if top > 0 {
				in.WriteString(wsSwap)
				stack[top-1], stack[top] = stack[top], stack[top-1]
			}
		case 4:
			depth := randInt(0, top)
			in.WriteString(wsInteger(wsSlide, depth, randInt(0, 5)))
			stack[top-depth] = stack[top]
			stack = stack[:len(stack)-depth]
		case 5:
			if top > 0 {
				in.WriteString(wsDiscard)
				stack = stack[:top]
			}
		case 6:
			if top > 0 {
				printTop()
			}
		}
	}
	for len(stack) > 0 {
		printTop()
	}
	return test{in.String() + wsEnd, strings.Join(out, ",")}
}

func whitespaceMixed() test {
	address, counter := randInt(30, 300), -randInt(30, 300)
	// Odd start and increment, with an even modulus, exercise both subroutine paths.
	start, step, factor, modulus := 2*randInt(5, 49)+1, 2*randInt(0, 6)+1, randInt(2, 7), 2*randInt(20, 49)
	count := randInt(7, 18)
	labels := shuffle([]string{"S", "T", "SS", "ST"})
	loop, done, update, even := labels[0], labels[1], labels[2], labels[3]
	in := wsValue(address) + wsValue(start) + wsStore + wsValue(counter) + wsValue(count) + wsStore
	in += wsTarget(wsLabel, loop) + wsValue(address) + wsLoad + wsTarget(wsCall, update)
	in += wsDup + wsValue(address) + wsSwap + wsStore + wsNumber
	in += wsValue(counter) + wsLoad + wsValue(1) + wsSub + wsDup + wsValue(counter) + wsSwap + wsStore
	in += wsTarget(wsZero, done) + wsText(",") + wsTarget(wsJump, loop) + wsTarget(wsLabel, done) + wsEnd
	in += wsTarget(wsLabel, update) + wsDup + wsValue(2) + wsMod + wsTarget(wsZero, even)
	in += wsValue(step) + wsAdd + wsValue(modulus) + wsMod + wsReturn
	in += wsTarget(wsLabel, even) + wsValue(factor) + wsMul + wsValue(modulus) + wsMod + wsReturn
	out := make([]string, count)
	value := start
	for i := range out {
		if value%2 == 0 {
			value = value * factor % modulus
		} else {
			value = (value + step) % modulus
		}
		out[i] = strconv.Itoa(value)
	}
	return test{in, strings.Join(out, ",")}
}
