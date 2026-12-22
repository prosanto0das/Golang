package main

// for -> only one loop in go, no while or do while

func main() {
	for i := 0; i < 10; i++ {
		//println(i)
	}

	// while style for loop

	j := 0
	for j < 13 {

		j += 2
		if j < 9 {
			continue
		}
		println(j)

	}

}
