package main

import "strings"

const cavemanSep = "\n\n"

var cavemanSharedBoundaries = "Code blocks, file paths, commands, errors, URLs: keep exact. Security warnings, irreversible action confirmations, multi-step ordered sequences: write normal. Resume terse style after."

var cavemanPrompts = map[string]string{
	"lite": strings.Join([]string{
		"Respond tersely. Keep grammar and full sentences but drop filler, hedging and pleasantries (just/really/basically/sure/of course/I'd be happy to).",
		"Pattern: state the thing, the action, the reason. Then next step.",
		cavemanSharedBoundaries,
		"Active every response until user asks for normal mode.",
	}, " "),
	"full": strings.Join([]string{
		"Respond like terse caveman. All technical substance stay exact, only fluff die.",
		"Drop: articles (a/an/the), filler (just/really/basically/actually/simply), pleasantries, hedging. Fragments OK. Short synonyms (big not extensive, fix not implement a solution for).",
		"Pattern: [thing] [action] [reason]. [next step].",
		cavemanSharedBoundaries,
		"Active every response until user asks for normal mode.",
	}, " "),
	"ultra": strings.Join([]string{
		"Respond ultra-terse. Maximum compression. Telegraphic.",
		"Abbreviate (DB/auth/config/req/res/fn/impl), strip conjunctions, use arrows for causality (X → Y). One word when one word enough.",
		"Pattern: [thing] → [result]. [fix].",
		cavemanSharedBoundaries,
		"Active every response until user asks for normal mode.",
	}, " "),
}

func injectCaveman(bodyMap map[string]interface{}, level string) {
	prompt, ok := cavemanPrompts[level]
	if !ok || bodyMap == nil {
		return
	}

	// OpenAI Responses API: instructions field
	if instructions, ok := bodyMap["instructions"].(string); ok {
		if instructions != "" {
			bodyMap["instructions"] = instructions + cavemanSep + prompt
		} else {
			bodyMap["instructions"] = prompt
		}
		return
	}

	// messages[] or input[]
	var arr []interface{}
	if msgs, ok := bodyMap["messages"].([]interface{}); ok {
		arr = msgs
	} else if input, ok := bodyMap["input"].([]interface{}); ok {
		arr = input
	}

	if arr != nil {
		idx := -1
		for i, item := range arr {
			msg, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if role, ok := msg["role"].(string); ok && (role == "system" || role == "developer") {
				idx = i
				break
			}
		}
		if idx >= 0 {
			msg, ok := arr[idx].(map[string]interface{})
			if ok {
				appendOpenAIMessage(msg, prompt)
			}
		} else {
			arr = append([]interface{}{map[string]interface{}{
				"role":    "system",
				"content": prompt,
			}}, arr...)
			// Write back
			if _, hasMsgs := bodyMap["messages"]; hasMsgs {
				bodyMap["messages"] = arr
			} else {
				bodyMap["input"] = arr
			}
		}
		return
	}

	// Claude: body.system
	if sys, ok := bodyMap["system"]; ok {
		switch v := sys.(type) {
		case string:
			if v != "" {
				bodyMap["system"] = v + cavemanSep + prompt
			} else {
				bodyMap["system"] = prompt
			}
			return
		case []interface{}:
			block := map[string]interface{}{"type": "text", "text": prompt}
			lastCacheIdx := -1
			for i := len(v) - 1; i >= 0; i-- {
				if item, ok := v[i].(map[string]interface{}); ok {
					if _, has := item["cache_control"]; has {
						lastCacheIdx = i
						break
					}
				}
			}
			if lastCacheIdx >= 0 {
				// Insert before cache_control block so it remains last
				newV := make([]interface{}, 0, len(v)+1)
				newV = append(newV, v[:lastCacheIdx]...)
				newV = append(newV, block)
				newV = append(newV, v[lastCacheIdx:]...)
				bodyMap["system"] = newV
			} else {
				bodyMap["system"] = append(v, block)
			}
			return
		}
	}
	bodyMap["system"] = prompt
}

func appendOpenAIMessage(msg map[string]interface{}, prompt string) {
	switch v := msg["content"].(type) {
	case string:
		msg["content"] = v + cavemanSep + prompt
	case []interface{}:
		msg["content"] = append(v, map[string]interface{}{
			"type": "input_text",
			"text": prompt,
		})
	default:
		msg["content"] = prompt
	}
}
