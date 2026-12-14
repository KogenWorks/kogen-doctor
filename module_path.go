package main

import (
	"strconv"
	"strings"
	"unicode"
)

func modulePath(data string) string {
	data = strings.TrimPrefix(data, "\uFEFF")
	block := false
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if !block {
			if !strings.HasPrefix(line, "module") || len(line) == len("module") {
				continue
			}
			line = line[len("module"):]
			if line[0] != '(' && line[0] != '"' && line[0] != '`' && !unicode.IsSpace(rune(line[0])) {
				continue
			}
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "(") {
				block = true
				line = strings.TrimSpace(line[1:])
			}
		}
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		if line[0] == ')' {
			return ""
		}
		end := 0
		if line[0] == '"' || line[0] == '`' {
			quote := line[0]
			end = 1
			for end < len(line) {
				if line[end] == '\\' && quote == '"' && end+1 < len(line) {
					end += 2
					continue
				}
				if line[end] == quote {
					end++
					break
				}
				end++
			}
		} else {
			for end < len(line) && !unicode.IsSpace(rune(line[end])) && line[end] != ')' && !strings.HasPrefix(line[end:], "//") {
				end++
			}
		}
		path := line[:end]
		if unquoted, err := strconv.Unquote(path); err == nil {
			path = unquoted
		}
		return path
	}
	return ""
}
