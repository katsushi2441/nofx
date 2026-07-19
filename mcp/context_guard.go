package mcp

import (
	"fmt"
	"unicode/utf8"
)

const contextTruncationMarker = "\n\n...[middle truncated to fit model context]...\n\n"

// estimateMessageTokens estimates the token count for a list of chat messages.
// Uses ~3 chars per token heuristic (conservative for mixed CJK/English text).
// Each message has ~10 tokens overhead for role/formatting.
func estimateMessageTokens(messages []map[string]string) int {
	total := 0
	for _, msg := range messages {
		content := msg["content"]
		charCount := utf8.RuneCountInString(content)
		total += charCount/3 + 10 // ~3 chars per token + overhead
	}
	return total
}

// estimateMessageTokensAny is like estimateMessageTokens but for map[string]any messages
// (used by BuildRequestBodyFromRequest which needs tool_calls support).
func estimateMessageTokensAny(messages []map[string]any) int {
	total := 0
	for _, msg := range messages {
		content := fmt.Sprintf("%v", msg["content"])
		charCount := utf8.RuneCountInString(content)
		total += charCount/3 + 10
	}
	return total
}

// truncateMessageContent preserves the beginning and end of a large prompt.
// Trading prompts keep account context near the beginning and recent market
// evidence/output instructions near the end, so retaining both is safer than
// dropping either side entirely.
func truncateMessageContent(content string, tokenBudget int) (string, bool) {
	charBudget := (tokenBudget - 10) * 3
	if charBudget <= 0 {
		return content, false
	}
	runes := []rune(content)
	marker := []rune(contextTruncationMarker)
	if len(runes) <= charBudget || charBudget <= len(marker)+2 {
		return content, false
	}

	kept := charBudget - len(marker)
	head := kept / 2
	tail := kept - head
	result := make([]rune, 0, charBudget)
	result = append(result, runes[:head]...)
	result = append(result, marker...)
	result = append(result, runes[len(runes)-tail:]...)
	return string(result), true
}

// truncateMessages removes oldest non-system messages until estimated tokens
// fit within the context limit. Returns the truncated messages and the number
// of messages removed.
//
// Rules:
//   - Never removes system messages (role="system")
//   - Removes from the oldest non-system message first
//   - Keeps the most recent messages
//   - Returns original messages unchanged if no truncation needed
func truncateMessages(messages []map[string]string, maxContext, maxTokens int) ([]map[string]string, int) {
	if maxContext <= 0 {
		return messages, 0
	}

	budget := maxContext - maxTokens
	if budget <= 0 {
		budget = maxContext / 2 // safety: at least half for input
	}

	estimated := estimateMessageTokens(messages)
	if estimated <= budget {
		return messages, 0
	}

	// Separate system messages (keep all) from non-system (truncatable)
	var systemMsgs []map[string]string
	var otherMsgs []map[string]string
	for _, msg := range messages {
		if msg["role"] == "system" {
			systemMsgs = append(systemMsgs, msg)
		} else {
			otherMsgs = append(otherMsgs, msg)
		}
	}

	// Calculate system message tokens (non-removable)
	systemTokens := estimateMessageTokens(systemMsgs)
	remainingBudget := budget - systemTokens
	if remainingBudget <= 0 {
		return messages, 0
	}

	// Remove oldest non-system messages until we fit
	removed := 0
	for len(otherMsgs) > 1 {
		currentTokens := estimateMessageTokens(otherMsgs)
		if currentTokens <= remainingBudget {
			break
		}
		otherMsgs = otherMsgs[1:]
		removed++
	}
	if len(otherMsgs) == 1 && estimateMessageTokens(otherMsgs) > remainingBudget {
		if content, changed := truncateMessageContent(otherMsgs[0]["content"], remainingBudget); changed {
			clipped := make(map[string]string, len(otherMsgs[0]))
			for key, value := range otherMsgs[0] {
				clipped[key] = value
			}
			clipped["content"] = content
			otherMsgs[0] = clipped
			removed++
		}
	}

	if removed == 0 {
		return messages, 0
	}

	result := make([]map[string]string, 0, len(systemMsgs)+len(otherMsgs))
	result = append(result, systemMsgs...)
	result = append(result, otherMsgs...)
	return result, removed
}

// truncateMessagesAny is like truncateMessages but for map[string]any messages.
func truncateMessagesAny(messages []map[string]any, maxContext, maxTokens int) ([]map[string]any, int) {
	if maxContext <= 0 {
		return messages, 0
	}

	budget := maxContext - maxTokens
	if budget <= 0 {
		budget = maxContext / 2
	}

	estimated := estimateMessageTokensAny(messages)
	if estimated <= budget {
		return messages, 0
	}

	var systemMsgs []map[string]any
	var otherMsgs []map[string]any
	for _, msg := range messages {
		role, _ := msg["role"].(string)
		if role == "system" {
			systemMsgs = append(systemMsgs, msg)
		} else {
			otherMsgs = append(otherMsgs, msg)
		}
	}

	systemTokens := estimateMessageTokensAny(systemMsgs)
	remainingBudget := budget - systemTokens
	if remainingBudget <= 0 {
		return messages, 0
	}

	removed := 0
	for len(otherMsgs) > 1 {
		currentTokens := estimateMessageTokensAny(otherMsgs)
		if currentTokens <= remainingBudget {
			break
		}
		otherMsgs = otherMsgs[1:]
		removed++
	}
	if len(otherMsgs) == 1 && estimateMessageTokensAny(otherMsgs) > remainingBudget {
		content, ok := otherMsgs[0]["content"].(string)
		if ok {
			if content, changed := truncateMessageContent(content, remainingBudget); changed {
				clipped := make(map[string]any, len(otherMsgs[0]))
				for key, value := range otherMsgs[0] {
					clipped[key] = value
				}
				clipped["content"] = content
				otherMsgs[0] = clipped
				removed++
			}
		}
	}

	if removed == 0 {
		return messages, 0
	}

	result := make([]map[string]any, 0, len(systemMsgs)+len(otherMsgs))
	result = append(result, systemMsgs...)
	result = append(result, otherMsgs...)
	return result, removed
}
