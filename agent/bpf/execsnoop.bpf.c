// agent/bpf/execsnoop.bpf.c
// Simple execve tracepoint eBPF program.
// Captures pid, ppid, comm, and filename and emits to perf ring buffer.

#include <vmlinux.h>
#include <bpf/bpf_helpers.h>
#include <bpf/bpf_tracing.h>

char LICENSE[] SEC("license") = "Dual BSD/GPL";

struct exec_event {
    u32 pid;
    u32 ppid;
    char comm[16];
    char filename[256];
};

struct {
    __uint(type, BPF_MAP_TYPE_PERF_EVENT_ARRAY);
    __uint(key_size, sizeof(u32));
    __uint(value_size, sizeof(u32));
} events SEC(".maps");

// tracepoint: syscalls:sys_enter_execve
SEC("tracepoint/syscalls/sys_enter_execve")
int handle_execve(struct trace_event_raw_sys_enter* ctx)
{
    struct exec_event ev = {};
    u64 pid_tgid = bpf_get_current_pid_tgid();
    ev.pid = (u32)(pid_tgid >> 32);
    ev.ppid = bpf_get_current_ppid(); // helper in newer kernels; if not available, leave 0

    bpf_get_current_comm(&ev.comm, sizeof(ev.comm));

    // filename is the 1st arg (args->args[0]) for execve tracepoint
    const char *filename = (const char *)ctx->args[0];
    if (filename) {
        bpf_probe_read_user_str(ev.filename, sizeof(ev.filename), filename);
    }

    // emit to perf buffer
    bpf_perf_event_output(ctx, &events, BPF_F_CURRENT_CPU, &ev, sizeof(ev));
    return 0;
}
