package domain

import (
	"regexp"
	"strings"
)

// 文件名里不允许出现的字符（Windows 规则，跨平台复用更保守）。
var invalidFileNameChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]`)

var (
	atxHeadingPattern   = regexp.MustCompile(`^(#{1,6})[ \t]+(.*)$`)
	inlineImagePattern  = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	inlineLinkPattern   = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	htmlTagPattern      = regexp.MustCompile(`<[^>]+>`)
	emphasisChars       = "*_`~"
	reservedFileNames   = map[string]bool{"CON": true, "PRN": true, "AUX": true, "NUL": true}
	maxFileNameRunes    = 80
	headingTrailingHash = regexp.MustCompile(`[ \t]+#+[ \t]*$`)
)

// markdownTitle 从 Markdown 内容推断文档标题，用于生成默认文件名。
// 优先取 YAML front matter 的 title，其次取第一个 ATX 或 Setext 标题。
// 没有可用标题时返回空字符串。
func markdownTitle(markdown string) string {
	text := strings.TrimPrefix(markdown, "\ufeff")
	lines := strings.Split(text, "\n")

	start := 0
	if len(lines) > 0 && strings.TrimSpace(lines[0]) == "---" {
		for i := 1; i < len(lines); i++ {
			line := strings.TrimSpace(lines[i])
			if line == "---" || line == "..." {
				start = i + 1
				break
			}
			if key, value, ok := strings.Cut(line, ":"); ok && strings.EqualFold(strings.TrimSpace(key), "title") {
				if title := sanitizeFileName(cleanInlineMarkdown(value)); title != "" {
					return title
				}
			}
		}
	}

	for i := start; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if line == "" {
			continue
		}
		if match := atxHeadingPattern.FindStringSubmatch(line); match != nil {
			heading := headingTrailingHash.ReplaceAllString(match[2], "")
			if title := sanitizeFileName(cleanInlineMarkdown(heading)); title != "" {
				return title
			}
		}
		if i+1 < len(lines) && isSetextUnderline(lines[i+1]) {
			if title := sanitizeFileName(cleanInlineMarkdown(line)); title != "" {
				return title
			}
		}
	}
	return ""
}

// isSetextUnderline 判断一行是否是 Setext 标题的下划线。
func isSetextUnderline(line string) bool {
	trimmed := strings.TrimSpace(line)
	if len(trimmed) < 3 {
		return false
	}
	return strings.Trim(trimmed, "=") == "" || strings.Trim(trimmed, "-") == ""
}

// cleanInlineMarkdown 去掉标题里的行内标记，保留可读文字。
func cleanInlineMarkdown(text string) string {
	result := inlineImagePattern.ReplaceAllString(text, "$1")
	result = inlineLinkPattern.ReplaceAllString(result, "$1")
	result = htmlTagPattern.ReplaceAllString(result, "")
	result = strings.Map(func(r rune) rune {
		if strings.ContainsRune(emphasisChars, r) {
			return -1
		}
		return r
	}, result)
	return strings.Join(strings.Fields(result), " ")
}

// sanitizeFileName 把标题整理成合法的文件名（不含扩展名）。
func sanitizeFileName(title string) string {
	name := invalidFileNameChars.ReplaceAllString(title, " ")
	name = strings.Join(strings.Fields(name), " ")
	name = strings.Trim(name, " .")
	if len([]rune(name)) > maxFileNameRunes {
		name = strings.TrimRight(string([]rune(name)[:maxFileNameRunes]), " .")
	}
	if name == "" {
		return ""
	}
	if reservedFileNames[strings.ToUpper(name)] || isReservedNumberedName(name) {
		name += "_"
	}
	return name
}

// isReservedNumberedName 判断 COM1-COM9 / LPT1-LPT9 这类保留名。
func isReservedNumberedName(name string) bool {
	upper := strings.ToUpper(name)
	if len(upper) != 4 {
		return false
	}
	prefix := upper[:3]
	return (prefix == "COM" || prefix == "LPT") && upper[3] >= '1' && upper[3] <= '9'
}
