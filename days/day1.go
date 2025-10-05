package days

import (
	"aoc_2017/util"
	"strconv"
)

var input_1 = util.Read_input("days/day1_input.txt")

func Day1() []func() int{
	return []func() int{Day1_a, Day1_b}
}

func Day1_a() int {
	runes := []rune(input_1)
	n := len(runes)
	result := 0
	for i, x := range runes{
    	next := runes[(i+1)%n]
		if x == next{
			v, _ := strconv.Atoi(string(x))
			result += v
		}
	}
	return result
}

func Day1_b() int {
	runes := []rune(input_1)
	n := len(runes)
	result := 0

	for i, x := range runes{
    	comp := runes[(i+n/2)%n]
		if x == comp{
			v, _ := strconv.Atoi(string(x))
			result += v
		}
	}
	return result
}