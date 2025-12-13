package utility

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"golang.org/x/exp/constraints"
)

type Vec2 = [2]int
type Vec3 = [3]int

type Vec interface {
	Vec2 | Vec3
}

func VecSize[T Vec]() int {
	var dummy T
	return len(dummy)
}

func Abs[T Number](val T) T {
	return Ternary(val < 0, -val, val)
}

func Pow[T constraints.Integer](val, exp T) T {
	if exp == 0 {
		return 1
	}

	for i := T(0); i < exp; i++ {
		val *= val
	}

	return val
}

func Sum[T Numeral](s []T) (sum T) {
	for _, val := range s {
		sum += val
	}

	return sum
}

func Min[T Number](a, b T) T {
	return Ternary(a < b, a, b)
}

func Max[T Number](a, b T) T {
	return Ternary(a > b, a, b)
}

func SliceMinFunc[T any](s []T, cmp func(a, b T) int) (T, int) {
	min := s[0]
	index := 0

	for i, val := range s {
		if cmp(val, min) < 0 {
			min = val
			index = i
		}
	}

	return min, index
}

func SliceMaxFunc[T any](s []T, offset int, cmp func(a, b T) int) (T, int) {
	max := s[offset]
	index := offset

	for i := offset + 1; i < len(s); i++ {
		if cmp(s[i], max) > 0 {
			max = s[i]
			index = i
		}
	}

	return max, index
}

func SliceMin[T cmp.Ordered](s []T) (T, int) {
	return SliceMinFunc(s, cmp.Compare)
}

func SliceMax[T cmp.Ordered](s []T, offset int) (T, int) {
	return SliceMaxFunc(s, offset, cmp.Compare)
}

func SqrDistance[T Vec](a, b T) (sqrDist int) {
	for i := range len(a) {
		tmp := a[i] - b[i]
		sqrDist += tmp * tmp
	}

	return
}

func Distance[T Vec](a, b T) float64 {
	return math.Sqrt(float64(SqrDistance(a, b)))
}

func CompressVecs[T Vec](vecs []T) (decompressionMap [][]int) {
	if len(vecs) == 0 {
		return
	}

	// Work on a copy to preserve the original order in case it matters
	vecsCopy := CloneRefs(vecs)
	vecSize := VecSize[T]()

	compressionMap := make([]map[int]int, vecSize)
	decompressionMap = make([][]int, vecSize)

	for i := range compressionMap {
		slices.SortFunc(vecsCopy, func(a, b *T) int {
			return (*a)[i] - (*b)[i]
		})

		subMap := &compressionMap[i]
		*subMap = make(map[int]int)

		for j := range vecsCopy {
			val := (*vecsCopy[j])[i]
			compressed, found := (*subMap)[val]

			if found {
				(*vecsCopy[j])[i] = compressed
				continue
			}

			compressed = len(*subMap)
			(*subMap)[val] = compressed
			(*vecsCopy[j])[i] = compressed
		}

		decompressionSubMap := &decompressionMap[i]
		*decompressionSubMap = make([]int, len(*subMap))

		for k, v := range *subMap {
			(*decompressionSubMap)[v] = k
		}
	}

	return
}

func DecompressVecs[T Vec](decompressionMap [][]int, vecs ...*T) error {
	vecSize := VecSize[T]()

	if len(decompressionMap) != vecSize {
		return fmt.Errorf("incompatible vector and decompression map sizes (%d != %d)", vecSize, len(decompressionMap))
	}

	for _, vec := range vecs {
		for i := range vecSize {
			subMapLen := len(decompressionMap[i])
			val := (*vec)[i]

			if val >= subMapLen {
				return fmt.Errorf("%d not found in the decompression map", val)
			}

			(*vec)[i] = decompressionMap[i][val]
		}
	}

	return nil
}

func DecompressVecSlice[T Vec](vecs []T, decompressionMap [][]int) error {
	for i := range vecs {
		err := DecompressVecs(decompressionMap, &vecs[i])

		if err != nil {
			return err
		}
	}

	return nil
}
