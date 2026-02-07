package compare

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type RunData struct {
	Directory     string
	ProcessName   string
	PID           int
	Duration      int
	TotalSamples  int
	UserlandPct   float64
	KernelPct     float64
	UnknownPct    float64
	TopFunctions  []FunctionStat
	ThreadCount   int
}

type FunctionStat struct {
	Name       string
	Samples    int
	Percentage float64
}

type Comparison struct {
	Before      *RunData
	After       *RunData
	SamplesDiff int
	SamplesPct  float64
	UserlandDiff float64
	KernelDiff   float64
	FunctionChanges []FunctionChange
	NewFunctions    []FunctionStat
	RemovedFunctions []FunctionStat
}

type FunctionChange struct {
	Name          string
	BeforePct     float64
	AfterPct      float64
	PercentChange float64
	Status        ChangeStatus
}

type ChangeStatus string

const (
	StatusImproved  ChangeStatus = "IMPROVED"
	StatusRegressed ChangeStatus = "REGRESSED"
	StatusNeutral   ChangeStatus = "NEUTRAL"
)

func LoadRun(dir string) (*RunData, error) {
	summaryPath := filepath.Join(dir, "summary.json")
	
	data, err := os.ReadFile(summaryPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read summary.json: %w", err)
	}

	var summary struct {
		Process      string  `json:"process"`
		PID          int     `json:"pid"`
		Duration     int     `json:"duration"`
		TotalSamples int     `json:"total_samples"`
		UserlandPct  float64 `json:"userland_pct"`
		KernelPct    float64 `json:"kernel_pct"`
		UnknownPct   float64 `json:"unknown_pct"`
		TopFunctions []struct {
			Name       string  `json:"name"`
			Samples    int     `json:"samples"`
			Percentage float64 `json:"percentage"`
		} `json:"top_functions"`
		ThreadCount int `json:"thread_count"`
	}

	if err := json.Unmarshal(data, &summary); err != nil {
		return nil, fmt.Errorf("failed to parse summary.json: %w", err)
	}

	run := &RunData{
		Directory:    dir,
		ProcessName:  summary.Process,
		PID:          summary.PID,
		Duration:     summary.Duration,
		TotalSamples: summary.TotalSamples,
		UserlandPct:  summary.UserlandPct,
		KernelPct:    summary.KernelPct,
		UnknownPct:   summary.UnknownPct,
		ThreadCount:  summary.ThreadCount,
		TopFunctions: make([]FunctionStat, len(summary.TopFunctions)),
	}

	for i, f := range summary.TopFunctions {
		run.TopFunctions[i] = FunctionStat{
			Name:       f.Name,
			Samples:    f.Samples,
			Percentage: f.Percentage,
		}
	}

	return run, nil
}

func CompareRuns(before, after *RunData) *Comparison {
	comp := &Comparison{
		Before:       before,
		After:        after,
		SamplesDiff:  after.TotalSamples - before.TotalSamples,
		UserlandDiff: after.UserlandPct - before.UserlandPct,
		KernelDiff:   after.KernelPct - before.KernelPct,
	}

	if before.TotalSamples > 0 {
		comp.SamplesPct = (float64(comp.SamplesDiff) / float64(before.TotalSamples)) * 100.0
	}

	beforeFuncs := make(map[string]FunctionStat)
	for _, f := range before.TopFunctions {
		beforeFuncs[f.Name] = f
	}

	afterFuncs := make(map[string]FunctionStat)
	for _, f := range after.TopFunctions {
		afterFuncs[f.Name] = f
	}

	for name, afterFunc := range afterFuncs {
		beforeFunc, existedBefore := beforeFuncs[name]
		
		if !existedBefore {
			comp.NewFunctions = append(comp.NewFunctions, afterFunc)
		} else {
			change := FunctionChange{
				Name:      name,
				BeforePct: beforeFunc.Percentage,
				AfterPct:  afterFunc.Percentage,
			}

			if beforeFunc.Percentage > 0 {
				change.PercentChange = ((afterFunc.Percentage - beforeFunc.Percentage) / beforeFunc.Percentage) * 100.0
			}

			if change.PercentChange < -5.0 {
				change.Status = StatusImproved
			} else if change.PercentChange > 5.0 {
				change.Status = StatusRegressed
			} else {
				change.Status = StatusNeutral
			}

			comp.FunctionChanges = append(comp.FunctionChanges, change)
		}
	}

	for name, beforeFunc := range beforeFuncs {
		if _, existsAfter := afterFuncs[name]; !existsAfter {
			comp.RemovedFunctions = append(comp.RemovedFunctions, beforeFunc)
		}
	}

	sort.Slice(comp.FunctionChanges, func(i, j int) bool {
		return comp.FunctionChanges[i].BeforePct > comp.FunctionChanges[j].BeforePct
	})

	sort.Slice(comp.NewFunctions, func(i, j int) bool {
		return comp.NewFunctions[i].Percentage > comp.NewFunctions[j].Percentage
	})

	sort.Slice(comp.RemovedFunctions, func(i, j int) bool {
		return comp.RemovedFunctions[i].Percentage > comp.RemovedFunctions[j].Percentage
	})

	return comp
}
