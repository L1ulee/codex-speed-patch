package asar

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
)

const effortFeature = identifier + `(?:\.` + identifier + `)?`
const effortFlag = "(?:\"1186680773\"|`1186680773`)"
const effortProviderExpression = `(?:` + identifier + `|\(0,` + identifier + `\.cc\)\(` + identifier + `,` + identifier + `\))`
const effortAPI = "(?:\"apikey\"|`apikey`)"

var (
	effortQueryHeader      = regexp.MustCompile(`\(\{([^{};]+)\},\{get:(` + identifier + `),queryClient:(` + identifier + `),scope:(` + identifier + `)\}\)=>\{`)
	effortGate             = regexp.MustCompile("(" + identifier + ")=(" + identifier + ")&&(" + identifier + ")\\((" + effortFeature + ")," + effortFlag + "\\)")
	effortGatePatched      = regexp.MustCompile("(" + identifier + ")=(" + identifier + ")&&\\((" + identifier + ")===" + effortAPI + "\\|\\|(" + identifier + ")\\((" + effortFeature + ")," + effortFlag + "\\)\\)")
	effortGateCustom       = regexp.MustCompile("(" + identifier + ")=(" + identifier + ")&&\\((" + identifier + ")===" + effortAPI + "\\|\\|(" + identifier + ")==null&&(" + effortProviderExpression + ")===!0\\|\\|(" + identifier + ")\\((" + effortFeature + ")," + effortFlag + "\\)\\)")
	selectedCustomProvider = regexp.MustCompile(`isCustomModelProvider:(` + identifier + `)(?:,|\})`)
)

func effortParameter(fields []byte, name string) string {
	if bytes.Count(fields, []byte(name+":")) != 1 {
		return ""
	}
	pattern := regexp.MustCompile(`(?:^|,)` + regexp.QuoteMeta(name) + `:(` + identifier + `)(?:=![01])?(?:,|$)`)
	match := pattern.FindSubmatch(fields)
	if match == nil {
		return ""
	}
	return string(match[1])
}

// Keep provider detection in the native query. Newer queries derive it from
// the cached config instead of accepting it as an argument.
func computedEffortProvider(region []byte) (string, error) {
	matches := selectedCustomProvider.FindAllSubmatch(region, -1)
	if len(matches) == 0 {
		// New queries use a custom-config boolean only for the no-override
		// cache key. Reuse that same native detector with model/list's override.
		binding := regexp.MustCompile(`(` + identifier + `)=null==(` + identifier + `)&&\(0,(` + identifier + `)\.cc\)\((` + identifier + `)\)`)
		bindings := binding.FindAllSubmatch(region, -1)
		if len(bindings) == 0 {
			return "", nil
		}
		if len(bindings) != 1 {
			return "", fmt.Errorf("native effort provider cache binding is ambiguous")
		}
		b := bindings[0]
		provider := regexp.MustCompile(`modelProvider:(`+identifier+`)(?:,|\})`).FindAllSubmatch(region, -1)
		if len(provider) != 1 || !bytes.Equal(provider[0][1], b[2]) || !bytes.Contains(region, []byte(string(b[4])+"?.model_provider")) ||
			!bytes.Contains(region, []byte(".removeQueries(")) {
			return "", fmt.Errorf("native effort provider cache differs from the model request")
		}
		return "(0," + string(b[3]) + ".cc)(" + string(b[4]) + "," + string(b[2]) + ")", nil
	}
	if len(matches) != 1 {
		return "", fmt.Errorf("native effort provider selector is ambiguous")
	}
	custom := string(matches[0][1])
	binding := regexp.MustCompile(regexp.QuoteMeta(custom) + `=\(0,` + identifier + `\.cc\)\((` + identifier + `)(?:,(` + identifier + `))?\)`)
	bindings := binding.FindAllSubmatch(region, -1)
	if len(bindings) != 1 {
		return "", fmt.Errorf("native effort provider has no unique config binding")
	}
	config := string(bindings[0][1])
	if !bytes.Contains(region, []byte(config+"?.model_provider")) && !bytes.Contains(region, []byte(config+".model_provider")) {
		return "", fmt.Errorf("native effort provider does not use the query config")
	}
	if len(bindings[0][2]) > 0 {
		// The override belongs to this query only when model/list receives the
		// same value. Preserve the native detector and both of its arguments.
		provider := regexp.MustCompile(`modelProvider:(` + identifier + `)(?:,|\})`)
		requests := provider.FindAllSubmatch(region, -1)
		if len(requests) != 1 || !bytes.Equal(requests[0][1], bindings[0][2]) {
			return "", fmt.Errorf("native effort provider override differs from the model request")
		}
	}
	return custom, nil
}

// Restore the API/custom-provider path through the native Ultra gate while
// leaving include flags, preferences and model capabilities in its selector.
func scanEffortRules(entry Entry, data []byte) (ruleReport, error) {
	var report ruleReport
	if strings.HasPrefix(entry.Path, ".vite/") || !bytes.Contains(data, []byte("includeUltraReasoningEffort")) {
		return report, nil
	}
	for _, header := range effortQueryHeader.FindAllSubmatchIndex(data, -1) {
		fields := data[header[2]:header[3]]
		if !bytes.Contains(fields, []byte("authMethod:")) || !bytes.Contains(fields, []byte("enabledReasoningEfforts:")) ||
			!bytes.Contains(fields, []byte("includeUltraReasoningEffort:")) {
			continue
		}
		auth := effortParameter(fields, "authMethod")
		include := effortParameter(fields, "includeUltraReasoningEffort")
		if auth == "" || include == "" || effortParameter(fields, "enabledReasoningEfforts") == "" {
			return report, fmt.Errorf("unsupported native effort parameters in %s", entry.Path)
		}
		end, ok := javascriptBlockEnd(data, header[1]-1, min(len(data), header[1]+10000), 0)
		if !ok {
			return report, fmt.Errorf("unsupported native effort query layout in %s", entry.Path)
		}
		region := data[header[1]:end]
		if !bytes.Contains(region, []byte("sendRequest(`model/list`")) && !bytes.Contains(region, []byte(`sendRequest("model/list"`)) {
			continue
		}
		inline, found, err := scanInlineEffortGate(entry, data, header, region, auth, include)
		if err != nil {
			return report, err
		}
		if found {
			report.effortQueries += inline.effortQueries
			if report.effortQueries > 1 {
				return report, fmt.Errorf("multiple native effort queries in %s", entry.Path)
			}
			report.effortModule = inline.effortModule
			report.patched += inline.patched
			report.edits = append(report.edits, inline.edits...)
			continue
		}
		custom := effortParameter(fields, "isCustomModelProvider")
		if bytes.Contains(fields, []byte("isCustomModelProvider:")) {
			if custom == "" {
				return report, fmt.Errorf("native effort custom-provider parameter is ambiguous in %s", entry.Path)
			}
		} else {
			var err error
			custom, err = computedEffortProvider(region)
			if err != nil {
				return report, fmt.Errorf("%w in %s", err, entry.Path)
			}
		}
		report.effortQueries++
		if report.effortQueries > 1 {
			return report, fmt.Errorf("multiple native effort queries in %s", entry.Path)
		}
		report.effortModule = rspackScopeAt(data, header[0]).id
		original := effortGate.FindAllSubmatchIndex(region, -1)
		patched := effortGatePatched.FindAllSubmatchIndex(region, -1)
		complete := effortGateCustom.FindAllSubmatchIndex(region, -1)
		if len(original)+len(patched)+len(complete) != 1 {
			return report, fmt.Errorf("native Ultra reasoning gate missing or ambiguous in %s", entry.Path)
		}
		var match []int
		getterGroup := 3
		switch {
		case len(original) == 1:
			match = original[0]
		case len(patched) == 1:
			match, getterGroup = patched[0], 4
		default:
			match, getterGroup = complete[0], 6
		}
		value := func(group int) string { return string(region[match[group*2]:match[group*2+1]]) }
		if len(patched) == 1 && value(3) != auth ||
			len(complete) == 1 && (value(3) != auth || value(4) != auth || custom == "" || value(5) != custom) {
			return report, fmt.Errorf("native effort authentication variables differ in %s", entry.Path)
		}
		getter := string(data[header[4]:header[5]])
		if value(2) != include || value(getterGroup) != getter {
			return report, fmt.Errorf("native effort gate input variables differ in %s", entry.Path)
		}
		selected := regexp.MustCompile(`includeUltraReasoningEffort:` + regexp.QuoteMeta(value(1)) + `(?:,|\})`)
		if !selected.Match(region) {
			return report, fmt.Errorf("native effort selector does not use the matched gate in %s", entry.Path)
		}
		if len(complete) == 1 || len(patched) == 1 && custom == "" {
			report.patched++
			continue
		}
		access := fmt.Sprintf("%s===`apikey`", auth)
		if custom != "" {
			access += fmt.Sprintf("||%s==null&&%s===!0", auth, custom)
		}
		replacement := fmt.Sprintf("%s=%s&&(%s||%s(%s,`1186680773`))", value(1), include, access, getter, value(getterGroup+1))
		report.add(entry, data, header[1]+match[0], header[1]+match[1], replacement)
	}
	return report, nil
}

var inlineEffortGate = regexp.MustCompile(`includeUltraReasoningEffort:(` + identifier + `)&&(` + identifier + `)\((` + effortFeature + `),` + effortFlag + `\)`)
var inlineEffortGatePatched = regexp.MustCompile(`includeUltraReasoningEffort:(` + identifier + `)&&\((` + identifier + `)==="apikey"\|\|(` + identifier + `)==null&&(` + identifier + `)===!0\|\|(` + identifier + `)\((` + effortFeature + `),` + effortFlag + `\)\)`)

// Reuse the native custom-provider result consumed by autoModesEnabled. The
// selector owns preference/capability filtering; only its Ultra input changes.
func scanInlineEffortGate(entry Entry, data []byte, header []int, region []byte, auth, include string) (ruleReport, bool, error) {
	var report ruleReport
	original := inlineEffortGate.FindAllSubmatchIndex(region, -1)
	patched := inlineEffortGatePatched.FindAllSubmatchIndex(region, -1)
	if len(original)+len(patched) == 0 {
		return report, false, nil
	}
	fail := func(message string) (ruleReport, bool, error) {
		return report, true, fmt.Errorf("%s in %s", message, entry.Path)
	}
	if len(original)+len(patched) != 1 {
		return fail("inline Ultra gate is ambiguous")
	}
	autos := regexp.MustCompile(`autoModesEnabled:!`+identifier+`\.`+identifier+`\((`+identifier+`)\)&&!(`+identifier+`)(?:,|\})`).FindAllSubmatch(region, -1)
	if len(autos) != 1 {
		return fail("inline Ultra provider selector is ambiguous")
	}
	config, custom := string(autos[0][1]), string(autos[0][2])
	bindings := regexp.MustCompile(`(?:^|[,;]|let )`+regexp.QuoteMeta(custom)+`=(`+identifier+`)\.(`+identifier+`)\(`+regexp.QuoteMeta(config)+`,(`+identifier+`)\)`).FindAllSubmatch(region, -1)
	requests := regexp.MustCompile(`modelProvider:(`+identifier+`)(?:,|\})`).FindAllSubmatch(region, -1)
	if len(bindings) != 1 || len(requests) != 1 || !bytes.Equal(bindings[0][3], requests[0][1]) {
		return fail("inline Ultra provider differs from the model request")
	}
	alias := string(bindings[0][1])
	decoder := regexp.MustCompile(regexp.QuoteMeta(config)+`=null==(`+identifier+`)\?null:`+regexp.QuoteMeta(alias)+`\.`+identifier+`\((`+identifier+`)\.config\)`).FindAllSubmatch(region, -1)
	if len(decoder) != 1 || !bytes.Equal(decoder[0][1], decoder[0][2]) || !bytes.Contains(region, []byte(config+"?.model_provider")) {
		return fail("inline Ultra provider does not use the query config")
	}
	var match []int
	getterGroup := 2
	if len(original) == 1 {
		match = original[0]
	} else {
		match = patched[0]
		getterGroup = 5
	}
	value := func(group int) string { return string(region[match[group*2]:match[group*2+1]]) }
	getter := string(data[header[4]:header[5]])
	if value(1) != include || value(getterGroup) != getter || !bytes.Contains(region, []byte("select:"+getter+"(")) {
		return fail("inline Ultra gate inputs differ from the native selector")
	}
	if len(patched) == 1 && (value(2) != auth || value(3) != auth || value(4) != custom) {
		return fail("inline Ultra authentication or provider variables differ")
	}
	report.effortQueries = 1
	report.effortModule = rspackScopeAt(data, header[0]).id
	if len(patched) == 1 {
		report.patched = 1
		return report, true, nil
	}
	replacement := fmt.Sprintf(`includeUltraReasoningEffort:%s&&(%s==="apikey"||%s==null&&%s===!0||%s(%s,"1186680773"))`, include, auth, auth, custom, getter, value(3))
	report.add(entry, data, header[1]+match[0], header[1]+match[1], replacement)
	return report, true, nil
}
