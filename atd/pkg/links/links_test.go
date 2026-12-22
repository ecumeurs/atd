package links

import (
	"fmt"
	"strings"
	"testing"
)

// got renders every tag of a scan as "id=where", in file order.
func got(fs *FileScan) string {
	var out []string
	for _, t := range fs.Tags {
		out = append(out, fmt.Sprintf("%s=%s", t.ID, t.Where()))
	}
	return strings.Join(out, " | ")
}

func check(t *testing.T, file, src, want string) *FileScan {
	t.Helper()
	fs := ScanFile(file, []byte(src), Options{})
	if g := got(fs); g != want {
		t.Errorf("%s\n got: %s\nwant: %s\ndecls: %+v", file, g, want, fs.Decls)
	}
	return fs
}

// @test-link [[specification_atd_link_placement]]
func TestGoPlacement(t *testing.T) {
	src := `// Package p does things.
// @spec-link [[top]]
package p

// @spec-link [[imp]]
import "fmt"

// @spec-link [[grp]]
const (
	// @spec-link [[one]]
	A = 1
	B = 2 // @spec-link [[two]]
)

// T is a type.
// @spec-link [[typ]]
type T struct {
	// @spec-link [[field]]
	X int
}

// @spec-link [[detached]]

// M does.
//
// @spec-link [[meth]]
func (t *T) M() {
	// @spec-link [[body]]
	fmt.Println("// @spec-link [[instring]]")
}

func V[K any](T) {} // @spec-link [[trail]]
`
	check(t, "p.go", src, "top=FILE-WIDE | imp=FILE-WIDE | grp=const (A, B) | one=const A | two=const B | typ=type T | field=type T | detached=FILE-WIDE | meth=(*T).M | body=(*T).M | trail=V")
}

// @test-link [[specification_atd_link_placement]]
func TestGoSyntaxErrorIsUnknownNotGuessed(t *testing.T) {
	fs := check(t, "p.go", "package p\n\n// @spec-link [[a]]\nfunc broken( {\n", "a=unknown placement")
	if fs.Unsure == "" || fs.Tags[0].Note == "" {
		t.Errorf("a file that does not parse must say why: %+v", fs)
	}
}

// @test-link [[specification_atd_link_placement]]
func TestTypeScriptPlacement(t *testing.T) {
	src := `// Header of the module.
// @spec-link [[header]]
import { a } from "./a";

// @spec-link [[imp]]
import b from "b";

const re = /[/"'{]+/g;
const tpl = ` + "`a ${b ? `{` : '}'} // @spec-link [[intemplate]]`" + `;

// @spec-link [[fn]]
export async function load(id: string): Promise<void> {
  // @spec-link [[inner]]
  await a(id);
}

/**
 * Doc block.
 * @spec-link [[cls]]
 */
@Injectable()
export class Store {
  // @spec-link [[prop]]
  private count = 0;

  // @spec-link [[method]]
  async bump<T>(by: number): Promise<T> {
    return by as T;
  }
}

// @spec-link [[arrow]]
export const add = (a: number, b: number) =>
  a + b;

// @spec-link [[iface]]
export interface Shape { w: number }

// @spec-link [[stmt]]
onMounted(() => {
  start();
});
`
	check(t, "src/store.ts", src, "header=FILE-WIDE | imp=FILE-WIDE | fn=load | inner=load | cls=class Store | prop=Store.count | method=Store.bump | arrow=add | iface=interface Shape | stmt=block: onMounted(() => {")
}

// @test-link [[rule_atd_e2e_tests_link_any_type]]
func TestEndToEndTests(t *testing.T) {
	many := `// @test-link [[top]]
import { test, expect } from "@playwright/test";

test.use({ viewport: { width: 1 } });

test.describe("the map", () => {
  // @test-link [[first]]
  test("opens", async ({ page }) => {
    await page.goto("/");
  });

  // @test-link [[second]]
  test.only('closes', async () => {});
});
`
	fs := check(t, "web/tests/e2e/map.spec.ts", many, "top=FILE-WIDE | first=test: the map › opens | second=test: the map › closes")
	if !fs.IsE2E || !fs.IsTest {
		t.Errorf("an e2e spec must be read as an end-to-end test file")
	}

	single := `// @test-link [[top]]
import { test } from "./fixtures";

test("the whole game", async ({ page }) => {
  await page.goto("/");
});
`
	check(t, "web/tests/e2e/whole.spec.ts", single, "top=test: the whole game")
	// The single-test exception is for end-to-end files only.
	check(t, "web/tests/unit/whole.test.ts", single, "top=FILE-WIDE")
}

// @test-link [[specification_atd_link_placement]]
func TestVuePlacement(t *testing.T) {
	src := `<!-- @spec-link [[whole]] -->
<script setup lang="ts">
// The component's header.
// @spec-link [[header]]
defineOptions({ name: "X" });

// @spec-link [[fn]]
function open(): void {}
</script>

<!-- @spec-link [[tpl]] -->
<template>
  <div>
    <!-- @spec-link [[elem]] -->
    <button @click="open">
      Open
    </button>
  </div>
</template>

<style scoped>
/* @spec-link [[css]] */
.x { color: red; }
</style>
`
	check(t, "web/src/X.vue", src, "whole=<script> | header=FILE-WIDE | fn=open | tpl=<template> | elem=block: <button @click=\"open\"> | css=.x")
}

// @test-link [[specification_atd_link_placement]]
func TestCPlacement(t *testing.T) {
	src := `// @spec-link [[top]]
// The module.
#include "x.h"

// @spec-link [[macro]]
#define LIMIT 4

// @spec-link [[st]]
typedef struct {
	int a; // @spec-link [[member]]
} thing_t;

// @spec-link [[proto]]
bool settle(thing_t *t);

// @spec-link [[arr]]
static const char *const names[] = { "a", "b" };

// @spec-link [[fn]]
static int
run(thing_t *t)
{
	char c = '{';
	// @spec-link [[inner]]
	return t->a;
}
`
	check(t, "source/x.c", src, "top=FILE-WIDE | macro=#define LIMIT | st=typedef thing_t | member=typedef thing_t | proto=settle | arr=names | fn=run | inner=run")
}

// @test-link [[specification_atd_link_placement]]
func TestPythonPlacement(t *testing.T) {
	src := `#!/usr/bin/env python3
"""Module docstring.

@spec-link [[doc]]
"""
import os

# @spec-link [[const]]
LIMIT = {
    "a": 1,
}


# @spec-link [[cls]]
class Sheet:
    # @spec-link [[meth]]
    @staticmethod
    def cut(x):
        """Cuts.

        @spec-link [[docstring]]
        """
        return x

    def other(self):
        return 1  # @spec-link [[trail]]


# @spec-link [[fn]]
def main():
    pass
`
	check(t, "tools/sheet.py", src, "doc=FILE-WIDE | const=LIMIT | cls=class Sheet | meth=Sheet.cut | docstring=Sheet.cut | trail=Sheet.other | fn=main")
}

// @test-link [[specification_atd_link_placement]]
func TestShellAndSQLPlacement(t *testing.T) {
	sh := `#!/bin/sh
# @spec-link [[header]]
set -eu

# @spec-link [[fn]]
build() {
  make all # @spec-link [[inner]]
}

# @spec-link [[blk]]
if [ -n "$1" ]; then
  build
fi
echo done # @spec-link [[line]]
`
	check(t, "scripts/build.sh", sh, "header=FILE-WIDE | fn=build() | inner=build() | blk=block: if [ -n \"$1\" ]; then | line=line")

	sql := `-- @spec-link [[header]]

-- @spec-link [[tbl]]
CREATE TABLE IF NOT EXISTS players (
  id INT, -- @spec-link [[col]]
  name TEXT DEFAULT ';'
);

-- name: GetPlayer :one
-- @spec-link [[q]]
SELECT * FROM players WHERE id = $1;

-- @spec-link [[fn]]
CREATE OR REPLACE FUNCTION bump() RETURNS void AS $$
BEGIN
  UPDATE players SET id = id + 1;
END;
$$ LANGUAGE plpgsql;
`
	check(t, "schema/players.sql", sql, "header=FILE-WIDE | tbl=table players | col=table players | q=query GetPlayer | fn=function bump")
}

// @test-link [[rule_atd_tags_in_declaration_less_files]]
func TestDeclarationLessFiles(t *testing.T) {
	yml := `# @spec-link [[svc]]
services:
  web:
    image: x

  # @spec-link [[db]]
  db:
    image: y
    ports:
      - 1

# @spec-link [[floating]]

volumes: {}
`
	fs := check(t, "compose.yaml", yml, "svc=block: services: | db=block: db: | floating=FILE-WIDE")
	if fs.Tags[0].Start != 2 || fs.Tags[0].End != 10 || fs.Tags[1].Start != 7 || fs.Tags[1].End != 10 {
		t.Errorf("block extents: %+v", fs.Tags)
	}

	docker := "FROM alpine\n# @spec-link [[run]]\nRUN apk add a \\\n    b\nCOPY . . # @spec-link [[copy]]\n"
	fs = check(t, "Dockerfile", docker, "run=block: RUN apk add a \\ | copy=line")
	if fs.Tags[0].End != 4 {
		t.Errorf("a continued instruction is one block: %+v", fs.Tags[0])
	}
}

// @test-link [[specification_atd_link_placement]]
func TestTagsOutsideCommentsAreNotTags(t *testing.T) {
	check(t, "a.ts", "const s = \"// @spec-link [[a]]\";\n", "")
	check(t, "a.py", "s = '# @spec-link [[a]]'\n", "")
	check(t, "a.c", "const char *s = \"// @spec-link [[a]]\";\n", "")
	if Scannable("README.md") || Scannable("docs/x.atom.md") || !Scannable("Dockerfile") || !Scannable("a/b.sql") {
		t.Errorf("prose is not read for tags; source of any language is")
	}
}

// @test-link [[specification_atd_link_placement]]
func TestUnbalancedSourceIsUnknown(t *testing.T) {
	fs := check(t, "a.ts", "// x\n\n// @spec-link [[a]]\nfunction f() {\n  if (x) {\n}\n", "a=unknown placement")
	if fs.Unsure == "" {
		t.Errorf("unbalanced braces must be reported as unsure")
	}
}
