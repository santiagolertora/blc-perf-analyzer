package seastar

import "strings"

// SubsystemLabel identifies a logical subsystem inside Seastar or ScyllaDB.
type SubsystemLabel string

const (
	SubsystemReactor    SubsystemLabel = "reactor"
	SubsystemIO         SubsystemLabel = "io"
	SubsystemNetworking SubsystemLabel = "networking"
	SubsystemMemory     SubsystemLabel = "memory"
	SubsystemCQL        SubsystemLabel = "cql"
	SubsystemStorage    SubsystemLabel = "storage"
	SubsystemCompaction SubsystemLabel = "compaction"
	SubsystemScheduler  SubsystemLabel = "scheduler"
	SubsystemOther      SubsystemLabel = "other"
)

type rule struct {
	prefix    string
	subsystem SubsystemLabel
}

// classificationRules maps symbol prefixes to subsystems.
// Rules are evaluated in order; the first match wins.
// More-specific prefixes must appear before their parent namespace rules.
var classificationRules = []rule{
	// Compaction must precede generic sstables:: / database:: entries.
	{prefix: "sstables::compaction", subsystem: SubsystemCompaction},
	{prefix: "compaction_manager", subsystem: SubsystemCompaction},
	{prefix: "compaction::", subsystem: SubsystemCompaction},

	// Storage layer.
	{prefix: "sstables::", subsystem: SubsystemStorage},
	{prefix: "memtable::", subsystem: SubsystemStorage},
	{prefix: "database::", subsystem: SubsystemStorage},
	{prefix: "column_family::", subsystem: SubsystemStorage},
	{prefix: "table::", subsystem: SubsystemStorage},
	{prefix: "mutation::", subsystem: SubsystemStorage},

	// CQL / client transport.
	{prefix: "cql_transport::", subsystem: SubsystemCQL},
	{prefix: "cql3::", subsystem: SubsystemCQL},
	{prefix: "transport::", subsystem: SubsystemCQL},
	{prefix: "service::client_state", subsystem: SubsystemCQL},
	{prefix: "service::storage_proxy", subsystem: SubsystemCQL},
	{prefix: "auth::", subsystem: SubsystemCQL},

	// Networking.
	{prefix: "seastar::net::", subsystem: SubsystemNetworking},
	{prefix: "seastar::tls::", subsystem: SubsystemNetworking},
	{prefix: "seastar::rpc::", subsystem: SubsystemNetworking},
	{prefix: "seastar::http::", subsystem: SubsystemNetworking},
	{prefix: "rpc::", subsystem: SubsystemNetworking},

	// I/O engine — specific reactor::* entries before the reactor catch-all.
	{prefix: "seastar::io_queue::", subsystem: SubsystemIO},
	{prefix: "seastar::posix_file", subsystem: SubsystemIO},
	{prefix: "seastar::blockdev::", subsystem: SubsystemIO},
	{prefix: "seastar::reactor::submit_io", subsystem: SubsystemIO},
	{prefix: "seastar::reactor::process_io", subsystem: SubsystemIO},
	{prefix: "io_submit", subsystem: SubsystemIO},
	{prefix: "io_getevents", subsystem: SubsystemIO},

	// Memory allocator.
	{prefix: "seastar::memory::", subsystem: SubsystemMemory},

	// Scheduler / task quota.
	{prefix: "seastar::scheduling_group", subsystem: SubsystemScheduler},
	{prefix: "seastar::reactor::do_run_tasks", subsystem: SubsystemScheduler},

	// Reactor core — generic entries after the specific reactor:: rules above.
	{prefix: "seastar::reactor::", subsystem: SubsystemReactor},
	{prefix: "seastar::future", subsystem: SubsystemReactor},
	{prefix: "seastar::promise", subsystem: SubsystemReactor},
	{prefix: "seastar::continuation", subsystem: SubsystemReactor},
	{prefix: "seastar::thread_impl", subsystem: SubsystemReactor},

	// Recognised Seastar / ScyllaDB namespaces that don't map to a specific
	// subsystem (gossip, migrations, etc.).
	{prefix: "scylla::", subsystem: SubsystemOther},
	{prefix: "seastar::", subsystem: SubsystemOther},
	{prefix: "gms::", subsystem: SubsystemOther},
	{prefix: "service::", subsystem: SubsystemOther},
}

// knownNamespaces is the authoritative list of Seastar / ScyllaDB symbol
// prefixes used by IsSeastarSymbol. It must stay consistent with
// classificationRules.
var knownNamespaces = []string{
	"seastar::", "scylla::", "cql_transport::", "cql3::", "sstables::",
	"memtable::", "database::", "compaction", "column_family::", "service::",
	"gms::", "rpc::", "mutation::", "transport::", "auth::", "table::",
	"io_submit", "io_getevents",
}

// ClassifySymbol returns the subsystem for a demangled C++ symbol.
// The comparison is prefix-based and case-sensitive.
// Returns SubsystemOther for unrecognised symbols.
func ClassifySymbol(symbol string) SubsystemLabel {
	for _, r := range classificationRules {
		if strings.HasPrefix(symbol, r.prefix) {
			return r.subsystem
		}
	}
	return SubsystemOther
}

// IsSeastarSymbol reports whether the symbol belongs to any known Seastar
// or ScyllaDB namespace, regardless of which subsystem it maps to.
func IsSeastarSymbol(symbol string) bool {
	for _, ns := range knownNamespaces {
		if strings.HasPrefix(symbol, ns) {
			return true
		}
	}
	return false
}
