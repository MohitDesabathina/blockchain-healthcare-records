package main

import (
	"encoding/json"
	"example.local/records/internal/ledger"
	"example.local/records/internal/policy"
	"fmt"
	"os"
	"runtime"
	"sort"
	"time"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func main() {
	dir, e := os.MkdirTemp(".runtime", "bench-")
	check(e)
	l, e := ledger.Open(dir+"/store", 1000)
	check(e)
	defer l.Close()
	samples := map[string][]int64{}
	for i := 0; i < 1000; i++ {
		id := fmt.Sprintf("obs-%04d", i+1)
		owner := []string{"patient-a", "patient-b"}[i%2]
		c := policy.Command{ID: id, Doctor: "doctor-a", Token: "grant-" + id, Op: "grant", Until: time.Now().Unix() + 3600}
		t := time.Now()
		_, _, e := l.Do(owner, c)
		check(e)
		samples["grant"] = append(samples["grant"], time.Since(t).Microseconds())
		c = policy.Command{ID: id, Token: "read-" + id, Op: "read"}
		t = time.Now()
		_, data, e := l.Do("doctor-a", c)
		check(e)
		if len(data) == 0 {
			panic("read")
		}
		samples["read"] = append(samples["read"], time.Since(t).Microseconds())
	}
	for i := 0; i < 200; i++ {
		t := time.Now()
		for j := 0; j < 25; j++ {
			h, e := l.History("patient-a")
			check(e)
			if len(h) != 100 {
				panic("history")
			}
		}
		samples["historyMean25"] = append(samples["historyMean25"], time.Since(t).Microseconds()/25)
	}
	raw, e := json.Marshal(map[string]any{"samples_us": samples, "cpu": os.Getenv("PROCESSOR_IDENTIFIER"), "cores": runtime.NumCPU(), "os": runtime.GOOS, "go": runtime.Version()})
	check(e)
	check(os.WriteFile(dir+"/raw.json", raw, 0600))
	fmt.Println(dir)
	for k, s := range samples {
		sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
		n := len(s)
		fmt.Println(k, n, s[n/2-1], s[n*95/100-1], s[n*99/100-1])
	}
}
