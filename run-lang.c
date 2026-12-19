//go:build none

#define _GNU_SOURCE
#include <asm/unistd.h>
#include <errno.h>
#include <linux/audit.h>
#include <linux/filter.h>
#include <linux/seccomp.h>
#include <linux/vm_sockets.h>
#include <sched.h>
#include <stddef.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mount.h>
#include <sys/prctl.h>
#include <sys/stat.h>
#include <sys/syscall.h>
#include <sys/sysmacros.h>
#include <sys/wait.h>
#include <unistd.h>

#undef prlimit64

// Not defined in alpine yet :-(
#define __NR_open_tree_attr 467
#define __NR_file_getattr   468
#define __NR_file_setattr   469
#define __NR_listns         470

#define NOBODY 65534

#define ALLOW(name) \
    BPF_JUMP(BPF_JMP+BPF_JEQ+BPF_K, __NR_##name, 0, 1), \
    BPF_STMT(BPF_RET+BPF_K, SECCOMP_RET_ALLOW)

#define ALLOW_I386(number) \
    BPF_JUMP(BPF_JMP+BPF_JEQ+BPF_K, number, 0, 1), \
    BPF_STMT(BPF_RET+BPF_K, SECCOMP_RET_ALLOW)
#define I386_SYSCALL_COUNT 24 // Update when adding/removing ALLOW_I386 entries.

// Soft deny, errors rather than killing the process, used for io_uring.
#define DENY(name) \
    BPF_JUMP(BPF_JMP+BPF_JEQ+BPF_K, __NR_##name, 0, 1), \
    BPF_STMT(BPF_RET+BPF_K, SECCOMP_RET_ERRNO | ENOSYS)

#define ERR_AND_EXIT(msg) do { perror(msg); exit(EXIT_FAILURE); } while (0)
#define STR_WITH_LEN(str) str, sizeof(str) - 1

int main(int argc, char *argv[]) {
    bool procfs = false, stdin_fifo = false;
    char *chdir_path = NULL, *stdin_path = NULL;
    char **compile_argv = NULL;

    // Extract our options, which come first.
    int i;
    for (i = 1; i < argc; i++) {
        if (strncmp(argv[i], "--chdir=", 8) == 0) {
            chdir_path = argv[i] + 8;
        }
        else if (strcmp(argv[i], "--compile") == 0) {
            int compile_start = ++i;

            // The first "--" ends the compiler command.
            while (i < argc && strcmp(argv[i], "--") != 0)
                i++;

            if (i == argc) {
                fprintf(stderr, "run-lang: --compile requires a terminating --\n");
                return 2;
            }

            argv[i] = NULL;
            compile_argv = &argv[compile_start];
        }
        else if (strcmp(argv[i], "--procfs") == 0) {
            procfs = true;
        }
        else if (strncmp(argv[i], "--stdin-path=", 13) == 0) {
            stdin_path = argv[i] + 13;
        }
        else if (strcmp(argv[i], "--stdin-fifo") == 0) {
            stdin_fifo = true;
        }
        else {
            break;
        }
    }

    if (i >= argc) {
        fprintf(stderr,
            "usage: %s [--procfs] [--stdin-path=/path] [--stdin-fifo] <program> [args...]\n", argv[0]);
        return 2;
    }

    argv += i;

    if (mount(NULL, "/", NULL, MS_PRIVATE|MS_REC, NULL) < 0)
        ERR_AND_EXIT("mount private");

    // Create a r/o overlay mount of the lang's rootfs at /run_root. Using
    // overlay instead of bind to ensure inodes aren't shared across runs.
    if (mount(NULL, "/run_root", "overlay", 0, "lowerdir=rootfs:/run_root") < 0)
        ERR_AND_EXIT("mount overlay");

    if (syscall(SYS_pivot_root, "/run_root", "/run_root") < 0)
        ERR_AND_EXIT("pivot_root");

    if (chdir("/") < 0)
        ERR_AND_EXIT("chdir");

    if (umount2("/", MNT_DETACH) < 0)
        ERR_AND_EXIT("umount2");

    if (procfs) {
        if (mount("proc", "/proc", "proc", MS_NODEV|MS_NOEXEC|MS_NOSUID, NULL) < 0)
            ERR_AND_EXIT("mount proc");

        // Clobber /proc/{locks,meminfo}. They can be used to inject state.
        if (mount("/dev/null", "/proc/locks", NULL, MS_BIND, NULL) < 0)
            ERR_AND_EXIT("mount /proc/locks");
        if (mount("/dev/null", "/proc/meminfo", NULL, MS_BIND, NULL) < 0)
            ERR_AND_EXIT("mount /proc/meminfo");

        // Clobber /proc/stat. It can be used to inject state. V doesn't like this.
        if (strcmp(argv[0], "/usr/bin/V") != 0)
            if (mount("/dev/null", "/proc/stat", NULL, MS_BIND, NULL) < 0)
                ERR_AND_EXIT("mount /proc/stat");

        // Clobber /proc/sys. It can be used to inject state.
        if (mount("tmpfs", "/proc/sys", "tmpfs", MS_NODEV|MS_NOEXEC|MS_NOSUID|MS_RDONLY, NULL) < 0)
            ERR_AND_EXIT("mount /proc/sys");

        // Allow /proc/self/fd/0 to be read by the lang after we change user.
        if (chown("/proc/self/fd/0", NOBODY, NOBODY) < 0)
            ERR_AND_EXIT("chown /proc/self/fd/0");
    }

    if (mount("tmpfs", "/tmp", "tmpfs", MS_NODEV|MS_NOSUID, NULL) < 0)
        ERR_AND_EXIT("mount tmp");

    if (sethostname(STR_WITH_LEN("code-golf")) < 0)
        ERR_AND_EXIT("sethostname");

    if (setgid(NOBODY) < 0)
        ERR_AND_EXIT("setgid");

    if (setuid(NOBODY) < 0)
        ERR_AND_EXIT("setuid");

// Syscall numbers in comments below are for x86-64.
#if defined(__x86_64__) || defined(__aarch64__)
    // sudo journalctl -f _AUDIT_TYPE_NAME=SECCOMP
    // ... SECCOMP ... syscall=xxx ...
    struct sock_filter filter[] = {
        BPF_STMT(BPF_LD+BPF_W+BPF_ABS, offsetof(struct seccomp_data, arch)),
#if defined(__x86_64__)
        BPF_JUMP(BPF_JMP+BPF_JEQ+BPF_K, AUDIT_ARCH_I386, 3, 0),
        BPF_JUMP(BPF_JMP+BPF_JEQ+BPF_K, AUDIT_ARCH_X86_64, 1, 0),
        BPF_STMT(BPF_RET+BPF_K, SECCOMP_RET_KILL),
        BPF_STMT(BPF_JMP+BPF_JA, I386_SYSCALL_COUNT * 2 + 2),

        BPF_STMT(BPF_LD+BPF_W+BPF_ABS, offsetof(struct seccomp_data, nr)),
        ALLOW_I386(1),   // exit
        ALLOW_I386(3),   // read
        ALLOW_I386(4),   // write
        ALLOW_I386(6),   // close
        ALLOW_I386(19),  // lseek
        ALLOW_I386(20),  // getpid
        ALLOW_I386(45),  // brk
        ALLOW_I386(78),  // gettimeofday
        ALLOW_I386(90),  // mmap
        ALLOW_I386(91),  // munmap
        ALLOW_I386(125), // mprotect
        ALLOW_I386(145), // readv
        ALLOW_I386(146), // writev
        ALLOW_I386(162), // nanosleep
        ALLOW_I386(163), // mremap
        ALLOW_I386(168), // poll
        ALLOW_I386(192), // mmap2
        ALLOW_I386(224), // gettid
        ALLOW_I386(252), // exit_group
        ALLOW_I386(265), // clock_gettime
        ALLOW_I386(308), // pselect6
        ALLOW_I386(309), // ppoll
        ALLOW_I386(355), // getrandom
        ALLOW_I386(403), // clock_gettime64
        BPF_STMT(BPF_RET+BPF_K, SECCOMP_RET_KILL),

        BPF_STMT(BPF_LD+BPF_W+BPF_ABS, offsetof(struct seccomp_data, nr)),

        // FIXME Julia attempts this wildly high syscall :-S
        // SECCOMP auid=x uid=65534 gid=65534 ses=x pid=x comm="julia" exe="/usr/bin/julia" sig=31 arch=c000003e syscall=1008 compat=0 ip=x code=0x0
        #define __NR_julia 1008
        ALLOW(julia),
#else
        BPF_JUMP(BPF_JMP+BPF_JEQ+BPF_K, AUDIT_ARCH_AARCH64, 1, 0),
        BPF_STMT(BPF_RET+BPF_K, SECCOMP_RET_KILL),
        BPF_STMT(BPF_LD+BPF_W+BPF_ABS, offsetof(struct seccomp_data, nr)),
#endif

        // Syscall 424 or higher can be found here:
        // https://github.com/torvalds/linux/blob/master/include/uapi/asm-generic/unistd.h

        /*************\
        | File System |
        \*************/

        // File Operations
        ALLOW(close),             // 3
        ALLOW(close_range),       // 436
        // ALLOW(creat),          // 85 (Replaced by open)
        ALLOW(fallocate),         // 285
        ALLOW(ftruncate),         // 77
        ALLOW(memfd_create),      // 319
        ALLOW(memfd_secret),      // 447
#if defined(__x86_64__)
        ALLOW(mknod),             // 133
#endif
        ALLOW(mknodat),           // 259
        ALLOW(name_to_handle_at), // 303
#if defined(__x86_64__)
        ALLOW(open),              // 2
#endif
        ALLOW(open_by_handle_at), // 304
        ALLOW(openat),            // 257
        ALLOW(openat2),           // 437
#if defined(__x86_64__)
        ALLOW(rename),            // 82
#endif
        ALLOW(renameat),          // 264
        ALLOW(renameat2),         // 316
        ALLOW(truncate),          // 76
        ALLOW(userfaultfd),       // 323

        // Directory Operations
        ALLOW(chdir),             // 80
        // ALLOW(chroot),         // 161
        ALLOW(fchdir),            // 81
        ALLOW(getcwd),            // 79
        ALLOW(getdents64),        // 217
        // ALLOW(getdents),       // 78 (Replaced by getdents64)
        // ALLOW(lookup_dcookie), // 212
#if defined(__x86_64__)
        ALLOW(mkdir),             // 83
#endif
        ALLOW(mkdirat),           // 258
#if defined(__x86_64__)
        ALLOW(rmdir),             // 84
#endif

        // Link Operations
        // ALLOW(link),      // 86
        // ALLOW(linkat),    // 265
#if defined(__x86_64__)
        ALLOW(readlink),     // 89
#endif
        ALLOW(readlinkat),   // 267
#if defined(__x86_64__)
        ALLOW(symlink),      // 88 (Used by Swift)
        ALLOW(unlink),       // 87
#else
        ALLOW(symlinkat),    // arm64 replacement for symlink
#endif
        ALLOW(unlinkat),     // 263

        // Basic File Attributes
#if defined(__x86_64__)
        ALLOW(access),          // 21
        ALLOW(chmod),           // 90
        ALLOW(chown),           // 92
#endif
        ALLOW(faccessat),       // 269
        ALLOW(faccessat2),      // 439
        ALLOW(fchmod),          // 91
        ALLOW(fchmodat),        // 268
        ALLOW(fchmodat2),       // 452
        ALLOW(fchown),          // 93
        ALLOW(fchownat),        // 260
        // ALLOW(file_getattr), // 468
        // ALLOW(file_setattr), // 469
        ALLOW(fstat),           // 5
#if defined(__x86_64__)
        ALLOW(futimesat),       // 261
        ALLOW(lchown),          // 94
        ALLOW(lstat),           // 6
#endif
        ALLOW(newfstatat),      // 262
#if defined(__x86_64__)
        ALLOW(stat),            // 4
#endif
        ALLOW(statx),           // 332
        ALLOW(umask),           // 95
#if defined(__x86_64__)
        ALLOW(utime),           // 132
#endif
        ALLOW(utimensat),       // 280
#if defined(__x86_64__)
        ALLOW(utimes),          // 235
#endif

        // Extended File Attributes
        // ALLOW(fgetxattr),     // 193
        // ALLOW(flistxattr),    // 196
        // ALLOW(fremovexattr),  // 199
        // ALLOW(fsetxattr),     // 190
        // ALLOW(getxattr),      // 191
        // ALLOW(getxattrat),    // 464
        // ALLOW(lgetxattr),     // 192
        ALLOW(listxattr),        // 194
        // ALLOW(listxattrat),   // 465
        // ALLOW(llistxattr),    // 195
        // ALLOW(lremovexattr),  // 198
        // ALLOW(lsetxattr),     // 189
        // ALLOW(removexattr),   // 197
        // ALLOW(removexattrat), // 466
        // ALLOW(setxattr),      // 188
        // ALLOW(setxattrat),    // 463

        // File Descriptor Manipulations
#if defined(__x86_64__)
        ALLOW(dup2),  // 33
#endif
        ALLOW(dup),   // 32
        ALLOW(dup3),  // 292
        ALLOW(fcntl), // 72
        ALLOW(flock), // 73
        ALLOW(ioctl), // 16

        // Read/Write
        ALLOW(copy_file_range), // 326
        ALLOW(lseek),           // 8
        ALLOW(pread64),         // 17
        ALLOW(preadv2),         // 327
        ALLOW(preadv),          // 295
        ALLOW(pwrite64),        // 18
        ALLOW(pwritev2),        // 328
        ALLOW(pwritev),         // 296
        ALLOW(read),            // 0
        ALLOW(readv),           // 19
        // ALLOW(sendfile),     // 40
        ALLOW(write),           // 1
        ALLOW(writev),          // 20

        // Synchronized I/O
        ALLOW(fdatasync),       // 75
        ALLOW(fsync),           // 74
        ALLOW(msync),           // 26
        ALLOW(sync),            // 162
        ALLOW(sync_file_range), // 277
        ALLOW(syncfs),          // 306

        // Asynchronous I/O
        ALLOW(io_pgetevents),     // 333
        ALLOW(io_cancel),         // 210
        ALLOW(io_destroy),        // 207
        ALLOW(io_getevents),      // 208
        ALLOW(io_setup),          // 206
        ALLOW(io_submit),         // 209
        DENY(io_uring_enter),     // 426
        DENY(io_uring_register),  // 427
        DENY(io_uring_setup),     // 425

        // Multiplexed I/O
#if defined(__x86_64__)
        ALLOW(epoll_create),  // 213
#endif
        ALLOW(epoll_create1), // 291
        ALLOW(epoll_ctl),     // 233
        ALLOW(epoll_pwait),   // 281
#if defined(__x86_64__)
        ALLOW(epoll_wait),    // 232
#endif
        ALLOW(epoll_pwait2),  // 441
#if defined(__x86_64__)
        ALLOW(poll),          // 7
#endif
        ALLOW(ppoll),         // 271
        ALLOW(pselect6),      // 270
#if defined(__x86_64__)
        ALLOW(select),        // 23
#endif

        // Monitoring File Events
        // ALLOW(fanotify_init),  // 300
        // ALLOW(fanotify_mark),  // 301
        ALLOW(inotify_add_watch), // 254 (Used by Factor)
        ALLOW(inotify_init1),     // 294 (Used by Factor)
#if defined(__x86_64__)
        ALLOW(inotify_init),      // 253 (Used by Factor)
#endif
        ALLOW(inotify_rm_watch),  // 255 (Used by Factor)

        // Miscellaneous
        ALLOW(fadvise64),    // 221
        ALLOW(getrandom),    // 318
        // ALLOW(readahead), // 187

        /*********\
        | Network |
        \*********/

        // Socket Operations
        // ALLOW(accept),   // 43 (Replaced by accept4)
        ALLOW(accept4),     // 288
        ALLOW(bind),        // 49
        ALLOW(connect),     // 42
        ALLOW(getpeername), // 52
        ALLOW(getsockname), // 51
        ALLOW(getsockopt),  // 55
        ALLOW(listen),      // 50
        ALLOW(setsockopt),  // 54
        ALLOW(shutdown),    // 48

        // socket 41: if domain == AF_VSOCK then kill, else allow.
        BPF_JUMP(BPF_JMP + BPF_JEQ + BPF_K, __NR_socket, 0, 4),
        BPF_STMT(BPF_LD + BPF_W + BPF_ABS, offsetof(struct seccomp_data, args[0])),
        BPF_JUMP(BPF_JMP + BPF_JEQ + BPF_K, AF_VSOCK, 0, 1),
        BPF_STMT(BPF_RET + BPF_K, SECCOMP_RET_KILL),
        BPF_STMT(BPF_RET + BPF_K, SECCOMP_RET_ALLOW),

        // socketpair 53: if domain == AF_VSOCK then kill, else allow.
        BPF_JUMP(BPF_JMP + BPF_JEQ + BPF_K, __NR_socketpair, 0, 4),
        BPF_STMT(BPF_LD + BPF_W + BPF_ABS, offsetof(struct seccomp_data, args[0])),
        BPF_JUMP(BPF_JMP + BPF_JEQ + BPF_K, AF_VSOCK, 0, 1),
        BPF_STMT(BPF_RET + BPF_K, SECCOMP_RET_KILL),
        BPF_STMT(BPF_RET + BPF_K, SECCOMP_RET_ALLOW),

        // Send/Receive
        ALLOW(recvfrom), // 45
        ALLOW(recvmmsg), // 299
        ALLOW(recvmsg),  // 47
        ALLOW(sendmmsg), // 307
        ALLOW(sendmsg),  // 46
        ALLOW(sendto),   // 44

        // Naming
        // ALLOW(setdomainname), // 171
        // ALLOW(sethostname),   // 170

        // Packet Filtering
        // ALLOW(bpf), // 321

        /******\
        | Time |
        \******/

        // Current Time of Day
        ALLOW(gettimeofday),    // 96
        // ALLOW(settimeofday), // 164
#if defined(__x86_64__)
        ALLOW(time),            // 201
#endif

        // POSIX Clocks
        ALLOW(clock_adjtime),   // 305
        ALLOW(clock_getres),    // 229
        ALLOW(clock_gettime),   // 228
        ALLOW(clock_nanosleep), // 230
        ALLOW(clock_settime),   // 227

        // Clocks Based Timers
        ALLOW(timer_create),     // 222
        ALLOW(timer_delete),     // 226
        ALLOW(timer_getoverrun), // 225
        ALLOW(timer_gettime),    // 224
        ALLOW(timer_settime),    // 223

        // Timers
#if defined(__x86_64__)
        ALLOW(alarm),     // 37
#endif
        ALLOW(getitimer), // 36
        ALLOW(setitimer), // 38

        // File Descriptor Based Timers
        ALLOW(timerfd_create),  // 283
        ALLOW(timerfd_gettime), // 287
        ALLOW(timerfd_settime), // 286

        // Miscellaneous
        // ALLOW(adjtimex), // 159
        ALLOW(nanosleep),   // 35
        ALLOW(times),       // 100

        /***********\
        | Processes |
        \***********/

        // Creation and Termination
        ALLOW(clone),      // 56
        ALLOW(clone3),     // 435
        ALLOW(execve),     // 59
        ALLOW(execveat),   // 322
        ALLOW(exit),       // 60
        ALLOW(exit_group), // 231
#if defined(__x86_64__)
        ALLOW(fork),       // 57
        ALLOW(vfork),      // 58
#endif
        ALLOW(wait4),      // 61
        ALLOW(waitid),     // 247

        // Process ID
        ALLOW(getpid),      // 39
        ALLOW(getppid),     // 110
        ALLOW(gettid),      // 186
        ALLOW(pidfd_getfd), // 438
        ALLOW(pidfd_open),  // 434

        // Session ID
        ALLOW(getsid), // 124
        ALLOW(setsid), // 112

        // Process Group ID
        ALLOW(getpgid), // 121
#if defined(__x86_64__)
        ALLOW(getpgrp), // 111
#endif
        ALLOW(setpgid), // 109

        // Users and Groups
        ALLOW(getegid),   // 108
        ALLOW(geteuid),   // 107
        ALLOW(getgid),    // 104
        ALLOW(getgroups), // 115
        ALLOW(getresgid), // 120
        ALLOW(getresuid), // 118
        ALLOW(getuid),    // 102
        ALLOW(setfsgid),  // 123
        ALLOW(setfsuid),  // 122
        ALLOW(setgid),    // 106
        ALLOW(setgroups), // 116
        ALLOW(setregid),  // 114
        ALLOW(setresgid), // 119
        ALLOW(setresuid), // 117
        ALLOW(setreuid),  // 113
        ALLOW(setuid),    // 105

        // Namespaces
        // ALLOW(setns),  // 308
        // ALLOW(listns), // 470

        // Resource Limits
        ALLOW(getrlimit), // 97
        ALLOW(getrusage), // 98
        ALLOW(prlimit64), // 302
        ALLOW(setrlimit), // 160

        // Process Scheduling
        ALLOW(getpriority),            // 140
        ALLOW(ioprio_get),             // 252
        ALLOW(ioprio_set),             // 251
        ALLOW(sched_getaffinity),      // 204
        ALLOW(sched_getattr),          // 315
        ALLOW(sched_getparam),         // 143
        ALLOW(sched_get_priority_max), // 146
        ALLOW(sched_get_priority_min), // 147
        ALLOW(sched_getscheduler),     // 145
        ALLOW(sched_rr_get_interval),  // 148
        ALLOW(sched_setaffinity),      // 203
        ALLOW(sched_setattr),          // 314
        ALLOW(sched_setparam),         // 142
        ALLOW(sched_setscheduler),     // 144
        ALLOW(sched_yield),            // 24
        ALLOW(setpriority),            // 141

        // Virtual Memory
        ALLOW(brk),           // 12
        ALLOW(cachestat),     // 451
        ALLOW(madvise),       // 28
        ALLOW(membarrier),    // 324
        ALLOW(mincore),       // 27
        ALLOW(mlock),         // 149
        ALLOW(mlock2),        // 325
        ALLOW(mlockall),      // 151
        ALLOW(mmap),          // 9
#if defined(__x86_64__)
        ALLOW(modify_ldt),    // 154
#endif
        ALLOW(mprotect),      // 10
        ALLOW(mremap),        // 25
        // ALLOW(mseal),      // 462
        ALLOW(munlock),       // 150
        ALLOW(munlockall),    // 152
        ALLOW(munmap),        // 11
        ALLOW(pkey_alloc),    // 330
        ALLOW(pkey_free),     // 331
        ALLOW(pkey_mprotect), // 329

        // Threads
#if defined(__x86_64__)
        ALLOW(arch_prctl),      // 158
#endif
        ALLOW(capget),          // 125
        ALLOW(capset),          // 126
#if defined(__x86_64__)
        ALLOW(get_thread_area), // 211
        ALLOW(set_thread_area), // 205
#endif
        ALLOW(set_tid_address), // 218

        // Miscellaneous
        // ALLOW(kcmp),                    // 312
        // ALLOW(landlock_add_rule),       // 445
        // ALLOW(landlock_create_ruleset), // 444
        // ALLOW(landlock_restrict_self),  // 446
        // ALLOW(lsm_get_self_attr),       // 459
        // ALLOW(lsm_list_modules),        // 461
        // ALLOW(lsm_set_self_attr),       // 460
        // ALLOW(map_shadow_stack),        // 453
        ALLOW(prctl),                      // 157
        // ALLOW(process_madvise),         // 440
        // ALLOW(process_mrelease),        // 448
        // ALLOW(process_vm_readv),        // 310
        // ALLOW(process_vm_writev),       // 311
        ALLOW(ptrace),                     // 101 (Used by DefAssembler)
        // ALLOW(seccomp),                 // 317
        // ALLOW(unshare),                 // 272
        // ALLOW(uselib),                  // 134

        /*********\
        | Signals |
        \*********/

        // Standard Signals
        ALLOW(kill),   // 62
#if defined(__x86_64__)
        ALLOW(pause),  // 34
#endif
        ALLOW(tgkill), // 234
        ALLOW(tkill),  // 200

        // Real-time Signals
        ALLOW(rt_sigaction),      // 13
        ALLOW(rt_sigpending),     // 127
        ALLOW(rt_sigprocmask),    // 14
        ALLOW(rt_sigqueueinfo),   // 129
        ALLOW(rt_sigreturn),      // 15
        ALLOW(rt_sigsuspend),     // 130
        ALLOW(rt_sigtimedwait),   // 128
        ALLOW(rt_tgsigqueueinfo), // 297
        ALLOW(sigaltstack),       // 131

        // File Descriptor Based Signals
#if defined(__x86_64__)
        ALLOW(eventfd),           // 284
#endif
        ALLOW(eventfd2),          // 290
        ALLOW(pidfd_send_signal), // 424
#if defined(__x86_64__)
        ALLOW(signalfd),          // 282
#endif
        ALLOW(signalfd4),         // 289

        // Miscellaneous
        ALLOW(restart_syscall), // 219

        /*****\
        | IPC |
        \*****/

        // Pipe
#if defined(__x86_64__)
        ALLOW(pipe),     // 22
#endif
        ALLOW(pipe2),    // 293
        ALLOW(splice),   // 275
        ALLOW(tee),      // 276
        ALLOW(vmsplice), // 278

        // Shared Memory
        ALLOW(shmat),  // 30
        ALLOW(shmctl), // 31
        ALLOW(shmdt),  // 67
        ALLOW(shmget), // 29

        // Semaphores
        // ALLOW(semctl),     // 66
        // ALLOW(semget),     // 64
        // ALLOW(semop),      // 65
        // ALLOW(semtimedop), // 220

        // Futexes
        ALLOW(futex),            // 202
        // ALLOW(futex_requeue), // 456
        // ALLOW(futex_wait),    // 455
        // ALLOW(futex_waitv),   // 449
        // ALLOW(futex_wake),    // 454
        ALLOW(get_robust_list),  // 274
        ALLOW(set_robust_list),  // 273

        // System V Message Queue
        // ALLOW(msgctl), // 71
        // ALLOW(msgget), // 68
        // ALLOW(msgrcv), // 70
        // ALLOW(msgsnd), // 69

        // POSIX Message Queue
        // ALLOW(mq_getsetattr),   // 245
        // ALLOW(mq_notify),       // 244
        // ALLOW(mq_open),         // 240
        // ALLOW(mq_timedreceive), // 243
        // ALLOW(mq_timedsend),    // 242
        // ALLOW(mq_unlink),       // 241

        /******\
        | NUMA |
        \******/

        // CPU Node
        ALLOW(getcpu), // 309

        // Memory Node
        ALLOW(get_mempolicy),              // 239
        ALLOW(mbind),                      // 237
        // ALLOW(migrate_pages),           // 256
        // ALLOW(move_pages),              // 279
        ALLOW(set_mempolicy),              // 238
        // ALLOW(set_mempolicy_home_node), // 450

        /****************\
        | Key Management |
        \****************/

        // ALLOW(add_key),     // 248
        // ALLOW(keyctl),      // 250
        // ALLOW(request_key), // 249

        /*************\
        | System-Wide |
        \*************/

        // Loadable Modules
        // ALLOW(create_module),   // 174
        // ALLOW(delete_module),   // 176
        // ALLOW(finit_module),    // 313
        // ALLOW(get_kernel_syms), // 177
        // ALLOW(init_module),     // 175
        // ALLOW(query_module),    // 178

        // Accounting and Quota
        // ALLOW(acct),        // 163
        // ALLOW(quotactl),    // 179
        // ALLOW(quotactl_fd), // 443

        // Filesystem (privileged)
        // ALLOW(fsconfig),       // 431
        // ALLOW(fsmount),        // 432
        // ALLOW(fsopen),         // 430
        // ALLOW(fspick),         // 433
        // ALLOW(mount),          // 165
        // ALLOW(mount_setattr),  // 442
        // ALLOW(move_mount),     // 429
        // ALLOW(nfsservctl),     // 180
        // ALLOW(open_tree),      // 428
        // ALLOW(open_tree_attr), // 467
        // ALLOW(pivot_root),     // 155
        // ALLOW(swapoff),        // 168
        // ALLOW(swapon),         // 167
        // ALLOW(umount2),        // 166

        // Filesystem (unprivileged)
        ALLOW(fstatfs),      // 138
        // ALLOW(listmount), // 458
        ALLOW(statfs),       // 137
        // ALLOW(statmount), // 457
#if defined(__x86_64__)
        ALLOW(sysfs),        // 139
        ALLOW(ustat),        // 136
#endif

        // Miscellaneous (privileged)
#if defined(__x86_64__)
        ALLOW(ioperm),             // 173 (Used by FreeBASIC)
#endif
        // ALLOW(iopl),            // 172
        // ALLOW(kexec_file_load), // 320
        // ALLOW(kexec_load),      // 246
        // ALLOW(perf_event_open), // 298
        // ALLOW(personality),     // 135
        // ALLOW(reboot),          // 169
        // ALLOW(_sysctl),         // 156
        // ALLOW(syslog),          // 103
        // ALLOW(vhangup),         // 153

        // Miscellaneous (unprivileged)
        ALLOW(rseq),    // 334
        ALLOW(sysinfo), // 99
        ALLOW(uname),   // 63

        /************\
        | Deprecated |
        \************/

        // ALLOW(remap_file_pages), // 216

        /***************\
        | Unimplemented |
        \***************/

        // ALLOW(afs_syscall),     // 183
        // ALLOW(create_module),   // 174
        // ALLOW(epoll_ctl_old),   // 214
        // ALLOW(epoll_wait_old),  // 215
        // ALLOW(get_kernel_syms), // 177
        // ALLOW(getpmsg),         // 181
        // ALLOW(nfsservctl),      // 180
        // ALLOW(putpmsg),         // 182
        // ALLOW(query_module),    // 178
        // ALLOW(security),        // 185
        // ALLOW(tuxcall),         // 184
        // ALLOW(vserver),         // 236

        BPF_STMT(BPF_RET+BPF_K, SECCOMP_RET_KILL),
    };

    struct sock_fprog fprog = {
        (unsigned short) (sizeof(filter) / sizeof(filter[0])),
        filter,
    };

    if (prctl(PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0) < 0)
        ERR_AND_EXIT("prctl(NO_NEW_PRIVS)");

    if (prctl(PR_SET_SECCOMP, SECCOMP_MODE_FILTER, &fprog) < 0)
        ERR_AND_EXIT("prctl(SECCOMP)");
#else
    fputs("seccomp is disabled!\n", stderr);
#endif

    if (chdir_path && (chdir(chdir_path) < 0))
        ERR_AND_EXIT("chdir");

    if (stdin_path && !stdin_fifo) {
        FILE* fp;
        if (!(fp = fopen(stdin_path, "w")))
            ERR_AND_EXIT("fopen");

        char buffer[4096];
        ssize_t nbytes;
        while ((nbytes = read(STDIN_FILENO, buffer, sizeof(buffer))))
            if (fwrite(buffer, sizeof(char), nbytes, fp) != (size_t) nbytes)
                ERR_AND_EXIT("fwrite");

        if (fclose(fp))
            ERR_AND_EXIT("fclose");
    }

    if (compile_argv) {
        pid_t pid;

        if (!(pid = fork())) {
            execv(compile_argv[0], compile_argv);
            ERR_AND_EXIT("execv");
        }

        int status;
        waitpid(pid, &status, 0);

        if (!WIFEXITED(status))
            exit(EXIT_FAILURE);

        if (WEXITSTATUS(status))
            return WEXITSTATUS(status);

        if (stdin_path && unlink(stdin_path) < 0)
            ERR_AND_EXIT("unlink");
    }

    if (stdin_path && stdin_fifo) {
        if (mkfifo(stdin_path, 0600) < 0)
            ERR_AND_EXIT("mkfifo");

        pid_t pid;
        if (!(pid = fork())) {
            if (!freopen("/dev/null", "r", stdin))
                ERR_AND_EXIT("freopen");

            execv(argv[0], argv);
            ERR_AND_EXIT("execv");
        }

        FILE* fp;
        if (!(fp = fopen(stdin_path, "w")))
            ERR_AND_EXIT("fopen");

        if (unlink(stdin_path))
            ERR_AND_EXIT("unlink");

        signal(SIGPIPE, SIG_IGN);

        char buffer[4096];
        ssize_t nbytes;
        while ((nbytes = read(STDIN_FILENO, buffer, sizeof(buffer)))) {
            if (fwrite(buffer, sizeof(char), nbytes, fp) != (size_t) nbytes) {
                if (errno != EPIPE)
                    ERR_AND_EXIT("fwrite");
                break;
            }
        }

        if (fclose(fp) && errno != EPIPE)
            ERR_AND_EXIT("fclose");

        int status;
        waitpid(pid, &status, 0);
        return WIFEXITED(status) ? WEXITSTATUS(status) : 128;
    }
    else {
        execv(argv[0], argv);
        ERR_AND_EXIT("execv");
    }
}
