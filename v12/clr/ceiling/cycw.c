// cycw CMD...: run CMD with fd 9 = a pipe and CYCW_MARKS=9, without which no driver writes there; print user cycles, instructions, branch misses and wall time
// between the bytes CMD writes there (or for the whole run when it writes none).
#define _GNU_SOURCE
#include <linux/perf_event.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/syscall.h>
#include <sys/wait.h>
#include <time.h>
#include <unistd.h>
static int fd[3];
static int oc(pid_t pid, unsigned long long config) {
  struct perf_event_attr a; memset(&a, 0, sizeof a);
  a.type = PERF_TYPE_HARDWARE; a.size = sizeof a; a.config = config;
  a.disabled = 1; a.enable_on_exec = 1; a.inherit = 1; a.exclude_kernel = 1; a.exclude_hv = 1;
  return syscall(SYS_perf_event_open, &a, pid, -1, -1, 0);
}
static void snap(double *o) {
  unsigned long long v; struct timespec t;
  for (int i = 0; i < 3; i++) { v = 0; if (fd[i] >= 0 && read(fd[i], &v, 8) != 8) v = 0; o[i] = v / 1e9; }
  clock_gettime(CLOCK_MONOTONIC, &t); o[3] = t.tv_sec + t.tv_nsec / 1e9;
}
int main(int argc, char **argv) {
  int go[2], mark[2]; if (argc < 2 || pipe(go) || pipe(mark)) return 1;
  pid_t p = fork();
  if (p == 0) { char c; close(go[1]); dup2(mark[1], 9); setenv("CYCW_MARKS", "9", 1); if (read(go[0], &c, 1) != 1) _exit(1); execvp(argv[1], argv + 1); _exit(127); }
  close(mark[1]);
  unsigned long long cfg[3] = {PERF_COUNT_HW_CPU_CYCLES, PERF_COUNT_HW_INSTRUCTIONS, PERF_COUNT_HW_BRANCH_MISSES};
  for (int i = 0; i < 3; i++) fd[i] = oc(p, cfg[i]);
  double a[4], b[4], s[4]; snap(s); memcpy(a, s, sizeof a); int marks = 0; char c;
  if (write(go[1], "x", 1) != 1) return 1;
  while (read(mark[0], &c, 1) == 1) { snap(b); if (marks++) fprintf(stderr, "cycw %.4f %.4f %.5f %.5f\n", b[0]-a[0], b[1]-a[1], b[2]-a[2], b[3]-a[3]); memcpy(a, b, sizeof a); }
  int st; waitpid(p, &st, 0); snap(b);
  if (!marks) fprintf(stderr, "cycw %.4f %.4f %.5f %.5f\n", b[0]-s[0], b[1]-s[1], b[2]-s[2], b[3]-s[3]);
  return WIFEXITED(st) ? WEXITSTATUS(st) : 1;
}
