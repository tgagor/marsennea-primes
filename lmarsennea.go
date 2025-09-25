package main

import ("fmt")

func pow(num uint64, exp uint64) uint64 {
	if exp == 0 {
		return 1
	}
	var result uint64
	result = num
	for range exp - 1 {
		result = result * num
	}
	return result
}

func S(k uint64, N uint64) uint64 {
	if k == 1 {
		return 4
	}
	return (pow(S(k-1, N), 2) - 2) % N
}

func lucalLehmerTest(p uint64) bool {
	N := pow(2, p) - 1
	var k uint64
	for k = 1; k < p; k++ {
		if S(k, N) == 0 {
			return true
		}
	}
	return false
}

func main() {
	var p uint64
	for p = range 10 {
		fmt.Printf("2^%d-1 = %d\n", p+1, S(2, p+1) -1 )
	}
}
