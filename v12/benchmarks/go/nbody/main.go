// Matched Go program for v12/examples/benchmarks/nbody.able (parallel arrays,
// as in the Able program).
package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

func offsetMomentum(vx, vy, vz, mass []float64, solarMass float64) {
	px, py, pz := 0.0, 0.0, 0.0
	for i := range vx {
		px += vx[i] * mass[i]
		py += vy[i] * mass[i]
		pz += vz[i] * mass[i]
	}
	vx[0] = -px / solarMass
	vy[0] = -py / solarMass
	vz[0] = -pz / solarMass
}

func energy(x, y, z, vx, vy, vz, mass []float64) float64 {
	e := 0.0
	n := len(x)
	for i := 0; i < n; i++ {
		mi := mass[i]
		e += 0.5 * mi * (vx[i]*vx[i] + vy[i]*vy[i] + vz[i]*vz[i])
		for j := i + 1; j < n; j++ {
			dx, dy, dz := x[i]-x[j], y[i]-y[j], z[i]-z[j]
			e -= (mi * mass[j]) / math.Sqrt(dx*dx+dy*dy+dz*dz)
		}
	}
	return e
}

func advance(x, y, z, vx, vy, vz, mass []float64, dt float64) {
	n := len(x)
	for i := 0; i < n-1; i++ {
		ivx, ivy, ivz, mi := vx[i], vy[i], vz[i], mass[i]
		for j := i + 1; j < n; j++ {
			dx, dy, dz := x[i]-x[j], y[i]-y[j], z[i]-z[j]
			dSquared := dx*dx + dy*dy + dz*dz
			dist := math.Sqrt(dSquared)
			mag := dt / (dSquared * dist)
			mj := mass[j]
			ivx -= dx * mj * mag
			ivy -= dy * mj * mag
			ivz -= dz * mj * mag
			vx[j] += dx * mi * mag
			vy[j] += dy * mi * mag
			vz[j] += dz * mi * mag
		}
		vx[i], vy[i], vz[i] = ivx, ivy, ivz
	}
	for i := 0; i < n; i++ {
		x[i] += dt * vx[i]
		y[i] += dt * vy[i]
		z[i] += dt * vz[i]
	}
}

func format(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func main() {
	pi := 3.141592653589793
	solarMass := 4.0 * pi * pi
	daysPerYear := 365.24
	x := []float64{0, 4.84143144246472090e+00, 8.34336671824457987e+00, 1.28943695621391310e+01, 1.53796971148509165e+01}
	y := []float64{0, -1.16032004402742839e+00, 4.12479856412430479e+00, -1.51111514016986312e+01, -2.59193146099879641e+01}
	z := []float64{0, -1.03622044471123109e-01, -4.03523417114321381e-01, -2.23307578892655734e-01, 1.79258772950371181e-01}
	vx := []float64{0, 1.66007664274403694e-03 * daysPerYear, -2.76742510726862411e-03 * daysPerYear, 2.96460137564761618e-03 * daysPerYear, 2.68067772490389322e-03 * daysPerYear}
	vy := []float64{0, 7.69901118419740425e-03 * daysPerYear, 4.99852801234917238e-03 * daysPerYear, 2.37847173959480950e-03 * daysPerYear, 1.62824170038242295e-03 * daysPerYear}
	vz := []float64{0, -6.90460016972063023e-05 * daysPerYear, 2.30417297573763929e-05 * daysPerYear, -2.96589568540237556e-05 * daysPerYear, -9.51592254519715870e-05 * daysPerYear}
	mass := []float64{solarMass, 9.54791938424326609e-04 * solarMass, 2.85885980666130812e-04 * solarMass, 4.36624404335156298e-05 * solarMass, 5.15138902046611451e-05 * solarMass}

	offsetMomentum(vx, vy, vz, mass, solarMass)
	fmt.Println(format(energy(x, y, z, vx, vy, vz, mass)))
	steps := 500000
	if len(os.Args) > 1 {
		if v, err := strconv.Atoi(os.Args[1]); err == nil && v > 0 {
			steps = v
		}
	}
	for i := 0; i < steps; i++ {
		advance(x, y, z, vx, vy, vz, mass, 0.01)
	}
	fmt.Println(format(energy(x, y, z, vx, vy, vz, mass)))
}
