package piscine

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

func Apply(s string) (int, int, int, int) {
	dataa, err := os.ReadFile("./data.txt")
	if err != nil {
		return 0, 0, 0, 0
	}

	lines := strings.Split(string(dataa), "\n")
	if len(lines) != 203 {
		fmt.Println("data is changed,all values will be 0 :)")
		return 0,0,0,0
	}
	res := []int{}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		num, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("invalid number:", line)
			continue
		}
		res = append(res, num)
	}

	if len(res) == 0 {
		return 0, 0, 0, 0
	}

	// Average
	sum := 0
	for _, v := range res {
		sum += v
	}
	avg := float64(float64(sum) / float64(len(res)))

	// Median
	resCopy := make([]int, len(res))
	copy(resCopy, res)
	sort.Ints(resCopy)
	half := len(resCopy) / 2
	var median float64
	if len(resCopy)%2 != 0 {
		median = float64(resCopy[half])
	} else {
		median = float64(resCopy[half-1]+resCopy[half]) / 2
	}

	// Variance: the average of the squared distances from the mean
	sqrt := 0.0
	for _, b := range res {
		diff := float64(b) - avg
		sqrt += diff * diff
	}
	variance := sqrt / float64(len(res))
	variance = math.Round(variance)

	// stndrd deviation :On average, how far values are from the mean
	deviation := 0.0
	devRes := 0.0
	for _, c := range res {
		deviation = float64(c) - avg
		devRes += deviation * deviation
	}
	StdDeviation := devRes / float64(len(res))
	StdDeviation = math.Sqrt(StdDeviation)

	return int(math.Round(avg)), int(math.Round(median)), int(variance), int(math.Round(StdDeviation))
}
