package domain

import (
	"strings"
	"testing"
)

func TestMarkdownTitle(t *testing.T) {
	cases := []struct {
		name     string
		markdown string
		want     string
	}{
		{"一级标题", "# 项目说明\n\n正文", "项目说明"},
		{"二级标题也接受", "## 快速开始\n正文", "快速开始"},
		{"标题带行内标记", "# **季度** `报告` [链接](https://example.com)\n", "季度 报告 链接"},
		{"标题带结尾井号", "# 发布说明 #\n", "发布说明"},
		{"前置说明后的一级标题", "一段前言\n\n# 真正的标题\n", "真正的标题"},
		{"Setext 标题", "接口文档\n====\n正文", "接口文档"},
		{"front matter 标题优先", "---\ntitle: \"设计文档\"\n---\n# 正文标题\n", "设计文档"},
		{"文件名非法字符", "# 报告: 2026/11 <草稿>|终版\n", "报告 2026 11 终版"},
		{"保留名", "# CON\n", "CON_"},
		{"无标题", "只有正文\n没有标题", ""},
		{"空标题回退", "#   \n正文", ""},
		{"超长标题截断", "# " + strings.Repeat("很", 200) + "\n", strings.Repeat("很", 80)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := markdownTitle(tc.markdown); got != tc.want {
				t.Errorf("markdownTitle(%q) = %q, 期望 %q", tc.markdown, got, tc.want)
			}
		})
	}
}
