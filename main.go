package main

import (
	"context"
	"fmt"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"
)

var heap [][]int64

func Stat(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			stat := &runtime.MemStats{}
			runtime.ReadMemStats(stat)
			if stat.LastGC != 0 {
				lastGC := time.Unix(0, int64(stat.LastGC))
				fmt.Printf("LastGC: %s (%s ago)\n",
					lastGC.Format("15:04:05"),
					time.Since(lastGC).Round(time.Millisecond))
			}
			fmt.Printf("Total size: %.2fMB\n", float64(stat.TotalAlloc)/(1024*1024))
			fmt.Printf("Heap size: %.2f MB\n", float64(stat.Alloc)/(1024*1024))
			fmt.Printf("Count gc collect: %d\n", stat.NumGC)
			fmt.Printf("Count allocs: %d\n", stat.Mallocs)
			fmt.Println()
		}
	}
}

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		Stat(ctx)
	}()

	wg.Add(1)
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				data := make([]int64, 1<<22)
				heap = append(heap, data)

			}
		}
	}()

	wg.Wait()

}
