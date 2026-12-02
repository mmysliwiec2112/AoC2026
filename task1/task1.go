// i just need to go through the list and count all of the occurences I'd say
// i can also speed up the process by counting the index from one to n/3 and so on

package main

import (
	"fmt"
	"path/filepath"
	"os"
	// "reflect"
	// "io"
	"bufio"
	"strconv"
	"sort"
)

func main() {
	path := filepath.Join("." , "input.txt")
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	m := make(map[int]int)
	for scanner.Scan() {
		line, err := strconv.Atoi(scanner.Text())
		if err != nil {
			panic(err)
		}
		_, ok := m[line]
		if ok {
			m[line] = m[line] + 1
		} else {
			m[line] = 1
		}
	}
	fmt.Println(m)

	keys := make([]int, 0, len(m))

	for key := range m {
		keys = append(keys, key)
	}

	sort.Slice(keys, func(i, j int) bool {
		return m[keys[i]] < m[keys[j]]
	})

	for _, key := range keys {
		fmt.Println(key, m[key])
	}
}
