//go:generate go run gen_catalog.go

package auditlog

import (
	"strconv"
	"strings"
)

// settingLabels, fileOpLabels, phrases, and noneLabels are generated into
// catalog_tables_gen.go from komari-web / Lite-web locales and must match the
// four admin locales. TestCatalogMatchesAdminLocales verifies them when
// komari-web or Lite-web sits next to this module. The log page translates
// through the locale keys; these tables only let search match the on-screen
// words.

func searchText(key string, params map[string]string) string {
	lines := make([]string, 0, 4)
	for lang := 0; lang < 4; lang++ {
		line := phrase(lang, key, params)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

func phrase(lang int, key string, params map[string]string) string {
	template, ok := phrases[key]
	if !ok {
		return ""
	}
	return fill(template[lang], localizedParams(lang, params))
}

func localizedParams(lang int, params map[string]string) map[string]string {
	out := make(map[string]string, len(params))
	for key, value := range params {
		out[key] = value
	}
	setting := params["setting"]
	if setting != "" {
		out["setting"] = settingLabel(lang, setting)
		if value, ok := params["from"]; ok {
			out["from"] = displayValue(lang, setting, value)
		}
		if value, ok := params["to"]; ok {
			out["to"] = displayValue(lang, setting, value)
		}
	}
	if op := params["operation"]; op != "" {
		out["operation"] = fileOpLabel(lang, op)
	}
	return out
}

func settingLabel(lang int, key string) string {
	labels, ok := settingLabels[key]
	if !ok || strings.TrimSpace(labels[lang]) == "" {
		return key
	}
	return labels[lang]
}

func fileOpLabel(lang int, op string) string {
	labels, ok := fileOpLabels[op]
	if !ok {
		return op
	}
	return labels[lang]
}

func displayValue(lang int, setting, raw string) string {
	switch setting {
	case "https_listen":
		return strings.TrimPrefix(raw, ":")
	case "geo_ip_provider":
		switch raw {
		case "", "empty":
			return noneLabels[lang]
		case "mmdb":
			return "MaxMind"
		case "ip-api":
			return "ip-api.com"
		case "geojs":
			return "geojs.io"
		case "ipinfo":
			return "ipinfo.io"
		}
	case "session_ttl_seconds":
		if formatted := formatTTL(lang, raw); formatted != "" {
			return formatted
		}
	}
	return raw
}

func formatTTL(lang int, raw string) string {
	seconds, err := strconv.Atoi(raw)
	if err != nil || seconds <= 0 {
		return ""
	}
	var count int
	var unit [4]string
	switch {
	case seconds%86400 == 0:
		count = seconds / 86400
		unit = [4]string{"天", "d", "日", "天"}
	case seconds%3600 == 0:
		count = seconds / 3600
		unit = [4]string{"时", "h", "時間", "時"}
	case seconds%60 == 0:
		count = seconds / 60
		unit = [4]string{"分", "m", "分", "分"}
	default:
		return ""
	}
	return strconv.Itoa(count) + unit[lang]
}

func fill(template string, params map[string]string) string {
	out := template
	for key, value := range params {
		out = strings.ReplaceAll(out, "{{"+key+"}}", value)
	}
	return out
}
