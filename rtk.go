package main

import (
	"encoding/json"
)

func compressMessages(bodyMap map[string]interface{}, cfg *RTKConfig) *Stats {
	if !cfg.Enabled {
		return nil
	}
	if bodyMap == nil {
		return nil
	}

	items := getMessagesArray(bodyMap)
	if items == nil {
		return nil
	}

	stats := &Stats{}
	for i := range items {
		msg, ok := items[i].(map[string]interface{})
		if !ok {
			continue
		}
		processMessage(msg, cfg, stats)
	}
	return stats
}

func getMessagesArray(body map[string]interface{}) []interface{} {
	if msgs, ok := body["messages"].([]interface{}); ok {
		return msgs
	}
	if input, ok := body["input"].([]interface{}); ok {
		return input
	}
	return nil
}

func processMessage(msg map[string]interface{}, cfg *RTKConfig, stats *Stats) {
	if msgType, ok := msg["type"].(string); ok && msgType == "function_call_output" {
		processFunctionCallOutput(msg, cfg, stats)
		return
	}

	if role, ok := msg["role"].(string); ok && role == "tool" {
		processToolMessage(msg, cfg, stats)
		return
	}

	if content, ok := msg["content"].([]interface{}); ok {
		for _, item := range content {
			block, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if blockType, ok := block["type"].(string); !ok || blockType != "tool_result" {
				continue
			}
			if isErr, ok := block["is_error"].(bool); ok && isErr {
				continue
			}
			processToolResultBlock(block, cfg, stats)
		}
	}
}

func processFunctionCallOutput(msg map[string]interface{}, cfg *RTKConfig, stats *Stats) {
	output := msg["output"]
	switch v := output.(type) {
	case string:
		msg["output"] = compressText(v, cfg, stats, "openai-responses-string")
	case []interface{}:
		for _, item := range v {
			part, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if partType, ok := part["type"].(string); ok && partType == "input_text" {
				if text, ok := part["text"].(string); ok {
					part["text"] = compressText(text, cfg, stats, "openai-responses-array")
				}
			}
		}
	}
}

func processToolMessage(msg map[string]interface{}, cfg *RTKConfig, stats *Stats) {
	switch v := msg["content"].(type) {
	case string:
		msg["content"] = compressText(v, cfg, stats, "openai-tool")
	case []interface{}:
		for _, item := range v {
			part, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if partType, ok := part["type"].(string); ok && partType == "text" {
				if text, ok := part["text"].(string); ok {
					part["text"] = compressText(text, cfg, stats, "openai-tool-array")
				}
			}
		}
	}
}

func processToolResultBlock(block map[string]interface{}, cfg *RTKConfig, stats *Stats) {
	switch v := block["content"].(type) {
	case string:
		block["content"] = compressText(v, cfg, stats, "claude-string")
	case []interface{}:
		for _, item := range v {
			part, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if partType, ok := part["type"].(string); ok && partType == "text" {
				if text, ok := part["text"].(string); ok {
					part["text"] = compressText(text, cfg, stats, "claude-array")
				}
			}
		}
	}
}

func processRequestBody(body []byte, cfg *RTKConfig) ([]byte, *Stats) {
	var bodyMap map[string]interface{}
	if err := json.Unmarshal(body, &bodyMap); err != nil {
		return body, nil
	}

	stats := compressMessages(bodyMap, cfg)

	cavemanApplied := false
	if cfg.Caveman.Enabled {
		injectCaveman(bodyMap, cfg.Caveman.Level)
		cavemanApplied = true
	}

	if (stats == nil || len(stats.Hits) == 0) && !cavemanApplied {
		return body, stats
	}

	newBody, err := json.Marshal(bodyMap)
	if err != nil {
		return body, stats
	}
	return newBody, stats
}
