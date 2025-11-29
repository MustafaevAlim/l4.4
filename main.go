package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os/signal"
	"runtime"
	"runtime/debug"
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
			m := &runtime.MemStats{}
			runtime.ReadMemStats(m)
			if m.LastGC != 0 {
				lastGC := time.Unix(0, int64(m.LastGC))
				fmt.Printf("LastGC: %s (%s ago)\n",
					lastGC.Format("15:04:05"),
					time.Since(lastGC).Round(time.Millisecond))
			}
			fmt.Printf("Total size: %.2fMB\n", float64(m.TotalAlloc)/(1024*1024))
			fmt.Printf("Heap size: %.2f MB\n", float64(m.Alloc)/(1024*1024))
			fmt.Printf("Count gc collect: %d\n", m.NumGC)
			fmt.Printf("Count allocs: %d\n", m.Mallocs)
			fmt.Println()
		}
	}
}

func metricsHandler(w http.ResponseWriter, r *http.Request) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Fprintf(w, "# HELP go_memory_alloc_bytes Currently allocated bytes\n")
	fmt.Fprintf(w, "# TYPE go_memory_alloc_bytes gauge\n")
	fmt.Fprintf(w, "go_memory_alloc_bytes %d\n", m.Alloc)

	fmt.Fprintf(w, "# HELP go_memory_total_alloc_bytes Total allocated bytes\n")
	fmt.Fprintf(w, "# TYPE go_memory_total_alloc_bytes counter\n")
	fmt.Fprintf(w, "go_memory_total_alloc_bytes %d\n", m.TotalAlloc)

	fmt.Fprintf(w, "# HELP go_gc_collections_total Total GC runs\n")
	fmt.Fprintf(w, "# TYPE go_gc_collections_total counter\n")
	fmt.Fprintf(w, "go_gc_collections_total %d\n", m.NumGC)

	fmt.Fprintf(w, "# HELP go_memory_mallocs_total Total allocations\n")
	fmt.Fprintf(w, "# TYPE go_memory_mallocs_total counter\n")
	fmt.Fprintf(w, "go_memory_mallocs_total %d\n", m.Mallocs)

	if m.LastGC != 0 {
		lastGC := time.Unix(0, int64(m.LastGC))
		fmt.Fprintf(w, "# HELP go_gc_last_time_seconds Last GC timestamp\n")
		fmt.Fprintf(w, "# TYPE go_gc_last_time_seconds gauge\n")
		fmt.Fprintf(w, "go_gc_last_time_seconds %d\n", lastGC.Unix())
	}

}

func main() {
	debug.SetGCPercent(100)

	http.HandleFunc("/metrics", metricsHandler)
	// debug/pprof - полный профиль

	go func() {
		log.Fatal(http.ListenAndServe(":8080", nil))
	}()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer cancel()

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		Stat(ctx)
	}()

	wg.Add(1)
	// имитация нагрузки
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
				if len(heap) == 20 {
					heap = [][]int64{}
				}

			}
		}
	}()

	wg.Wait()

}
