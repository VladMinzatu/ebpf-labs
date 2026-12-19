/* SPDX-License-Identifier: GPL-2.0 */
/*
 * Picks the vmlinux.h for the architecture being compiled. bpf2go defines
 * __TARGET_ARCH_<arch> for arch-specific targets (-target amd64/arm64).
 *
 * The per-arch headers are dumped from a running kernel's BTF with
 * `make vmlinux` and committed. Thanks to CO-RE they don't have to match the
 * kernel the program eventually runs on: field offsets are fixed up at load
 * time. They do have to match the architecture (e.g. struct pt_regs).
 */
#ifndef __BPFSCOPE_VMLINUX_H__
#define __BPFSCOPE_VMLINUX_H__

/* The BTF dump contains empty anonymous structs, which -Wall flags. */
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wmissing-declarations"

#if defined(__TARGET_ARCH_x86)
#include "vmlinux/x86/vmlinux.h"
#elif defined(__TARGET_ARCH_arm64)
#include "vmlinux/arm64/vmlinux.h"
#else
#error "unsupported target architecture"
#endif

#pragma clang diagnostic pop

#endif /* __BPFSCOPE_VMLINUX_H__ */
