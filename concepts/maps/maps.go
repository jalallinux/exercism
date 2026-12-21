package main

import "fmt"

type P struct{ Age int }

func main() {
	// 1. var + type + make
	var m1 map[string]int = make(map[string]int)
	m1["a"] = 1

	// 2. var + inferred type + make
	var m2 = make(map[string]int)
	m2["a"] = 1

	// 3. short declaration + make
	m3 := make(map[string]int)
	m3["a"] = 1

	// 4. make with capacity hint
	m4 := make(map[string]int, 10)
	m4["a"] = 1

	// 5. empty literal
	m5 := map[string]int{}
	m5["a"] = 1

	// 6. literal with initial values
	m6 := map[string]int{
		"a": 1,
		"b": 2,
	}

	// 7. var + literal
	var m7 = map[string]int{"a": 1}
	m7["b"] = 2

	// 8. var + type + literal
	var m8 map[string]int = map[string]int{"a": 1}
	m8["b"] = 2

	// 9. nil map: read OK, write panics. Assign a map before writing.
	var m9 map[string]int
	fmt.Println(" nil read:", m9["x"], len(m9))
	m9 = map[string]int{}
	m9["a"] = 1

	// 10. nested map (inner type omitted in literal)
	m10 := map[string]map[string]int{
		"x": {"a": 1},
	}
	m10["y"] = map[string]int{"b": 2}

	// 11. map of structs
	m11 := map[string]P{
		"amir": {Age: 21},
	}
	m11["ali"] = P{Age: 22}

	// 12. map of slices
	m12 := map[string][]int{"a": {1, 2}}
	m12["b"] = append(m12["b"], 3, 4, 5)

	// 13. overwrite, comma-ok check, delete
	m13 := map[string]int{}
	m13["a"] = 1
	m13["a"] = 2
	if v, ok := m13["a"]; ok {
		fmt.Println(" m13 a =", v)
	}
	delete(m13, "a")
	if _, ok := m13["a"]; !ok {
		fmt.Println(" m13 a doesn't exists")
	}

	for i, m := range []map[string]int{m1, m2, m3, m4, m5, m6, m7, m8, m9} {
		fmt.Println("m", i+1, m)
	}
	fmt.Println("m10", m10)
	fmt.Println("m11", m11)
	fmt.Println("m12", m12)
	fmt.Println("m13", m13)
}
