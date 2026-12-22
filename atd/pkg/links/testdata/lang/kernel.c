/* Kernel-ish C. */
#include "k.h"

// @link-spec [[rule_a]] want: ops
static const struct op_entry ops[] = {
    { "add", op_add },
    { "sub", op_sub },
};

// @link-spec [[rule_a]] want: typedef handler_fn
typedef int (*handler_fn)(struct ctx *, void *);

// @link-spec [[rule_a]] want: typedef ctx_t
typedef struct ctx {
    int fd;
    // @link-spec [[rule_a]] want: typedef ctx_t
    handler_fn cb;
} ctx_t;

// @link-spec [[rule_a]] want: enum state
enum state { IDLE = 0, BUSY };

// @link-spec [[rule_a]] want: do_thing
static int __attribute__((noinline))
do_thing(struct ctx *c,
         const char *restrict s)
{
#ifdef FAST
    for (int i = 0; i < 3; i++) {
#else
    while (c->fd) {
#endif
        step(c);
    }
    switch (*s) { case '{': return 1; case '\'': return 2; default: break; }
    return 0;
}

// @link-spec [[rule_a]] want: ctx_new
struct ctx *ctx_new(void)
{
    return calloc(1, sizeof(struct ctx));
}

// @link-spec [[rule_a]] want: g_count
int g_count = 0, g_other;

// @link-spec [[rule_a]] want: later
extern void later(int);

#if 0
void dead(void) {
#endif

// @link-spec [[rule_a]] want: block
MODULE_LICENSE("GPL");

// @link-spec [[rule_a]] want: main
int main(int argc, char **argv) { return do_thing(0, argv[0]); }
