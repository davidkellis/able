// The program's own message when the stack runs out, without a check in every function: a handler in
// front of the runtime's. A fault near the stack pointer is an overflow; any other goes to the runtime.
// cc -O2 -shared -fPIC -o liboverflow.so overflow.c
#define _GNU_SOURCE
#include <signal.h>
#include <stdlib.h>
#include <ucontext.h>
#include <unistd.h>
static struct sigaction before;
static void on_fault(int sig, siginfo_t *info, void *context) {
  char *sp = (char *)((ucontext_t *)context)->uc_mcontext.gregs[REG_RSP], *at = info->si_addr;
  if (at > sp - 65536 && at < sp + 65536) {
    static const char text[] = "stack overflow: recursion too deep\n";
    if (write(2, text, sizeof text - 1) < 0) _exit(2);
    _exit(1);
  }
  before.sa_sigaction(sig, info, context);
}
void able_guard(void) {
  struct sigaction a = {0};
  sigaction(SIGSEGV, NULL, &before);
  a.sa_sigaction = on_fault; a.sa_flags = SA_SIGINFO | SA_ONSTACK | SA_NODEFER; a.sa_mask = before.sa_mask;
  sigaction(SIGSEGV, &a, NULL);
}
