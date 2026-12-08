package openapi

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestOpenAPIPathParamsExistInTemplate contracts#46 机械守卫：
// OpenAPI 中所有声明为 in:"path" 的参数，其 {name} 占位符必须出现在对应的路径模板里，
// 防止像 /share/select/ 声明 path 参数 code 却无 {code} 导致按契约调用必 404。
func TestOpenAPIPathParamsExistInTemplate(t *testing.T) {
	var doc struct {
		Paths map[string]map[string]struct {
			Parameters []struct {
				Name string `json:"name"`
				In   string `json:"in"`
			} `json:"parameters"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(Spec, &doc); err != nil {
		t.Fatalf("解析内嵌 openapi.json 失败: %v", err)
	}
	if len(doc.Paths) == 0 {
		t.Fatal("openapi.json paths 为空")
	}
	for pathTmpl, methods := range doc.Paths {
		for method, op := range methods {
			for _, p := range op.Parameters {
				if p.In != "path" {
					continue
				}
				placeholder := "{" + p.Name + "}"
				if !strings.Contains(pathTmpl, placeholder) {
					t.Errorf("%s %s 声明了 path 参数 %q，但路径模板缺少 %s（contracts#46）",
						strings.ToUpper(method), pathTmpl, p.Name, placeholder)
				}
			}
		}
	}
	// 专项回归：GET /share/select/ 的 code 必须是 query 参数
	getOp, ok := doc.Paths["/share/select/"]["get"]
	if !ok {
		t.Fatal("openapi.json 缺少 GET /share/select/")
	}
	foundQueryCode := false
	for _, p := range getOp.Parameters {
		if p.Name == "code" && p.In == "query" {
			foundQueryCode = true
		}
	}
	if !foundQueryCode {
		t.Fatalf("GET /share/select/ 的 code 必须声明为 in:query，实际参数: %+v", getOp.Parameters)
	}
}
