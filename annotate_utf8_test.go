package trim

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

// The marker budget is counted in bytes, but headings, section titles and
// declaration names are routinely non-ASCII (CJK docs and comments are first
// class here: the query guards already match Chinese). Cutting the summary at a
// fixed byte offset used to split a rune and put invalid UTF-8 on the wire.
func TestAnnotatedMarkerKeepsValidUTF8(t *testing.T) {
	head := "Deploy 部署到生产环境的完整检查清单与回滚方案说明"
	got := truncateEllipsis(head, 36)
	if len(got) > 36 || !utf8.ValidString(got) || !strings.HasSuffix(got, "...") {
		t.Fatalf("truncateEllipsis(%q, 36) = %q (%d bytes)", head, got, len(got))
	}
	if !strings.HasPrefix(head, strings.TrimSuffix(got, "...")) {
		t.Fatalf("truncated summary is not a prefix of the heading: %q", got)
	}

	var ctx strings.Builder
	ctx.WriteString("# 部署手册\n\n")
	ctx.WriteString("这是部署手册的开头，用来把上下文撑过最小长度限制，和当前的问题没有直接关系。\n\n")
	for i := 0; i < 9; i++ {
		fmt.Fprintf(&ctx, "## Deploy 部署到生产环境的完整检查清单与回滚方案第 %d 节\n", i)
		for j := 0; j < 4; j++ {
			ctx.WriteString("这一段是被略去的无关内容，讲的是历史沿革与命名规范，共占好几行。\n")
		}
		ctx.WriteString("\n")
	}
	ctx.WriteString("## 构建失败\n")
	ctx.WriteString("Error: build failed: cannot find package github.com/caveman-ai/trim-1\n")

	markers := 0
	for _, point := range []string{"balanced", "smart_max", "max"} {
		res := Compress(ctx.String(), "build failed cannot find package", Options{Point: point, AnnotateOmitted: true})
		if res.Unchanged {
			t.Fatalf("%s: expected an annotated cut, got unchanged: %s", point, res.Reason)
		}
		if !utf8.ValidString(res.Output) {
			t.Fatalf("%s: annotated output is not valid UTF-8:\n%q", point, res.Output)
		}
		for _, line := range strings.Split(res.Output, "\n") {
			if strings.Contains(line, "…") {
				markers++
				if !utf8.ValidString(line) {
					t.Fatalf("%s: marker is not valid UTF-8: %q", point, line)
				}
			}
		}
	}
	if markers == 0 {
		t.Fatal("expected annotated markers in the output")
	}
}
