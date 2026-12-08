package openaiwire

import "github.com/tidwall/gjson"

// codexCallOutputNamesTool reports whether input holds a function_call_output
// that names a tool. Every bootstrap candidate does and an ordinary call output
// carries only call_id and output, so one raw scan spares the uniqueness walk
// and the full decode for every other request.
func codexCallOutputNamesTool(body []byte) bool {
	found := false
	rawJSONView(body).Get("input").ForEach(func(_, item gjson.Result) bool {
		found = item.Get("type").String() == "function_call_output" && item.Get("name").Exists()
		return !found
	})
	return found
}
