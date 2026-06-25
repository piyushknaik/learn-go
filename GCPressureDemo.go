package main

import (
	"fmt"
	"runtime"
)

func main() {
	var dataHolder [][]byte // holds refs, so nothing gets collected

	for i := 0; i < 100_000; i++ {
		chunk := make([]byte, 1024*1024) // allocate 1MB
		dataHolder = append(dataHolder, chunk)

		if i%500 == 0 {
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			fmt.Printf("Iter %d | Heap in use: %d MB | NumGC: %d\n",
				i, m.HeapInuse/1024/1024, m.NumGC)
		}
	}
}

// var totalChecksum int64 // just to prove work happened, not to retain data

// func main() {
// 	for i := 0; i < 100_000; i++ {
// 		chunk := make([]byte, 1024*1024) // 1MB
// 		process(chunk)                   // used and discarded — eligible for GC right after

// 		if i%500 == 0 {
// 			var m runtime.MemStats
// 			runtime.ReadMemStats(&m)
// 			fmt.Printf("Iter %d | Heap in use: %d MB | NumGC: %d | checksum=%d\n",
// 				i, m.HeapInuse/1024/1024, m.NumGC, totalChecksum)
// 		}
// 	}
// }

// func process(data []byte) {
// 	rand.Read(data) // simulate "loading" data into the buffer

// 	var sum int64
// 	for _, b := range data {
// 		sum += int64(b)
// 	}
// 	totalChecksum += sum // lightweight accumulator, not a reference to the slice
// }
