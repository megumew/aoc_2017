package days

import (
	"aoc_2017/util"
	"slices"
	"strconv"
	"strings"
)

var input_2 = util.Read_input("days/day2_input.txt")

func Day2() []func() int{
	return []func() int{Day2_a, Day2_b}
}

func Day2_a() int {
	lines := strings.Split(strings.ReplaceAll(input_2, "\r\n", "\n"), "\n")
	result := 0
	for _, line := range lines{
		s_vals := strings.Fields(line)
		vals := []int{}
		for _, w := range s_vals{
			i, _ := strconv.Atoi(w)
			vals = append(vals, i)
		}
		result += (slices.Max(vals) - slices.Min(vals)) 
	}
	return result
}

func Day2_b() int {
	lines := strings.Split(strings.ReplaceAll(input_2, "\r\n", "\n"), "\n")
	result := 0
	for _, line := range lines{
		s_vals := strings.Fields(line)
		vals := []int{}
		for _, w := range s_vals{
			i, _ := strconv.Atoi(w)
			vals = append(vals, i)
		}
		for i, val := range vals{
			for j, val2 := range vals{
				if (val % val2 == 0 && i != j){
					result += val/val2
				}
			}
		}
	}
	return result
}