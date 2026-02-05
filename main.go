package main

import (
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"sort"
	"strconv"
)

// max and min might stay string
type Values struct {
	max   float64
	min   float64
	sum   float64
	count int64
}

type Arr struct {
	name   string
	values Values
}

func main() {
	cities := make(map[string]Values)
	// file, err := os.Open("../weather_stations.csv")
	file, err := os.Open("../a.csv")

	if err != nil {
		log.Fatal("Cannot open file.")
	}

	stat, err := file.Stat()

	if err != nil {
		log.Fatal("Cannot read statistics of file.")
	}

	var length_in_bytes = stat.Size()
	fmt.Println(length_in_bytes)

	if err != nil {
		log.Fatal("Cannot open file")
	}

	var batch_size int64 = 20
	var batch_count int64 = -1
	data := make([]byte, batch_size)
	for {
		batch_count += 1

		bytes_read, err := file.Read(data)

		fmt.Println("bytes read:", bytes_read, string(data), ".")

		if err == io.EOF {
			fmt.Println("Done reading")
			break
		} else if err != nil && err != io.EOF {
			log.Fatal("Cannot read from file", bytes_read)
		}

		var walk_back int64 = 0

		if int64(bytes_read) == batch_size {
			for ; data[int64(bytes_read)-1-walk_back] != '\n'; walk_back++ {
				fmt.Println("checking char", data[int64(bytes_read)-1-walk_back])
			}
		}

		if walk_back > 0 {
			fmt.Println("walk back ", walk_back)

			file.Seek(-1*walk_back, 1)
		}

		var i int64 = 0
		var name_start int64 = 0
		var name_end int64 = 0
		for i < int64(bytes_read)-walk_back {
			current_char := data[i]
			if current_char == ';' {
				name_end = i

				var name_s = string(data[name_start:name_end])
				fmt.Println("assembled name:", name_s, "....", i)
				var measurement = 0.0

				// Get measurement
				i += 1
				for i < int64(bytes_read)-walk_back {
					if data[i] == '\n' {
						var measurement_string = string(data[name_end+1 : i])
						measurement, err = strconv.ParseFloat(measurement_string, 32)

						if err != nil {
							log.Fatal("Cannot convert", err)
						}

						name_start = i + 1
						name_end = name_start
						break
					} else if i == int64(bytes_read)-1 {
						var measurement_string = string(data[name_end+1 : i+1])
						measurement, err = strconv.ParseFloat(measurement_string, 32)

						if err != nil {
							log.Fatal("Cannot convert", err)
						}

						name_start = i + 1
						name_end = name_start
						break
					} else {
						// Need to read some bytes
					}

					i += 1
				}

				fmt.Println("get name", name_s, "<<")
				_, exist := cities[name_s]

				if !exist {
					cities[name_s] = Values{measurement, measurement, measurement, 1}
				} else {
					old_values := cities[name_s]
					new_min := old_values.min
					new_max := old_values.max
					new_sum := old_values.sum + measurement
					new_count := old_values.count + 1

					if old_values.max < measurement {
						new_max = measurement
					}

					if old_values.min > measurement {
						new_min = measurement
					}

					new_values := Values{new_max, new_min, new_sum, new_count}
					cities[name_s] = new_values
				}

			} else {
				i += 1
			}

		}

	}

	fmt.Println("done")

	var arr []Arr
	for k, v := range cities {
		arr = append(arr, Arr{k,
			Values{
				math.Trunc(v.min*10) / 10,
				math.Ceil(v.sum/float64(v.count)*10) / 10,
				math.Ceil(v.max*10) / 10,
				0}})
	}

	sort.Slice(arr, func(i, j int) bool {
		return arr[i].name < arr[j].name
	})

	for item := range arr {
		fmt.Println(arr[item])

	}

}
