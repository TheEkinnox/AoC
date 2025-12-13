package utility

type Range struct {
	Start int
	End   int
}

func IsInRange(val int, r Range) bool {
	return val >= r.Start && val <= r.End
}

func IsInAnyRange(val int, ranges []Range) bool {
	for _, r := range ranges {
		if IsInRange(val, r) {
			return true
		}
	}
	return false
}

func MergeRanges(ranges []Range) (out []Range) {
	if len(ranges) < 2 {
		return ranges
	}

	for {
		mergeCount := 0

		for _, r := range ranges {
			wasFound := false

			for i := 0; i < len(out); i++ {
				if (r.Start < out[i].Start && r.End < out[i].Start) || (r.Start > out[i].End && r.End > out[i].End) {
					continue
				}

				if r.Start >= out[i].Start && r.End <= out[i].End {
					wasFound = true
					mergeCount++
					break
				}

				if r.Start < out[i].Start && r.End > out[i].End {
					out[i].Start = r.Start
					out[i].End = r.End
					wasFound = true
					mergeCount++
					break
				}

				if r.Start < out[i].Start && r.End >= out[i].Start && r.End <= out[i].End {
					out[i].Start = r.Start
					r.End = out[i].Start - 1
					mergeCount++
				}

				if r.Start >= out[i].Start && r.Start <= out[i].End && r.End > out[i].End {
					out[i].End = r.End
					r.Start = out[i].End + 1
					mergeCount++
				}

				wasFound = (r.End - r.Start + 1) < 0
			}

			if !wasFound {
				out = append(out, r)
			}
		}

		if mergeCount == 0 {
			return out
		}

		ranges = out
		out = []Range{}
	}
}
