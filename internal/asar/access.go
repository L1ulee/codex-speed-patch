package asar

import (
	"bytes"
	"fmt"
	"regexp"
)

var (
	optionalSpeedAccess     = regexp.MustCompile(`\(` + accessAuthPatched.String() + `\|\|(` + identifier + `)\?\.authMethod==null&&(` + identifier + `)\?\.requiresAuth===!1\)`)
	optionalSpeedAccessJSON = regexp.MustCompile(`\(` + accessAuthJSONPatched.String() + `\|\|(` + identifier + `)\?\.authMethod==null&&(` + identifier + `)\?\.requiresAuth===!1\)`)
	accountBinding          = regexp.MustCompile(`\[(` + identifier + `),(` + identifier + `)\]=await Promise\.all\(\[[^;]{0,200}?\.getAccount\(`)
	accountAuthReturn       = regexp.MustCompile("(" + identifier + ")===`personalAccessToken`\\?(" + identifier + "):(" + identifier + ")\\((" + identifier + ")\\.account\\)")
	optionalAuthReturn      = regexp.MustCompile("(" + identifier + ")===`personalAccessToken`\\?(" + identifier + "):\\((" + identifier + ")\\.account==null&&(" + identifier + ")\\.requiresOpenaiAuth===!1\\?`apikey`:(" + identifier + ")\\((" + identifier + ")\\.account\\)\\)")
	accessAuthJSON          = regexp.MustCompile(`(` + identifier + `)\?\.authMethod===\"chatgpt\"\|\|(` + identifier + `)\?\.authMethod===\"personalAccessToken\"\|\|(` + identifier + `)\?\.authMethod===\"amazonBedrock\"`)
	accessAuthJSONPatched   = regexp.MustCompile(`/\^\(chatgpt\|personalAccessToken\|apikey\|amazonBedrock\)\$/\.test\((` + identifier + `)\?\.authMethod\)`)
)

func scanSpeedAccess(entry Entry, data []byte) (ruleReport, error) {
	var report ruleReport
	seen := make(map[int]bool)
	for _, marker := range regexp.MustCompile(`serviceTierAccess:`).FindAllIndex(data, -1) {
		start, end, ok := enclosingFunction(data, marker[0], false)
		if !ok || seen[start] {
			continue
		}
		seen[start] = true
		local, err := scanSpeedAccessRegion(entry, data, start, end)
		if err != nil {
			return report, err
		}
		report.ui += local.ui
		report.patched += local.patched
		report.edits = append(report.edits, local.edits...)
	}
	return report, nil
}

func scanSpeedAccessRegion(entry Entry, data []byte, start, end int) (ruleReport, error) {
	var report ruleReport
	region := data[start:end]
	original := accessAuth.FindAllSubmatchIndex(region, -1)
	originalJSON := accessAuthJSON.FindAllSubmatchIndex(region, -1)
	partial := accessAuthPatched.FindAllSubmatchIndex(region, -1)
	partialJSON := accessAuthJSONPatched.FindAllSubmatchIndex(region, -1)
	complete := optionalSpeedAccess.FindAllSubmatchIndex(region, -1)
	completeJSON := optionalSpeedAccessJSON.FindAllSubmatchIndex(region, -1)
	if len(original)+len(originalJSON)+len(partial)+len(partialJSON) > 1 || len(complete)+len(completeJSON) > 1 {
		return report, fmt.Errorf("multiple speed-access auth checks in %s", entry.Path)
	}
	if len(complete)+len(completeJSON) == 1 {
		var m []int
		partialMatch := partial
		if len(completeJSON) == 1 {
			m = completeJSON[0]
			partialMatch = partialJSON
		} else {
			m = complete[0]
		}
		if len(partialMatch) != 1 || partialMatch[0][0] < m[0] || partialMatch[0][1] > m[1] ||
			!bytes.Equal(region[m[2]:m[3]], region[m[4]:m[5]]) || !bytes.Equal(region[m[2]:m[3]], region[m[6]:m[7]]) {
			return report, fmt.Errorf("optional-auth Speed access variables differ in %s", entry.Path)
		}
		report.ui, report.patched = 1, 1
		return report, nil
	}
	var match []int
	if len(originalJSON) == 1 {
		match = originalJSON[0]
		if !bytes.Equal(region[match[2]:match[3]], region[match[4]:match[5]]) ||
			!bytes.Equal(region[match[2]:match[3]], region[match[6]:match[7]]) {
			return report, fmt.Errorf("speed-access variables differ in %s", entry.Path)
		}
	} else if len(original) == 1 {
		match = original[0]
		if !bytes.Equal(region[match[2]:match[3]], region[match[4]:match[5]]) {
			return report, fmt.Errorf("speed-access variables differ in %s", entry.Path)
		}
	} else if len(partialJSON) == 1 {
		match = partialJSON[0]
	} else if len(partial) == 1 {
		match = partial[0]
	} else {
		return scanSpeedHelperAccess(entry, data, start, end)
	}
	value := string(region[match[2]:match[3]])
	pattern := "chatgpt|personalAccessToken|apikey"
	if len(originalJSON)+len(partialJSON) == 1 {
		pattern += "|amazonBedrock"
	}
	replacement := fmt.Sprintf("(/^(%s)$/.test(%s?.authMethod)||%s?.authMethod==null&&%s?.requiresAuth===!1)", pattern, value, value, value)
	report.ui = 1
	report.add(entry, data, start+match[0], start+match[1], replacement)
	return report, nil
}

// This authentication reader belongs only to the Speed request policy. Treat
// an explicitly optional OpenAI account as API access without changing the
// app's global login state or bypassing config-requirements policy checks.
func scanSpeedAccountReader(entry Entry, data, policy []byte, scopeStart, scopeEnd int) (ruleReport, error) {
	var report ruleReport
	call := awaitCall.FindSubmatch(policy)
	if call == nil {
		return report, nil
	}
	declaration := []byte("async function " + string(call[1]) + "(")
	if scopeStart < 0 || scopeEnd > len(data) || scopeStart >= scopeEnd {
		scopeStart, scopeEnd = 0, len(data)
	}
	scope := data[scopeStart:scopeEnd]
	if bytes.Count(scope, declaration) != 1 {
		return report, nil
	}
	start := scopeStart + bytes.Index(scope, declaration)
	regionEnd := nextDeclaration(data, start+len(declaration))
	if regionEnd > scopeEnd {
		regionEnd = scopeEnd
	}
	region := data[start:regionEnd]
	if !bytes.Contains(region, []byte(".getAccount(")) {
		return report, nil
	}
	bindings := accountBinding.FindAllSubmatch(region, -1)
	original := accountAuthReturn.FindAllSubmatchIndex(region, -1)
	complete := optionalAuthReturn.FindAllSubmatchIndex(region, -1)
	if len(bindings) != 1 || len(original)+len(complete) != 1 {
		return report, fmt.Errorf("unsupported Speed account-reader layout in %s", entry.Path)
	}
	var match []int
	if len(complete) == 1 {
		match = complete[0]
	} else {
		match = original[0]
	}
	value := func(group int) string { return string(region[match[group*2]:match[group*2+1]]) }
	account, method := string(bindings[0][1]), string(bindings[0][2])
	if value(1) != method || value(2) != method {
		return report, fmt.Errorf("Speed account-reader method variable differs in %s", entry.Path)
	}
	if len(complete) == 1 {
		if value(3) != account || value(4) != account || value(6) != account {
			return report, fmt.Errorf("optional Speed account-reader result variable differs in %s", entry.Path)
		}
		report.patched = 1
		return report, nil
	}
	if value(4) != account {
		return report, fmt.Errorf("Speed account-reader result variable differs in %s", entry.Path)
	}
	replacement := fmt.Sprintf("%s===`personalAccessToken`?%s:(%s.account==null&&%s.requiresOpenaiAuth===!1?`apikey`:%s(%s.account))", method, method, account, account, value(3), account)
	report.add(entry, data, start+match[0], start+match[1], replacement)
	return report, nil
}

var (
	accountNullOriginal = regexp.MustCompile(`(?:var|let|const) (` + identifier + `)=(` + identifier + `)\.account;if\(null==(` + identifier + `)\)return null;`)
	accountNullPatched  = regexp.MustCompile(`(?:var|let|const) (` + identifier + `)=(` + identifier + `)\.account;if\(null==(` + identifier + `)\)return (` + identifier + `)\.requiresOpenaiAuth===!1\?"apikey":null;`)
)

// Follow the identity export imported by the Speed policy. Other account
// readers, including copies with an unrelated module ID, remain outside it.
func scanRspackAccountReaders(entry Entry, data []byte, references map[rspackReference]bool) (ruleReport, error) {
	var report ruleReport
	seen := make(map[rspackReference]bool)
	for _, module := range rspackScopes(data) {
		for reference := range references {
			if reference.module != module.id {
				continue
			}
			if seen[reference] {
				return report, fmt.Errorf("duplicate Speed identity module in %s", entry.Path)
			}
			seen[reference] = true
			region := data[module.start:module.end]
			export := regexp.MustCompile(`(?:\{|,)` + regexp.QuoteMeta(reference.export) + `:async function\(`)
			namedExport := regexp.MustCompile(`(?:\{|,)` + regexp.QuoteMeta(reference.export) + `:\(\)=>(` + identifier + `)`)
			if len(export.FindAllIndex(region, -1))+len(namedExport.FindAllIndex(region, -1)) != 1 ||
				bytes.Count(region, []byte(".getAccount(")) != 1 ||
				!bytes.Contains(region, []byte("personalAccessToken")) {
				return report, fmt.Errorf("unsupported Speed identity export in %s", entry.Path)
			}
			bindings := accountBinding.FindAllSubmatch(region, -1)
			original := accountNullOriginal.FindAllSubmatchIndex(region, -1)
			patched := accountNullPatched.FindAllSubmatchIndex(region, -1)
			if len(bindings) != 1 || len(original)+len(patched) != 1 {
				return report, fmt.Errorf("unsupported Speed identity account binding in %s", entry.Path)
			}
			var match []int
			if len(original) == 1 {
				match = original[0]
			} else {
				match = patched[0]
			}
			value := func(group int) []byte { return region[match[group*2]:match[group*2+1]] }
			if !bytes.Equal(value(1), value(3)) || !bytes.Equal(value(2), bindings[0][1]) ||
				len(patched) == 1 && !bytes.Equal(value(2), value(4)) {
				return report, fmt.Errorf("Speed identity result variable differs in %s", entry.Path)
			}
			references[reference] = true
			if len(patched) == 1 {
				report.patched++
				continue
			}
			originalText := region[match[0]:match[1]]
			replacement := string(bytes.TrimSuffix(originalText, []byte("null;"))) +
				string(value(2)) + `.requiresOpenaiAuth===!1?"apikey":null;`
			report.add(entry, data, module.start+match[0], module.start+match[1], replacement)
		}
	}
	return report, nil
}

// Resolve only a module imported by the native Speed request reader.
func rspackImport(data []byte, module rspackScope, alias, export string) (rspackReference, error) {
	binding := regexp.MustCompile(`(?:^|[,;]|var )` + regexp.QuoteMeta(alias) + `=` + regexp.QuoteMeta(module.require) + `\("([^"]+)"\)`)
	matches := binding.FindAllSubmatch(data[module.start:module.end], -1)
	if module.id == "" || len(matches) != 1 {
		return rspackReference{}, fmt.Errorf("Speed module binding is not unique")
	}
	return rspackReference{string(matches[0][1]), export}, nil
}

var extractedPolicyHeader = regexp.MustCompile(`^async function(?: ` + identifier + `)?\((` + identifier + `),(` + identifier + `),[^{}()]*\)\{try\{let (` + identifier + `)=await \(0,(` + identifier + `)\.(` + identifier + `)\)\((` + identifier + `),(` + identifier + `)\);`)
var extractedDirectPolicyHeader = regexp.MustCompile(`^async function(?: ` + identifier + `)?\((` + identifier + `),(` + identifier + `),[^{}()]*\)\{try\{let (` + identifier + `)=await (` + identifier + `)\.(` + identifier + `)\((` + identifier + `),(` + identifier + `)\);`)

func extractedSpeedPolicy(data, reader []byte, module rspackScope) (rspackReference, bool, error) {
	m := extractedPolicyHeader.FindSubmatch(reader)
	if m == nil {
		m = extractedDirectPolicyHeader.FindSubmatch(reader)
	}
	if m == nil {
		return extractedObjectSpeedPolicy(data, reader, module)
	}
	if !bytes.Equal(m[1], m[6]) || !bytes.Equal(m[2], m[7]) || !bytes.Contains(reader, []byte("service_tier")) {
		return rspackReference{}, false, fmt.Errorf("extracted Speed policy arguments differ")
	}
	ref, err := rspackImport(data, module, string(m[4]), string(m[5]))
	return ref, true, err
}

var objectSpeedReaderHeader = regexp.MustCompile(`^async function(?: ` + identifier + `)?\((` + identifier + `),(` + identifier + `),(` + identifier + `)=null,(` + identifier + `),(` + identifier + `)\)\{` + owlFunctionDirective + `try\{`)

// The object reader also supplies models to callers. Follow its policy import
// without changing Standard short-circuiting, explicit tiers or result shape.
func extractedObjectSpeedPolicy(data, reader []byte, module rspackScope) (rspackReference, bool, error) {
	header := objectSpeedReaderHeader.FindSubmatch(reader)
	if header == nil {
		return rspackReference{}, false, nil
	}
	fail := func(message string) (rspackReference, bool, error) {
		return rspackReference{}, false, fmt.Errorf("object Speed reader %s", message)
	}
	scope, host, tier, provider := string(header[1]), string(header[2]), string(header[4]), string(header[5])
	body := reader[len(header[0]):]
	guard := regexp.MustCompile(`^if\(void 0===` + regexp.QuoteMeta(tier) + `&&"standard"===` + regexp.QuoteMeta(scope) + `\.get\((` + identifier + `)\.(` + identifier + `),` + regexp.QuoteMeta(host) + `\)\.type\)return\{serviceTier:null\};`).FindSubmatch(body)
	if guard == nil {
		return fail("Standard guard differs from its arguments")
	}
	if _, err := rspackImport(data, module, string(guard[1]), string(guard[2])); err != nil {
		return rspackReference{}, false, err
	}
	calls := importedMemberCalls(body)
	if len(calls) != 1 {
		return fail("policy call is ambiguous")
	}
	call := calls[0]
	prefix := string(guard[0]) + "let " + call.result + "=await " + call.callee() + "(" + scope + "," + host + ");if(null==" + call.result + ")return{serviceTier:null};"
	if !bytes.HasPrefix(body, []byte(prefix)) {
		return fail("policy arguments or unavailable-policy result differ")
	}
	listPattern := regexp.MustCompile(`let (` + identifier + `)=await async function\((` + identifier + `),(` + identifier + `),(` + identifier + `)\)\{try\{let\{data:(` + identifier + `)\}=await ` + memberCallee + `\((` + identifier + `),(` + identifier + `)\)\.sendRequest\("model/list",\{modelProvider:(` + identifier + `),includeHidden:!0,cursor:null,limit:100\},\{priority:"critical"\}\);return (` + identifier + `)`)
	lists := listPattern.FindAllSubmatchIndex(body, -1)
	if len(lists) != 1 {
		return fail("model request is ambiguous")
	}
	list := lists[0]
	value := func(group int) string { return string(body[list[group*2]:list[group*2+1]]) }
	if value(2) != value(6) || value(3) != value(7) || value(4) != value(8) || value(5) != value(9) {
		return fail("model request bindings differ")
	}
	open := list[0] + bytes.IndexByte(body[list[0]:list[1]], '{')
	end, ok := javascriptBlockEnd(body, open, len(body), 0)
	if !ok || !bytes.HasPrefix(body[end:], []byte("("+scope+","+host+","+provider+")")) {
		return fail("model provider does not match its parameter")
	}
	result := regexp.MustCompile(`return\{serviceTier:` + memberCallee + `\(` + identifier + `,null,` + regexp.QuoteMeta(call.result) + `\),models:` + regexp.QuoteMeta(value(1)) + `\}`)
	if len(result.FindAllIndex(body, -1)) != 1 || !bytes.Contains(body, []byte("service_tier")) {
		return fail("result contract differs")
	}
	ref, err := rspackImport(data, module, call.alias, call.export)
	return ref, true, err
}

func scanRspackPolicies(entry Entry, data []byte, references map[rspackReference]bool) (ruleReport, error) {
	var report ruleReport
	seen := make(map[rspackReference]bool)
	for _, module := range rspackScopes(data) {
		for reference := range references {
			if module.id != reference.module {
				continue
			}
			if seen[reference] {
				return report, fmt.Errorf("duplicate Speed policy module in %s", entry.Path)
			}
			seen[reference] = true
			region := data[module.start:module.end]
			export := regexp.MustCompile(`(?:\{|,)` + regexp.QuoteMeta(reference.export) + `:async function\((` + identifier + `),(` + identifier + `)\)\{`)
			matches := export.FindAllSubmatchIndex(region, -1)
			if len(matches) != 1 {
				return report, fmt.Errorf("unsupported extracted Speed policy export in %s", entry.Path)
			}
			m := matches[0]
			end, ok := javascriptBlockEnd(region, m[1]-1, len(region), 0)
			if !ok {
				return report, fmt.Errorf("extracted Speed policy body missing in %s", entry.Path)
			}
			policy := region[m[1] : end-1]
			calls := importedMemberCalls(policy)
			guards := authDeniedJSON.FindAllSubmatchIndex(policy, -1)
			patched := authDeniedJSONPatched.FindAllSubmatchIndex(policy, -1)
			if len(guards)+len(patched) != 1 || !bytes.Contains(policy, []byte(".query.setData(")) || !bytes.Contains(policy, []byte(`{priority:"critical"}`)) {
				return report, fmt.Errorf("extracted Speed policy contract differs in %s", entry.Path)
			}
			var guard []int
			if len(guards) == 1 {
				guard = guards[0]
			} else {
				guard = patched[0]
			}
			auth := policy[guard[2]:guard[3]]
			var identityCalls []importedMemberCall
			for _, call := range calls {
				if string(auth) == call.result {
					identityCalls = append(identityCalls, call)
				}
			}
			if len(identityCalls) != 1 {
				return report, fmt.Errorf("extracted Speed identity call is ambiguous in %s", entry.Path)
			}
			call := identityCalls[0]
			if string(auth) != call.result || len(guards) == 1 && (!bytes.Equal(auth, policy[guard[4]:guard[5]]) || !bytes.Equal(auth, policy[guard[6]:guard[7]])) {
				return report, fmt.Errorf("extracted Speed policy identity differs in %s", entry.Path)
			}
			// Verify both imported calls use the exported host and scope arguments.
			scopeArg, hostArg := string(region[m[2]:m[3]]), string(region[m[4]:m[5]])
			prefix := `let ` + call.result + `=await ` + call.callee() + `(` + scopeArg + `,` + hostArg + `);`
			if !bytes.HasPrefix(policy, []byte(prefix)) {
				return report, fmt.Errorf("Speed policy identity arguments differ in %s", entry.Path)
			}
			requirement := regexp.MustCompile(`let ` + identifier + `=await ` + memberCallee + `\(` + regexp.QuoteMeta(scopeArg) + `,` + regexp.QuoteMeta(hostArg) + `,\{priority:"critical"\}\);return ` + regexp.QuoteMeta(scopeArg) + `\.query\.setData\(`)
			if len(requirement.FindAllIndex(policy, -1)) != 1 {
				return report, fmt.Errorf("Speed policy requirements call differs in %s", entry.Path)
			}
			identity, err := rspackImport(data, module, call.alias, call.export)
			if err != nil {
				return report, err
			}
			report.accountReferences = append(report.accountReferences, identity)
			references[reference] = true
			if len(patched) == 1 {
				report.patched++
			} else {
				replacement := `!/^(chatgpt|personalAccessToken|apikey|amazonBedrock)$/.test(` + string(auth) + `)`
				report.add(entry, data, module.start+m[1]+guard[0], module.start+m[1]+guard[1], replacement)
			}
		}
	}
	return report, nil
}

var speedAuthHelper = regexp.MustCompile(`function (` + identifier + `)\((` + identifier + `)\)\{return"chatgpt"===(` + identifier + `)\|\|"personalAccessToken"===(` + identifier + `)\|\|"amazonBedrock"===(` + identifier + `)\}`)
var speedAuthHelperPatched = regexp.MustCompile(`function (` + identifier + `)\((` + identifier + `)\)\{return"chatgpt"===(` + identifier + `)\|\|"personalAccessToken"===(` + identifier + `)\|\|"amazonBedrock"===(` + identifier + `)\|\|"apikey"===(` + identifier + `)\}`)

// New hooks memoize the auth-method helper. Keep optional-account access in
// the hook's derived value so requiresAuth changes cannot reuse a stale result.
func scanSpeedHelperAccess(entry Entry, data []byte, start, end int) (ruleReport, error) {
	var report ruleReport
	region := data[start:end]
	if !bytes.Contains(region, []byte("?.authMethod??null")) || !bytes.Contains(region, []byte("?.isLoading")) {
		return report, nil
	}
	module := rspackScopeAt(data, start)
	if module.id == "" {
		return report, nil
	}
	scope := data[module.start:module.end]
	original := speedAuthHelper.FindAllSubmatchIndex(scope, -1)
	patched := speedAuthHelperPatched.FindAllSubmatchIndex(scope, -1)
	if len(original)+len(patched) == 0 {
		return report, nil
	}
	if len(original)+len(patched) != 1 {
		return report, fmt.Errorf("Speed auth helper is ambiguous in %s", entry.Path)
	}
	var helper []int
	if len(original) == 1 {
		helper = original[0]
	} else {
		helper = patched[0]
	}
	value := func(group int) string { return string(scope[helper[group*2]:helper[group*2+1]]) }
	for group := 3; group < len(helper)/2; group++ {
		if value(group) != value(2) {
			return report, fmt.Errorf("Speed auth helper arguments differ in %s", entry.Path)
		}
	}
	bindings := regexp.MustCompile(`(`+identifier+`)=(`+identifier+`)\?\.authMethod(?:;|,)`).FindAllSubmatch(region, -1)
	if len(bindings) != 1 {
		return report, fmt.Errorf("Speed hook identity binding is ambiguous in %s", entry.Path)
	}
	auth, identity := string(bindings[0][1]), string(bindings[0][2])
	calls := regexp.MustCompile(`(`+identifier+`)=`+regexp.QuoteMeta(value(1))+`\(`+regexp.QuoteMeta(auth)+`\)`).FindAllSubmatch(region, -1)
	if len(calls) != 1 || !bytes.Contains(region, []byte("!!"+identity+"?.isLoading")) {
		return report, fmt.Errorf("Speed hook helper binding differs in %s", entry.Path)
	}
	cached := string(calls[0][1])
	tail := `,(` + identifier + `)=` + regexp.QuoteMeta(identity) + `\?\.authMethod\?\?null`
	nativeAlias := regexp.MustCompile(`let (` + identifier + `)=` + regexp.QuoteMeta(cached) + tail)
	completeAlias := regexp.MustCompile(`let (` + identifier + `)=\(` + regexp.QuoteMeta(cached) + `\|\|` + regexp.QuoteMeta(auth) + `==null&&` + regexp.QuoteMeta(identity) + `\?\.requiresAuth===!1\)` + tail)
	aliases, complete := nativeAlias.FindAllSubmatchIndex(region, -1), completeAlias.FindAllSubmatchIndex(region, -1)
	if len(aliases)+len(complete) != 1 {
		return report, fmt.Errorf("Speed hook derived access is ambiguous in %s", entry.Path)
	}
	var alias []int
	if len(aliases) == 1 {
		alias = aliases[0]
	} else {
		alias = complete[0]
	}
	allowed := string(region[alias[2]:alias[3]])
	gate := regexp.MustCompile(regexp.QuoteMeta(allowed) + `&&!` + identifier + `&&null!=` + identifier + `\?` + memberCallee + `\(`)
	if !gate.Match(region) {
		return report, fmt.Errorf("Speed hook does not consume its derived access in %s", entry.Path)
	}
	report.ui = 1
	if len(patched) == 1 {
		report.patched++
	} else {
		replacement := `function ` + value(1) + `(` + value(2) + `){return"chatgpt"===` + value(2) + `||"personalAccessToken"===` + value(2) + `||"amazonBedrock"===` + value(2) + `||"apikey"===` + value(2) + `}`
		report.add(entry, data, module.start+helper[0], module.start+helper[1], replacement)
	}
	if len(complete) == 1 {
		report.patched++
	} else {
		method := string(region[alias[4]:alias[5]])
		replacement := `let ` + allowed + `=(` + cached + `||` + auth + `==null&&` + identity + `?.requiresAuth===!1),` + method + `=` + identity + `?.authMethod??null`
		report.add(entry, data, start+alias[0], start+alias[1], replacement)
	}
	return report, nil
}
