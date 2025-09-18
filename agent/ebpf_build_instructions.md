# How to build the BPF object and generate Go bindings (bpf2go)

Prereqs (Linux):
- clang, llvm, llc
- make, gcc
- libelf-dev / elfutils (for your distro)
- bpftool (optional, helpful)
- Go 1.20+
- install bpf2go (part of github.com/cilium/ebpf)

Install tools (Debian/Ubuntu example):
```bash
sudo apt update
sudo apt install -y clang llvm libbpf-dev build-essential pkg-config git
# install bpftool (from kernel or libbpf-tools package in some distros)
sudo apt install -y linux-headers-$(uname -r) libelf-dev

# Install bpf2go
GO111MODULE=on go install github.com/cilium/ebpf/cmd/bpf2go@latest
# Ensure $GOPATH/bin (or $HOME/go/bin) is in your PATH
export PATH=$PATH:$(go env GOPATH)/bin
