package seastar

import "testing"

func TestClassifySymbol(t *testing.T) {
	cases := []struct {
		symbol string
		want   SubsystemLabel
	}{
		// Reactor
		{"seastar::reactor::run", SubsystemReactor},
		{"seastar::reactor::idle", SubsystemReactor},
		{"seastar::future<int>::get", SubsystemReactor},
		{"seastar::promise<void>::set_value", SubsystemReactor},
		{"seastar::continuation<seastar::future<>>::run", SubsystemReactor},
		{"seastar::thread_impl::switch_in", SubsystemReactor},

		// IO — specific reactor:: entries must beat the reactor catch-all
		{"seastar::reactor::submit_io_desc", SubsystemIO},
		{"seastar::reactor::process_io", SubsystemIO},
		{"seastar::io_queue::queue_request", SubsystemIO},
		{"seastar::posix_file_impl::read_dma", SubsystemIO},
		{"seastar::blockdev::read", SubsystemIO},
		{"io_submit", SubsystemIO},
		{"io_getevents", SubsystemIO},

		// Networking
		{"seastar::net::posix_socket_impl::connect", SubsystemNetworking},
		{"seastar::tls::session::get_status", SubsystemNetworking},
		{"seastar::rpc::server::accept", SubsystemNetworking},
		{"seastar::http::server::handle", SubsystemNetworking},
		{"rpc::client::send", SubsystemNetworking},

		// Memory
		{"seastar::memory::allocate", SubsystemMemory},
		{"seastar::memory::free", SubsystemMemory},
		{"seastar::memory::page_allocator::allocate", SubsystemMemory},

		// Scheduler
		{"seastar::scheduling_group::create_task_queue", SubsystemScheduler},
		{"seastar::reactor::do_run_tasks", SubsystemScheduler},

		// CQL / client transport
		{"cql_transport::server::setup_connection", SubsystemCQL},
		{"cql3::query_processor::execute_direct", SubsystemCQL},
		{"transport::server::accept", SubsystemCQL},
		{"service::client_state::check_user_exists", SubsystemCQL},
		{"service::storage_proxy::query", SubsystemCQL},
		{"auth::authenticator::authenticate", SubsystemCQL},

		// Storage
		{"sstables::sstable::read_row", SubsystemStorage},
		{"memtable::apply", SubsystemStorage},
		{"database::apply", SubsystemStorage},
		{"column_family::query", SubsystemStorage},
		{"table::flush", SubsystemStorage},
		{"mutation::apply", SubsystemStorage},

		// Compaction — must beat sstables:: / database:: rules
		{"sstables::compaction_manager::task_executor", SubsystemCompaction},
		{"compaction_manager::submit_major_compaction", SubsystemCompaction},
		{"compaction::compaction_writer::write", SubsystemCompaction},

		// Generic Seastar/ScyllaDB namespaces without a specific subsystem
		{"scylla::query_result_merger::consume", SubsystemOther},
		{"seastar::sleep_abortable<>", SubsystemOther},
		{"gms::gossiper::do_shadow_round", SubsystemOther},
		{"service::migration_manager::sync_schema", SubsystemOther},

		// Non-Seastar symbols
		{"__pthread_mutex_lock", SubsystemOther},
		{"malloc", SubsystemOther},
		{"do_syscall_64", SubsystemOther},
		{"", SubsystemOther},
	}

	for _, tc := range cases {
		got := ClassifySymbol(tc.symbol)
		if got != tc.want {
			t.Errorf("ClassifySymbol(%q) = %q, want %q", tc.symbol, got, tc.want)
		}
	}
}

// TestClassifySymbol_CompactionBeforeStorage verifies that the compaction rule
// fires before the generic sstables:: storage rule for ambiguous prefixes.
func TestClassifySymbol_CompactionBeforeStorage(t *testing.T) {
	sym := "sstables::compaction_writer::maybe_replace_exhausted_sstables"
	got := ClassifySymbol(sym)
	if got != SubsystemCompaction {
		t.Errorf("expected SubsystemCompaction, got %q", got)
	}
}

// TestClassifySymbol_IOBeforeReactor verifies that specific IO reactor::
// entries are classified as IO rather than the generic reactor subsystem.
func TestClassifySymbol_IOBeforeReactor(t *testing.T) {
	cases := []string{
		"seastar::reactor::submit_io_desc",
		"seastar::reactor::process_io",
	}
	for _, sym := range cases {
		got := ClassifySymbol(sym)
		if got != SubsystemIO {
			t.Errorf("ClassifySymbol(%q) = %q, want SubsystemIO", sym, got)
		}
	}
}

func TestIsSeastarSymbol(t *testing.T) {
	seastarSymbols := []string{
		"seastar::reactor::run",
		"seastar::memory::allocate",
		"scylla::query_result_merger::consume",
		"cql_transport::server::setup",
		"cql3::query_processor::execute",
		"sstables::sstable::read_row",
		"sstables::compaction_manager::submit",
		"memtable::apply",
		"database::apply",
		"compaction_manager::submit",
		"column_family::query",
		"service::storage_proxy::query",
		"gms::gossiper::run",
		"rpc::client::send",
		"mutation::apply",
		"transport::server::accept",
		"auth::authenticator::authenticate",
		"table::flush",
		"io_submit",
		"io_getevents",
	}
	for _, sym := range seastarSymbols {
		if !IsSeastarSymbol(sym) {
			t.Errorf("IsSeastarSymbol(%q) = false, want true", sym)
		}
	}

	nonSeastar := []string{
		"__pthread_mutex_lock",
		"malloc",
		"do_syscall_64",
		"epoll_wait",
		"_start",
		"",
	}
	for _, sym := range nonSeastar {
		if IsSeastarSymbol(sym) {
			t.Errorf("IsSeastarSymbol(%q) = true, want false", sym)
		}
	}
}
