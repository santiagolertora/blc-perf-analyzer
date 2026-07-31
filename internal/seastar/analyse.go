package seastar

import (
	"fmt"
	"sort"
	"strings"

	"github.com/santiagolertora/blc-perf-analyzer/internal/parser"
)

const (
	// Minimum fraction of samples containing a Seastar/ScyllaDB symbol for
	// the workload to be classified as Seastar-based.
	seastarDetectionThreshold = 0.03

	// Busiest/quietest shard sample ratio that triggers the imbalance warning.
	shardImbalanceRatioThreshold = 2.0

	// Compaction percentage (of all samples) that triggers a contention warning.
	compactionWarningThresholdPct = 25.0

	// IO subsystem percentage (of all Seastar samples) that flags stall risk.
	ioStallRiskThresholdPct = 35.0
)

// SubsystemBreakdown holds CPU attribution for a single Seastar subsystem.
type SubsystemBreakdown struct {
	Label      SubsystemLabel
	Samples    int
	Percentage float64
}

// ShardDistribution holds CPU sample counts for a single Seastar shard.
type ShardDistribution struct {
	ShardID    int
	Samples    int
	Percentage float64
}

// ReactorHealth summarises how the Seastar reactor is spending its time.
type ReactorHealth struct {
	// IOPercent is the fraction of Seastar-attributed samples in the IO subsystem.
	IOPercent float64
	// StallRisk is set when IO dominates Seastar time beyond the threshold,
	// suggesting the reactor may be blocked waiting for disk or network I/O.
	StallRisk bool
}

// Analysis is the result of inspecting perf samples for Seastar / ScyllaDB
// patterns. When IsSeastar is false all other fields hold zero values.
type Analysis struct {
	IsSeastar bool
	// Subsystems lists CPU attribution per Seastar/ScyllaDB subsystem,
	// ordered from highest to lowest sample count.
	Subsystems []SubsystemBreakdown
	// Shards lists per-shard CPU sample counts, ordered by shard ID.
	// Only populated when thread names follow ScyllaDB/Seastar naming conventions.
	Shards             []ShardDistribution
	ShardImbalanceRisk bool
	// ImbalanceRatio is max-shard-samples / min-shard-samples.
	// Zero when fewer than two shards are present.
	ImbalanceRatio float64
	Reactor        ReactorHealth
	Warnings       []string
}

// Analyse inspects a set of perf samples for Seastar / ScyllaDB patterns.
// Returns a zero-value Analysis with IsSeastar = false when the samples do
// not originate from a Seastar-based process.
func Analyse(samples []*parser.Sample) Analysis {
	if len(samples) == 0 {
		return Analysis{}
	}
	if !isSeastarWorkload(samples) {
		return Analysis{}
	}

	subsystemCounts := countSubsystems(samples)
	shardCounts := countShards(samples)

	seastarTotal := 0
	for _, n := range subsystemCounts {
		seastarTotal += n
	}

	subsystems := buildBreakdown(subsystemCounts, len(samples))
	reactor := buildReactorHealth(subsystemCounts, seastarTotal)
	shards, imbalanced, ratio := buildShardAnalysis(shardCounts, len(samples))
	warnings := collectWarnings(subsystemCounts, len(samples), imbalanced, ratio, reactor)

	return Analysis{
		IsSeastar:          true,
		Subsystems:         subsystems,
		Shards:             shards,
		ShardImbalanceRisk: imbalanced,
		ImbalanceRatio:     ratio,
		Reactor:            reactor,
		Warnings:           warnings,
	}
}

// ParseShardID extracts the numeric shard identifier from a Seastar/ScyllaDB
// thread name. Returns -1 when the name does not match a known pattern.
//
// Recognised formats:
//
//	"scylla:shardN"  — ScyllaDB default
//	"reactor-N"      — Seastar default
func ParseShardID(name string) int {
	if after, ok := strings.CutPrefix(name, "scylla:shard"); ok {
		var id int
		if _, err := fmt.Sscanf(after, "%d", &id); err == nil {
			return id
		}
	}
	if after, ok := strings.CutPrefix(name, "reactor-"); ok {
		var id int
		if _, err := fmt.Sscanf(after, "%d", &id); err == nil {
			return id
		}
	}
	return -1
}

// isSeastarWorkload returns true when the sample set shows enough evidence of
// a Seastar/ScyllaDB process, either by thread naming or by symbol presence.
func isSeastarWorkload(samples []*parser.Sample) bool {
	for _, s := range samples {
		if ParseShardID(s.Command) >= 0 || s.Command == "scylla" || s.Command == "scylladb" {
			return true
		}
	}
	matched := 0
	for _, s := range samples {
		for _, frame := range s.Stack {
			if IsSeastarSymbol(frame.Symbol) {
				matched++
				break
			}
		}
	}
	return float64(matched)/float64(len(samples)) >= seastarDetectionThreshold
}

// countSubsystems attributes each sample to the first Seastar/ScyllaDB
// subsystem found when scanning the call stack from leaf to root.
func countSubsystems(samples []*parser.Sample) map[SubsystemLabel]int {
	counts := make(map[SubsystemLabel]int)
	for _, s := range samples {
		for _, frame := range s.Stack {
			if !IsSeastarSymbol(frame.Symbol) {
				continue
			}
			counts[ClassifySymbol(frame.Symbol)]++
			break
		}
	}
	return counts
}

// countShards tallies samples per shard ID derived from thread names.
// Samples whose thread name does not follow a recognised shard pattern are
// excluded from the count.
func countShards(samples []*parser.Sample) map[int]int {
	counts := make(map[int]int)
	for _, s := range samples {
		if id := ParseShardID(s.Command); id >= 0 {
			counts[id]++
		}
	}
	return counts
}

func buildBreakdown(counts map[SubsystemLabel]int, total int) []SubsystemBreakdown {
	result := make([]SubsystemBreakdown, 0, len(counts))
	for label, n := range counts {
		result = append(result, SubsystemBreakdown{
			Label:      label,
			Samples:    n,
			Percentage: pct(n, total),
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Samples > result[j].Samples
	})
	return result
}

func buildReactorHealth(counts map[SubsystemLabel]int, seastarTotal int) ReactorHealth {
	ioPercent := pct(counts[SubsystemIO], seastarTotal)
	return ReactorHealth{
		IOPercent: ioPercent,
		StallRisk: ioPercent >= ioStallRiskThresholdPct,
	}
}

func buildShardAnalysis(shards map[int]int, total int) ([]ShardDistribution, bool, float64) {
	dist := make([]ShardDistribution, 0, len(shards))
	for id, n := range shards {
		dist = append(dist, ShardDistribution{
			ShardID:    id,
			Samples:    n,
			Percentage: pct(n, total),
		})
	}
	sort.Slice(dist, func(i, j int) bool { return dist[i].ShardID < dist[j].ShardID })

	if len(shards) < 2 {
		return dist, false, 0
	}

	maxN, minN := 0, int(^uint(0)>>1)
	for _, n := range shards {
		if n > maxN {
			maxN = n
		}
		if n < minN {
			minN = n
		}
	}

	ratio := 0.0
	if minN > 0 {
		ratio = float64(maxN) / float64(minN)
	}
	return dist, ratio >= shardImbalanceRatioThreshold, ratio
}

func collectWarnings(
	counts map[SubsystemLabel]int,
	total int,
	shardImbalance bool,
	imbalanceRatio float64,
	reactor ReactorHealth,
) []string {
	var warnings []string

	if cp := pct(counts[SubsystemCompaction], total); cp >= compactionWarningThresholdPct {
		warnings = append(warnings, fmt.Sprintf(
			"compaction consuming %.1f%% of CPU; foreground query latency may be affected",
			cp,
		))
	}

	if reactor.StallRisk {
		warnings = append(warnings, fmt.Sprintf(
			"IO subsystem at %.1f%% of Seastar samples; elevated reactor stall risk",
			reactor.IOPercent,
		))
	}

	if shardImbalance {
		warnings = append(warnings, fmt.Sprintf(
			"shard CPU imbalance detected (%.1fx ratio); review token distribution or compaction scheduling",
			imbalanceRatio,
		))
	}

	return warnings
}

func pct(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) / float64(total) * 100
}
