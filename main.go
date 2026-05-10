package main

import (
	"bytes"
	"strings"

	"github.com/alibaba/higress/plugins/wasm-go/pkg/wrapper"
	"github.com/higress-group/proxy-wasm-go-sdk/proxywasm"
	"github.com/higress-group/proxy-wasm-go-sdk/proxywasm/types"
	"github.com/tidwall/gjson"
)

func init() {
	wrapper.SetCtx("rtk",
		wrapper.ParseOverrideConfigBy(parseConfig, parseRuleConfig),
		wrapper.ProcessRequestHeadersBy(onHttpRequestHeaders),
		wrapper.ProcessRequestBodyBy(onHttpRequestBody),
	)
}

func parseConfig(j gjson.Result, config *RTKConfig, log wrapper.Log) error {
	*config = DefaultConfig()
	applyJSONConfig(j, config)
	return nil
}

func parseRuleConfig(j gjson.Result, global RTKConfig, config *RTKConfig, log wrapper.Log) error {
	*config = global
	applyJSONConfig(j, config)
	return nil
}

func applyJSONConfig(j gjson.Result, config *RTKConfig) {
	if j.Get("enabled").Exists() {
		config.Enabled = j.Get("enabled").Bool()
	}
	if j.Get("minCompressSize").Exists() {
		config.MinCompressSize = int(j.Get("minCompressSize").Int())
	}
	if j.Get("rawCap").Exists() {
		config.RawCap = int(j.Get("rawCap").Int())
	}
	cavemanJ := j.Get("caveman")
	if cavemanJ.Exists() {
		if cavemanJ.Get("enabled").Exists() {
			config.Caveman.Enabled = cavemanJ.Get("enabled").Bool()
		}
		if cavemanJ.Get("level").Exists() {
			config.Caveman.Level = cavemanJ.Get("level").String()
		}
	}
}

func onHttpRequestHeaders(ctx wrapper.HttpContext, config RTKConfig, log wrapper.Log) types.Action {
	if !config.Enabled {
		return types.ActionContinue
	}

	method, _ := proxywasm.GetHttpRequestHeader(":method")
	if method != "POST" && method != "PUT" && method != "PATCH" {
		return types.ActionContinue
	}

	ct, err := proxywasm.GetHttpRequestHeader("content-type")
	if err != nil || !strings.Contains(strings.ToLower(ct), "application/json") {
		return types.ActionContinue
	}

	ctx.SetContext("rtk_enabled", true)
	return types.ActionContinue
}

func onHttpRequestBody(ctx wrapper.HttpContext, config RTKConfig, body []byte, log wrapper.Log) types.Action {
	if !config.Enabled {
		return types.ActionContinue
	}
	if ctx.GetContext("rtk_enabled") == nil {
		return types.ActionContinue
	}
	if len(body) == 0 {
		return types.ActionContinue
	}

	newBody, stats := processRequestBody(body, &config)

	if stats != nil && len(stats.Hits) > 0 {
		logMsg := formatRtkLog(stats)
		if logMsg != "" {
			proxywasm.LogInfo(logMsg)
		}
	}

	if !bytes.Equal(newBody, body) {
		if err := proxywasm.ReplaceHttpRequestBody(newBody); err != nil {
			proxywasm.LogWarn("[RTK] ReplaceHttpRequestBody failed: " + err.Error())
			return types.ActionContinue
		}
	}

	return types.ActionContinue
}
