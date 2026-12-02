package gogen

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type oKV struct {
	key string
	val any
}

func findOKV(list []oKV, k string) any {
	for _, item := range list {
		if item.key == k {
			return item.val
		}
	}
	return nil
}

func decodeOrdered(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if d, ok := tok.(json.Delim); ok {
		switch d {
		case '{':
			var items []oKV
			for dec.More() {
				kTok, err := dec.Token()
				if err != nil {
					return nil, err
				}
				val, err := decodeOrdered(dec)
				if err != nil {
					return nil, err
				}
				items = append(items, oKV{key: kTok.(string), val: val})
			}
			_, _ = dec.Token()
			return items, nil
		case '[':
			var arr []any
			for dec.More() {
				val, err := decodeOrdered(dec)
				if err != nil {
					return nil, err
				}
				arr = append(arr, val)
			}
			_, _ = dec.Token()
			return arr, nil
		}
	}
	return tok, nil
}

func parseOrderedFiles(files []struct{ stem, path string }) (map[string]richDef, map[string]bool, error) {
	defs := map[string]richDef{}
	openStrings := map[string]bool{}
	for _, f := range files {
		rawBytes, err := os.ReadFile(f.path)
		if err != nil {
			return nil, nil, err
		}
		var doc map[string]any
		if err := json.Unmarshal(rawBytes, &doc); err != nil {
			return nil, nil, err
		}
		ordTree, err := decodeOrdered(json.NewDecoder(strings.NewReader(string(rawBytes))))
		if err != nil {
			return nil, nil, err
		}
		defsOKV, _ := findOKV(ordTree.([]oKV), "$defs").([]oKV)
		dMap, _ := doc["$defs"].(map[string]any)
		for _, item := range defsOKV {
			name := item.key
			if _, dup := defs[name]; dup {
				return nil, nil, fmt.Errorf("duplicate definition %s", name)
			}
			sm, _ := dMap[name].(map[string]any)
			if sm["type"] == "string" && sm["enum"] == nil {
				openStrings[name] = true
			}
			dFields, _ := item.val.([]oKV)
			req := map[string]bool{}
			if rArr, ok := sm["required"].([]any); ok {
				for _, rv := range rArr {
					if rs, ok := rv.(string); ok {
						req[rs] = true
					}
				}
			}
			var props []orderedProp
			if pList, ok := findOKV(dFields, "properties").([]oKV); ok {
				pm, _ := sm["properties"].(map[string]any)
				for _, pk := range pList {
					if ps, ok := pm[pk.key].(map[string]any); ok {
						props = append(props, orderedProp{name: pk.key, schema: ps})
					}
				}
			}
			defs[name] = richDef{stem: f.stem, raw: sm, props: props, req: req}
		}
		// Stash inline allOf property order onto schema raw map with synthetic key
		for _, item := range defsOKV {
			dFields, _ := item.val.([]oKV)
			if allOfVal, ok := findOKV(dFields, "allOf").([]any); ok {
				var inlineOrder []string
				for _, elem := range allOfVal {
					if obj, ok := elem.([]oKV); ok {
						if pList, ok := findOKV(obj, "properties").([]oKV); ok {
							for _, pk := range pList {
								inlineOrder = append(inlineOrder, pk.key)
							}
						}
					}
				}
				defs[item.key].raw["__inlineOrder"] = inlineOrder
			}
		}
	}
	return defs, openStrings, nil
}

func flattenRich(name string, schema map[string]any, defs map[string]richDef) ([]orderedProp, map[string]bool) {
	if schema["allOf"] == nil {
		d := defs[name]
		return d.props, d.req
	}
	merged := map[string]map[string]any{}
	var order []string
	req := map[string]bool{}
	allOfSlice, _ := schema["allOf"].([]any)
	for _, rawPart := range allOfSlice {
		part, _ := rawPart.(map[string]any)
		var pProps []orderedProp
		var pReq map[string]bool
		if ref, ok := part["$ref"].(string); ok {
			rn := ref[strings.LastIndex(ref, "/")+1:]
			pProps, pReq = flattenRich(rn, defs[rn].raw, defs)
		} else {
			pm, _ := part["properties"].(map[string]any)
			pReq = map[string]bool{}
			if rArr, ok := part["required"].([]any); ok {
				for _, rv := range rArr {
					if rs, ok := rv.(string); ok {
						pReq[rs] = true
					}
				}
			}
			inlineOrd, _ := schema["__inlineOrder"].([]string)
			for _, pk := range inlineOrd {
				if ps, ok := pm[pk].(map[string]any); ok {
					pProps = append(pProps, orderedProp{name: pk, schema: ps})
				}
			}
		}
		for _, pi := range pProps {
			if _, exists := merged[pi.name]; !exists {
				order = append(order, pi.name)
			}
			merged[pi.name] = pi.schema
		}
		for rk := range pReq {
			req[rk] = true
		}
	}
	var out []orderedProp
	for _, pk := range order {
		out = append(out, orderedProp{name: pk, schema: merged[pk]})
	}
	return out, req
}
