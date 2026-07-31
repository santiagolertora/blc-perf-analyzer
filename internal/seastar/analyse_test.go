package seastar

import (
	"strings"
	"testing"

	"github.com/santiagolertora/blc-perf-analyzer/internal/parser"
)

// sample builds a minimal parser.Sample with the given thread name and top
// stack symbol. Additional symbols can be appended via extraStack.
func sample(command, topSymbol string, extraStack ...string) *parser.Sample {
	frames := []parser.StackFrame{{Symbol: topSymbol, IsUserland: true}}
	for _, sym := range extraStack {
		frames = append(frames, parser.StackFrame{Symbol: sym, IsUserland: true})
	}
	return &parser.Sample{Command: command, Stack: frames}
}

func TestParseShardID(t *testing.T) {
	cases := []struct {
		name string
		want int
	}{
		{"scylla:shard0", 0},
		{"scylla:shard1", 1},
		{"scylla:shard12", 12},
		{"reactor-0", 0},
		{"reactor-3", 3},
		{"reactor-16", 16},
		// non-matching
		{"scylla", -1},
		{"scylladb", -1},
		{"mysqld", -1},
		{"", -1},
		{"shard0", -1},
	}
	for _, tc := range cases {
		got := ParseShardID(tc.name)
		if got != tc.want {
			t.Errorf("ParseShardID(%q) = %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestAnalyse_EmptySamples(t *testing.T) {
	a := Analyse(nil)
	if a.IsSeastar {
		t.Error("expected IsSeastar = false for nil input")
	}
	a = Analyse([]*parser.Sample{})
	if a.IsSeastar {
		t.Error("expected IsSeastar = false for empty slice")
	}
}

func TestAnalyse_NonSeastarSamples(t *testing.T) {
	samples := []*parser.Sample{
		sample("mysqld", "__pthread_mutex_lock"),
		sample("mysqld", "malloc"),
		sample("mysqld", "do_syscall_64"),
		sample("mysqld", "epoll_wait"),
	}
	a := Analyse(samples)
	if a.IsSeastar {
		t.Error("expected IsSeastar = false for MySQL samples")
	}
}

func TestAnalyse_DetectedByThreadName(t *testing.T) {
	// Only two samples, both from scylla:shard0 with non-Seastar leaf symbols.
	// Detection must succeed via thread name alone.
	samples := []*parser.Sample{
		sample("scylla:shard0", "epoll_wait"),
		sample("scylla:shard0", "malloc"),
	}
	a := Analyse(samples)
	if !a.IsSeastar {
		t.Error("expected IsSeastar = true when thread names follow scylla:shardN pattern")
	}
}

func TestAnalyse_DetectedBySymbolThreshold(t *testing.T) {
	// 4 out of 100 samples (4%) contain a Seastar symbol — above the 3% threshold.
	samples := make([]*parser.Sample, 100)
	for i := range samples {
		samples[i] = sample("app", "__pthread_mutex_lock")
	}
	for i := 0; i < 4; i++ {
		samples[i] = sample("app", "seastar::reactor::run")
	}
	a := Analyse(samples)
	if !a.IsSeastar {
		t.Error("expected IsSeastar = true with 4% Seastar symbols")
	}
}

func TestAnalyse_BelowDetectionThreshold(t *testing.T) {
	// Only 1 out of 100 samples contains a Seastar symbol — below 3%.
	samples := make([]*parser.Sample, 100)
	for i := range samples {
		samples[i] = sample("app", "__pthread_mutex_lock")
	}
	samples[0] = sample("app", "seastar::reactor::run")
	a := Analyse(samples)
	if a.IsSeastar {
		t.Error("expected IsSeastar = false when Seastar symbols are below detection threshold")
	}
}

func TestAnalyse_SubsystemBreakdown(t *testing.T) {
	// 40 reactor, 30 cql, 20 compaction, 10 io — all from scylla:shard0 so
	// detection is certain.
	const (
		nReactor    = 40
		nCQL        = 30
		nCompaction = 20
		nIO         = 10
	)
	var samples []*parser.Sample
	for i := 0; i < nReactor; i++ {
		samples = append(samples, sample("scylla:shard0", "seastar::reactor::run"))
	}
	for i := 0; i < nCQL; i++ {
		samples = append(samples, sample("scylla:shard0", "cql3::query_processor::execute_direct"))
	}
	for i := 0; i < nCompaction; i++ {
		samples = append(samples, sample("scylla:shard0", "sstables::compaction_manager::task_executor"))
	}
	for i := 0; i < nIO; i++ {
		samples = append(samples, sample("scylla:shard0", "seastar::io_queue::queue_request"))
	}

	total := len(samples)
	a := Analyse(samples)

	if !a.IsSeastar {
		t.Fatal("expected IsSeastar = true")
	}

	byLabel := make(map[SubsystemLabel]SubsystemBreakdown)
	for _, sb := range a.Subsystems {
		byLabel[sb.Label] = sb
	}

	assertBreakdown := func(label SubsystemLabel, wantSamples int) {
		t.Helper()
		sb, ok := byLabel[label]
		if !ok {
			t.Errorf("subsystem %q missing from breakdown", label)
			return
		}
		if sb.Samples != wantSamples {
			t.Errorf("subsystem %q samples = %d, want %d", label, sb.Samples, wantSamples)
		}
		wantPct := pct(wantSamples, total)
		if sb.Percentage != wantPct {
			t.Errorf("subsystem %q percentage = %.2f, want %.2f", label, sb.Percentage, wantPct)
		}
	}

	assertBreakdown(SubsystemReactor, nReactor)
	assertBreakdown(SubsystemCQL, nCQL)
	assertBreakdown(SubsystemCompaction, nCompaction)
	assertBreakdown(SubsystemIO, nIO)

	// Breakdown must be ordered highest to lowest.
	for i := 1; i < len(a.Subsystems); i++ {
		if a.Subsystems[i].Samples > a.Subsystems[i-1].Samples {
			t.Errorf("subsystems not sorted at index %d", i)
		}
	}
}

func TestAnalyse_ShardBalance(t *testing.T) {
	// Four shards with equal sample counts — no imbalance expected.
	shards := []string{"scylla:shard0", "scylla:shard1", "scylla:shard2", "scylla:shard3"}
	var samples []*parser.Sample
	for _, shard := range shards {
		for i := 0; i < 25; i++ {
			samples = append(samples, sample(shard, "seastar::reactor::run"))
		}
	}

	a := Analyse(samples)
	if a.ShardImbalanceRisk {
		t.Errorf("unexpected imbalance flag (ratio = %.2f)", a.ImbalanceRatio)
	}
	if a.ImbalanceRatio < 1.0 || a.ImbalanceRatio >= shardImbalanceRatioThreshold {
		t.Errorf("imbalance ratio = %.2f, expected in [1, %.1f)", a.ImbalanceRatio, shardImbalanceRatioThreshold)
	}
}

func TestAnalyse_ShardImbalance(t *testing.T) {
	// shard0 has 3× more samples than shard1 — ratio exceeds threshold.
	var samples []*parser.Sample
	for i := 0; i < 90; i++ {
		samples = append(samples, sample("scylla:shard0", "seastar::reactor::run"))
	}
	for i := 0; i < 30; i++ {
		samples = append(samples, sample("scylla:shard1", "seastar::reactor::run"))
	}

	a := Analyse(samples)
	if !a.ShardImbalanceRisk {
		t.Errorf("expected imbalance flag (ratio = %.2f)", a.ImbalanceRatio)
	}
	if a.ImbalanceRatio < shardImbalanceRatioThreshold {
		t.Errorf("imbalance ratio = %.2f, want >= %.1f", a.ImbalanceRatio, shardImbalanceRatioThreshold)
	}

	warnFound := false
	for _, w := range a.Warnings {
		if strings.Contains(w, "shard CPU imbalance") {
			warnFound = true
		}
	}
	if !warnFound {
		t.Error("expected shard imbalance warning in Warnings")
	}
}

func TestAnalyse_ShardDistributionOrder(t *testing.T) {
	// Shards registered in reverse order — result must be ordered by ShardID.
	var samples []*parser.Sample
	for _, shard := range []string{"scylla:shard3", "scylla:shard1", "scylla:shard0", "scylla:shard2"} {
		samples = append(samples, sample(shard, "seastar::reactor::run"))
	}
	a := Analyse(samples)
	for i := 1; i < len(a.Shards); i++ {
		if a.Shards[i].ShardID < a.Shards[i-1].ShardID {
			t.Errorf("shard distribution not sorted by ID at index %d", i)
		}
	}
}

func TestAnalyse_SingleShard(t *testing.T) {
	// Only one shard — no imbalance ratio can be computed.
	var samples []*parser.Sample
	for i := 0; i < 50; i++ {
		samples = append(samples, sample("scylla:shard0", "seastar::reactor::run"))
	}
	a := Analyse(samples)
	if a.ShardImbalanceRisk {
		t.Error("unexpected imbalance flag for single shard")
	}
	if a.ImbalanceRatio != 0 {
		t.Errorf("expected ImbalanceRatio = 0 for single shard, got %.2f", a.ImbalanceRatio)
	}
}

func TestAnalyse_ReactorStallRisk(t *testing.T) {
	// 40% of Seastar samples in the IO subsystem — above the 35% threshold.
	var samples []*parser.Sample
	for i := 0; i < 40; i++ {
		samples = append(samples, sample("scylla:shard0", "seastar::io_queue::queue_request"))
	}
	for i := 0; i < 60; i++ {
		samples = append(samples, sample("scylla:shard0", "seastar::reactor::run"))
	}

	a := Analyse(samples)
	if !a.Reactor.StallRisk {
		t.Errorf("expected StallRisk = true (IO = %.1f%%)", a.Reactor.IOPercent)
	}
	if a.Reactor.IOPercent < ioStallRiskThresholdPct {
		t.Errorf("IOPercent = %.1f, want >= %.1f", a.Reactor.IOPercent, ioStallRiskThresholdPct)
	}

	warnFound := false
	for _, w := range a.Warnings {
		if strings.Contains(w, "reactor stall risk") {
			warnFound = true
		}
	}
	if !warnFound {
		t.Error("expected stall risk warning in Warnings")
	}
}

func TestAnalyse_NoReactorStallRisk(t *testing.T) {
	// 20% IO — below the threshold.
	var samples []*parser.Sample
	for i := 0; i < 20; i++ {
		samples = append(samples, sample("scylla:shard0", "seastar::io_queue::queue_request"))
	}
	for i := 0; i < 80; i++ {
		samples = append(samples, sample("scylla:shard0", "seastar::reactor::run"))
	}
	a := Analyse(samples)
	if a.Reactor.StallRisk {
		t.Errorf("unexpected StallRisk with IO = %.1f%%", a.Reactor.IOPercent)
	}
}

func TestAnalyse_CompactionWarning(t *testing.T) {
	// 30% compaction samples — above the 25% threshold.
	var samples []*parser.Sample
	for i := 0; i < 30; i++ {
		samples = append(samples, sample("scylla:shard0", "sstables::compaction_manager::task_executor"))
	}
	for i := 0; i < 70; i++ {
		samples = append(samples, sample("scylla:shard0", "cql3::query_processor::execute_direct"))
	}

	a := Analyse(samples)
	warnFound := false
	for _, w := range a.Warnings {
		if strings.Contains(w, "compaction consuming") {
			warnFound = true
		}
	}
	if !warnFound {
		t.Error("expected compaction warning in Warnings")
	}
}

func TestAnalyse_NoCompactionWarning(t *testing.T) {
	// 10% compaction — below the threshold.
	var samples []*parser.Sample
	for i := 0; i < 10; i++ {
		samples = append(samples, sample("scylla:shard0", "sstables::compaction_manager::task_executor"))
	}
	for i := 0; i < 90; i++ {
		samples = append(samples, sample("scylla:shard0", "cql3::query_processor::execute_direct"))
	}
	a := Analyse(samples)
	for _, w := range a.Warnings {
		if strings.Contains(w, "compaction consuming") {
			t.Errorf("unexpected compaction warning: %q", w)
		}
	}
}

func TestAnalyse_ReactorFormatThreadNames(t *testing.T) {
	// Seastar default thread naming ("reactor-N") also triggers detection.
	samples := []*parser.Sample{
		sample("reactor-0", "epoll_wait"),
		sample("reactor-1", "epoll_wait"),
	}
	a := Analyse(samples)
	if !a.IsSeastar {
		t.Error("expected IsSeastar = true for reactor-N thread names")
	}
	if len(a.Shards) != 2 {
		t.Errorf("expected 2 shards, got %d", len(a.Shards))
	}
}

func TestAnalyse_MixedStackDepth(t *testing.T) {
	// Samples with a kernel leaf frame and a Seastar frame deeper in the stack.
	// The analyser must scan past the kernel frame to find the Seastar context.
	s := sample("scylla:shard0", "do_syscall_64",
		"io_submit",
		"seastar::reactor::submit_io_desc",
		"seastar::io_queue::queue_request",
	)
	a := Analyse([]*parser.Sample{s})
	if !a.IsSeastar {
		t.Fatal("expected IsSeastar = true")
	}

	byLabel := make(map[SubsystemLabel]SubsystemBreakdown)
	for _, sb := range a.Subsystems {
		byLabel[sb.Label] = sb
	}

	// io_submit is the first Seastar symbol in the stack scan
	if _, ok := byLabel[SubsystemIO]; !ok {
		t.Error("expected IO subsystem attributed for stack with io_submit")
	}
}
