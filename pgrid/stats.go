package pgrid

import (
	"math"
	"sort"

	"github.com/ptiles/ant/seq"
)

func Uniq() (int, int) {
	uPoints := 0
	uMaps := 0

	for ax0, ax1 := range AxesCanon() {
		uArr := aValues[ax0][ax1]
		for _, dMap := range uArr.Maps {
			if dMap != nil {
				uPoints += len(dMap)
				uMaps += 1
			}
		}
	}

	return uPoints, uMaps
}

type Bounds [GridLinesTotal]struct {
	Axis     uint8     `json:"axis"`
	Min      OffsetInt `json:"min"`
	MinCount int       `json:"minCount"`
	Max      OffsetInt `json:"max"`
	MaxCount int       `json:"maxCount"`

	Counts OffsetCounts `json:"counts"`
}

type BoundsSize [GridLinesTotal]OffsetInt

func GetBounds(limit int) (Bounds, BoundsSize, OffsetInt, OffsetInt) {
	bounds := Bounds{}
	for ax := range GridLinesTotal {
		bounds[ax].Axis = ax
		bounds[ax].Min = math.MaxInt32
		bounds[ax].Max = math.MinInt32
	}

	for ax0, ax1 := range AxesCanon() {
		uArr := aValues[ax0][ax1]
		for i, dMap := range uArr.Maps {
			baseOff0 := OffsetInt(uArr.Min.Offset0+upInt(i)%uArr.Stride) << bits
			baseOff1 := OffsetInt(uArr.Min.Offset1+upInt(i)/uArr.Stride) << bits
			for dCoord := range dMap {
				off0 := OffsetInt(dCoord.Offset0) + baseOff0
				off1 := OffsetInt(dCoord.Offset1) + baseOff1

				if off0 < bounds[ax0].Min {
					bounds[ax0].Min = off0
					bounds[ax0].MinCount = 1
				} else if off0 == bounds[ax0].Min {
					bounds[ax0].MinCount += 1
				}
				if off1 < bounds[ax1].Min {
					bounds[ax1].Min = off1
					bounds[ax1].MinCount = 1
				} else if off1 == bounds[ax1].Min {
					bounds[ax1].MinCount += 1
				}

				if off0 > bounds[ax0].Max {
					bounds[ax0].Max = off0
					bounds[ax0].MaxCount = 1
				} else if off0 == bounds[ax0].Max {
					bounds[ax0].MaxCount += 1
				}
				if off1 > bounds[ax1].Max {
					bounds[ax1].Max = off1
					bounds[ax1].MaxCount = 1
				} else if off1 == bounds[ax1].Max {
					bounds[ax1].MaxCount += 1
				}
			}
		}
	}

	sizeMin := OffsetInt(math.MaxInt32)
	sizeMax := OffsetInt(math.MinInt32)
	sizes := BoundsSize{}
	for ax := range GridLinesTotal {
		diff := bounds[ax].Max - bounds[ax].Min
		sizes[ax] = diff
		if diff < sizeMin {
			sizeMin = diff
		}
		if diff > sizeMax {
			sizeMax = diff
		}
	}

	topCounts := TopCounts(limit)
	for ax := range GridLinesTotal {
		bounds[ax].Counts = topCounts[ax]
	}

	return bounds, sizes, sizeMin, sizeMax
}

type OffsetCount struct {
	Offset OffsetInt `json:"offset"`
	Count  int       `json:"count"`
	Row    int       `json:"wythoffRow,omitempty"`
	Col    int       `json:"wythoffCol,omitempty"`
}
type OffsetCounts []OffsetCount

func (oc OffsetCounts) Len() int           { return len(oc) }
func (oc OffsetCounts) Less(i, j int) bool { return oc[i].Count > oc[j].Count }
func (oc OffsetCounts) Swap(i, j int)      { oc[i], oc[j] = oc[j], oc[i] }

func TopCounts(limit int) [GridLinesTotal]OffsetCounts {
	countsMap := [GridLinesTotal]map[OffsetInt]int{}
	for ax := range GridLinesTotal {
		countsMap[ax] = make(map[OffsetInt]int)
	}

	for ax0, ax1 := range AxesCanon() {
		uArr := aValues[ax0][ax1]
		for i, dMap := range uArr.Maps {
			baseOff0 := OffsetInt(uArr.Min.Offset0+upInt(i)%uArr.Stride) << bits
			baseOff1 := OffsetInt(uArr.Min.Offset1+upInt(i)/uArr.Stride) << bits
			for dCoord := range dMap {
				off0 := OffsetInt(dCoord.Offset0) + baseOff0
				off1 := OffsetInt(dCoord.Offset1) + baseOff1

				countsMap[ax0][off0] += 1
				countsMap[ax1][off1] += 1
			}
		}
	}

	var topCounts [GridLinesTotal]OffsetCounts
	for ax := range GridLinesTotal {
		if limit > 0 {
			topCounts[ax] = axisCounts(countsMap[ax])[:limit]
		} else {
			topCounts[ax] = axisCounts(countsMap[ax])
		}
	}

	return topCounts
}

func axisCounts(countsMap map[OffsetInt]int) OffsetCounts {
	countsSlice := make(OffsetCounts, len(countsMap))
	i := 0
	for offset, count := range countsMap {
		rev := seq.WythoffReverse[int(offset)]
		countsSlice[i] = OffsetCount{Offset: offset, Count: count, Row: rev.Row, Col: rev.Col}
		i++
	}
	sort.Sort(countsSlice)
	return countsSlice
}
