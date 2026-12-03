// Exact finite part of the proof of Resta's maximum-area formula.
// Run: go run batch2-grid-triangle-check.go
package main

import "fmt"

type normal struct{ x, y, h int64 }

func abs(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func gcd(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return abs(a)
}

func det(u, v normal) int64 { return abs(u.x*v.y - u.y*v.x) }

func main() {
	var count int64
	for s := int64(3); s < 24; s++ {
		var ns []normal
		for x := int64(0); x <= s; x++ {
			for y := -s; y <= s; y++ {
				if (x == 0 && y <= 0) || gcd(x, y) != 1 {
					continue
				}
				h := s*(x+abs(y)) - 2*x*abs(y)
				ns = append(ns, normal{x, y, h})
			}
		}
		bound := (s-1)*(s-1) + 1
		hits := 0
		for i, u := range ns {
			for j := i + 1; j < len(ns); j++ {
				v := ns[j]
				c := det(u, v)
				for _, w := range ns[j+1:] {
					a, b := det(v, w), det(w, u)
					sum := a*u.h + b*v.h + c*w.h
					rhs := 8 * bound * bound * a * b * c
					if sum*sum > rhs {
						panic(fmt.Sprintf("counterexample: %d %v %v %v", s, u, v, w))
					}
					if sum*sum == rhs {
						hits++
					}
					count++
				}
			}
		}
		if hits == 0 {
			panic("lower bound not attained")
		}
		fmt.Printf("s=%d, normals=%d, attaining triples=%d\n", s, len(ns), hits)
	}
	fmt.Printf("Checked %d triples, all exact.\n", count)
}
