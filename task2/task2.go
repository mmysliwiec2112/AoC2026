// r, o, y, g, b, v
//  to jest po prostu system o podstawie 6

//  r->o - 1; r ->y - 2; o -> r - 5
//  w liscie bierzesz element n i n+1 i porównujesz je według
//  systemu liczb
//   r=0;o=1;y=2;g=3;b=4;v=5 <- mapa
//

//  jesli a < b -> b - a
//  jesli a > b -> 6 - a + b
package main

import(
	"fmt"
	"os"
	"bytes"
	"sort"
	"strings"
)

func read_file() ([]byte) {
	f, err := os.ReadFile("/Users/mi.mysliwiec/Courses/AoC2026/task2/input.txt")
	f = bytes.TrimSpace(f)
	if err != nil {
		panic(err)
	}
	return f
}

func count_steps(f []string, translate map[string]int) (int, int) {
	steps := 0
	steps_count := 0
	for i := range (len(f) - 1) {
		// fmt.Println(f[i])
		steps_count = steps_count + 1
		a := translate[f[i]]
		b := translate[f[i+1]]
		if a < b{
			steps = steps + (b - a)
		} else {
			steps = steps + (6 - a + b)
		}
	}
	return steps, steps_count
}

func main () {
	// variables
	steps_order := map[string]int {
		"r": 0,
		"o": 5,
		"y": 4,
		"g": 3,
		"b": 2,
		"v": 1,
	}
	translate := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}

	// reading in the file
	f := read_file()
	s := strings.Split(string(f), "")
	s = append([]string{"r"}, s...)

	// iterating loop for the first part
	steps, steps_count := count_steps(s, translate)

	// iterating loop for the second part
	sort.Slice(s, func (i, j int) bool {
		return steps_order[s[i]] < steps_order[s[j]]
	})
	steps, steps_count = count_steps(s, translate)

	// prining out the results
	fmt.Println(steps)
	fmt.Println(steps_count)
}
