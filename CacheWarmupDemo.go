package main

import (
	"fmt"
	"runtime"
	"time"
)

// Same tiny "cache record"
type CacheRecord struct {
	ID        int32
	Timestamp int64
	Active    bool
}

func main() {
	var m1, m2 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m1)

	const N = 5_000_000
	cache := make(map[int32]CacheRecord, N)

	for i := int32(0); i < N; i++ {
		cache[i] = CacheRecord{
			ID:        i,
			Timestamp: time.Now().UnixNano(),
			Active:    i%2 == 0,
		}
	}

	runtime.GC()
	runtime.ReadMemStats(&m2)

	used := m2.HeapAlloc - m1.HeapAlloc
	fmt.Printf("Records cached: %d\n", N)
	fmt.Printf("Heap used: %d MB\n", used/1024/1024)
	fmt.Printf("Bytes per record (approx): %d\n", used/N)

	_ = cache // keep alive so it's not optimized away
}
