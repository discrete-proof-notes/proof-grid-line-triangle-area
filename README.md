# The largest triangle cut out by three grid lines

[Original question / 原题](https://oeis.org/A234566)

**Theorem.** For every integer n≥4, the greatest area of a triangle bounded by three lines each passing through at least two points of {0,…,n−1}² is ((n−2)²+1)². Giovanni Resta proposed this formula and supplied the attaining lines in 2013. The upper bound below answers the maximum-area question in the comments on [A234566](https://oeis.org/A234566). The minimum-area question in the same entry is separate.

Put s=n−1 and M=(s−1)²+1. Each line has a primitive integral normal u=(x,y), determined up to sign, with |x|,|y|≤s. Write its equation relative to the center of the grid as u·X=t. The largest possible value of 2|t| is

    H(u) = s(|x|+|y|)−2|xy|.

Indeed, two consecutive lattice points on the line differ by (−y,x). Their midpoint, relative to the center, has coordinates of absolute values at most (s−|y|)/2 and (s−|x|)/2. Taking the two endpoints as far as possible in the chosen normal direction attains both coordinate bounds simultaneously. Both signs of the extreme offset occur by central reflection.

For three distinct normal directions u,v,w, let a=|det(v,w)|, b=|det(w,u)| and c=|det(u,v)|, and set S=aH(u)+bH(v)+cH(w). The largest area with these directions is exactly

    S² / (8abc).

To see this, translate two lines' intersection to the origin and use their two normal coordinates as coordinates in the plane. In these coordinates the third equation has coefficients of absolute values a/c and b/c. Its constant is the signed 3-by-3 determinant of the three line equations divided by c. The area is the absolute product of the intercepts divided by 2c, giving that determinant squared divided by 2abc. The determinant is linear in the three offsets with coefficients of absolute values a,b,c, and the signs of their extremes can be chosen independently.

**Large grids, s≥24.** Relabel so that a≤b≤c. For every u, H(u)≤s² by maximizing the bilinear function on [0,s]² at its corners. The linear relation among the normals gives c w=±a u±b v with appropriate signs. Hence cH(w)≤cs(|w_x|+|w_y|)≤2(a+b)s², and

    S/(s²√(abc)) ≤ min(c+a+b, 3(a+b))/√(abc).

For fixed a,b the maximum of this bound over c≥b is at c=b or c=2(a+b). Indeed (c+a+b)/√c decreases until a+b and then increases, while 3(a+b)/√c decreases. The two endpoint bounds are (2+a/b)/√a and (3/√2)√(1/a+1/b). If a≥2 both are at most 3/√2. If a=1,b≥2 they are at most 3√3/2. Both bounds are below √8 M/s² at s=24, and M/s² increases for s≥24. This proves the desired inequality unless a=b=1.

With a=b=1 and c≥3, each absolute coordinate of w is ≤2s/c. Maximizing H on that smaller square at its four corners gives

    cH(w)/s² ≤ max(2,4−8/c).

For c=3 the resulting bound on S/(s²√c) is 4/√3. For c≥4 it is (6−8/c)/√c≤2, since the expression decreases from c=4. Both suffice.

If a=b=c=1, one may give the normals signs such that w=u+v. In each coordinate the three normalized absolute values (divided by s) lie in [0,1] and one equals the sum of the other two. With the index of that sum fixed, the feasible region is a triangle whose vertices are 000 and two vectors of Hamming weight two with entries in {0,1}. For the two coordinates let the two triples be X,Y. Then S/s² is the sum over i of X_i+Y_i−2X_i Y_i. It is linear in either triple with the other fixed, so its maximum is attained at a pair of vertices. At those vertices it is a Hamming distance of at most two. This proves the bound.

Finally suppose a=b=1 and c=2. Changing signs, write u+v=2w. Then |det(u,w)|=1. Every primitive normal has H≤M except possibly directions with absolute coordinates (s,1) or (1,s). For a coordinate zero, primitivity gives H=s. On [1,s−1]² the corner maximum is M. When one coordinate is s in absolute value, H=s²−s·min(|x|,|y|). If w had exceptional direction (s,1) up to square symmetries, both endpoints of the midpoint relation would have first coordinate s, contradicting |det(u,w)|=1. If an endpoint is exceptional, use symmetry to put u=(s,1). Then 0≤w_x≤s and |s w_y−w_x|=1, so w is (1,0) or (s−1,1). In both cases |v| has coordinates (s−2,1), and H(u)+H(v)=2M and H(w)≤M. Thus S≤4M in every case with c=2, giving area at most M².

**Finite check for 3≤s≤23.** The companion Go program enumerates all primitive normals with one sign representative, and all unordered triples of distinct directions. The integer comparison is S²≤8M²abc. Across these 21 grid sizes the program checks 196,863,064 triples, obtaining equality for four triples of directions for each s. All products fit signed 64-bit arithmetic: here a,b,c≤2·23², H≤23², and M≤23². Run with `go run batch2-grid-triangle-check.go`. This finite check is part of the proof.

**Attainment for every s≥3.** Resta's three lines have equations y=(s−2)x+2, y=(s−1)(x−s+1), y=sx. Substituting in the determinant formula gives determinants of absolute sizes 1,2,1 and absolute line-equation determinant 2M, hence area (2M)²/(2·2)=M². Each line contains the two grid points specified in the original problem. This completes the proof.

Resta's lower bound is credited above. This AI-assisted upper-bound proof and its finite computation are submitted for independent review.


## Reproduce

- `go run batch2-grid-triangle-check.go`
