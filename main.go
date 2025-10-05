package main

import (
	"aoc_2017/days"
	"fmt"
	"os"
	"strconv"
)

func call_fn(day int, fn []func()int){
	    p_a := fn[0]()
        fmt.Printf("Day %d\n", day + 1)
        fmt.Printf("\tA: %d\n", p_a)
        p_b := fn[1]()
        fmt.Printf("\tB: %d\n", p_b)
}

func main() {
    fmt.Println(len(os.Args), os.Args)
    all := true
    // Days functions
    fns := [][]func() int{days.Day1(),days.Day2(),days.Day3()}
    // Value of days to call
    dv := make([]bool, 25)
    args := os.Args[1:]
    if (len(args) > 0){
        all = false
        for _, d := range args{
        v, _ := strconv.Atoi(d)
        dv[v-1] = true
        }
    }
    // call all functions or days specified
    for i, fn := range fns{
        if (all || dv[i]){
            call_fn(i, fn)
        }
    }
}