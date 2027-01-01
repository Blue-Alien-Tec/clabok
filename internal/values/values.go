// Package values expands generic {{key}} tokens in book bodies from project-configured value
// detectors. No key, path, pattern or detector kind is project-specific here: every key and
// detector comes from the project configuration (clabok.json values.detectors).
package values

import (
	"fmt"
	"strings"

	"github.com/Blue-Alien-Tec/clabok/internal/badge"
)

// Problem describes one value token that cannot be expanded.
type Problem struct {
	Line   int
	Token  string
	Reason string
}

// ValidKey reports whether key is a valid value detector key: non-empty and made of ASCII letters,
// digits, dots, underscores and hyphens.
func ValidKey(key string) bool {
	if key == "" {
		return false
	}
	for index := 0; index < len(key); index++ {
		character := key[index]
		if character >= 'a' && character <= 'z' ||
			character >= 'A' && character <= 'Z' ||
			character >= '0' && character <= '9' ||
			character == '.' || character == '_' || character == '-' {
			continue
		}
		return false
	}
	return true
}

// DetectorAllowed reports why a detector cannot be used as a value source, or nil when it can.
// External kinds never run during render or sync, so they are not valid value detectors.
func DetectorAllowed(detector badge.Detector) error {
	switch detector.Kind {
	case badge.KindCommand, badge.KindHTTP:
		return fmt.Errorf("detector kind %q is not available during render", detector.Kind)
	}
	return nil
}

// Expand replaces {{key}} tokens outside fenced code blocks and inline code spans with the values
// resolved by resolver. Text inside a token is trimmed before the key lookup. When a token cannot
// be resolved the token is left in the returned text and Problem records the reason; callers must
// reject the text when problems are present.
func Expand(text string, resolver badge.Resolver) (string, []Problem) {
	return rewrite(text, resolver, true)
}

// Check returns every unresolved value token in text without producing expanded output.
func Check(text string, resolver badge.Resolver) []Problem {
	_, problems := rewrite(text, resolver, false)
	return problems
}

type resolvedValue struct {
	value  string
	ok     bool
	reason string
}

func rewrite(text string, resolver badge.Resolver, expand bool) (string, []Problem) {
	var builder strings.Builder
	if expand {
		builder.Grow(len(text))
	}
	problems := make([]Problem, 0)
	cache := map[string]resolvedValue{}
	inFence := false
	lineNumber := 0
	for _, line := range strings.SplitAfter(text, "\n") {
		lineNumber++
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			if expand {
				builder.WriteString(line)
			}
			continue
		}
		if inFence {
			if expand {
				builder.WriteString(line)
			}
			continue
		}
		for index := 0; index < len(line); {
			if line[index] == '`' {
				end := index + 1
				for end < len(line) && line[end] != '`' {
					end++
				}
				if end < len(line) {
					if expand {
						builder.WriteString(line[index : end+1])
					}
					index = end + 1
					continue
				}
			}
			if line[index] == '{' && index+1 < len(line) && line[index+1] == '{' {
				closeOffset := strings.Index(line[index+2:], "}}")
				if closeOffset < 0 {
					token := strings.TrimSpace(strings.TrimRight(line[index:], "\r\n"))
					problems = append(problems, Problem{Line: lineNumber, Token: token,
						Reason: "unterminated value token"})
					if expand {
						builder.WriteString(line[index:])
					}
					index = len(line)
					continue
				}
				closeIndex := index + 2 + closeOffset
				token := line[index : closeIndex+2]
				key := strings.TrimSpace(line[index+2 : closeIndex])
				if !ValidKey(key) {
					problems = append(problems, Problem{Line: lineNumber, Token: token,
						Reason: "invalid value token key"})
					if expand {
						builder.WriteString(token)
					}
					index = closeIndex + 2
					continue
				}
				resolved, cached := cache[key]
				if !cached {
					if _, exists := resolver.Detectors[key]; !exists {
						resolved = resolvedValue{reason: fmt.Sprintf("no value detector %q is configured", key)}
					} else {
						value, ok, reason := resolver.ResolveValue(key)
						if ok {
							resolved = resolvedValue{value: value, ok: true}
						} else {
							resolved = resolvedValue{reason: reason}
						}
					}
					cache[key] = resolved
				}
				if !resolved.ok {
					problems = append(problems, Problem{Line: lineNumber, Token: token,
						Reason: resolved.reason})
					if expand {
						builder.WriteString(token)
					}
					index = closeIndex + 2
					continue
				}
				if expand {
					builder.WriteString(resolved.value)
				}
				index = closeIndex + 2
				continue
			}
			if expand {
				builder.WriteByte(line[index])
			}
			index++
		}
	}
	if expand {
		return builder.String(), problems
	}
	return text, problems
}
