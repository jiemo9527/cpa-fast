package main

/*
#include <stdlib.h>
#include <stdint.h>
typedef struct { void* ptr; size_t len; } Buffer;
typedef struct { uint32_t version; int (*call)(char*,uint8_t*,size_t,Buffer*); void (*release)(void*,size_t); void (*stop)(void); } API;
extern int invoke(char*,uint8_t*,size_t,Buffer*);
extern void releaseBuffer(void*,size_t);
extern void stopPlugin(void);
static inline void setup(API *p){p->version=1;p->call=invoke;p->release=releaseBuffer;p->stop=stopPlugin;}
*/
import "C"
import (
	"encoding/json"

	"unsafe"
)

func main() {}

//export cliproxy_plugin_init
func cliproxy_plugin_init(host unsafe.Pointer, p *C.API) C.int {
	if host == nil || p == nil {
		return 1
	}
	C.setup(p)
	return 0
}

//export releaseBuffer
func releaseBuffer(p unsafe.Pointer, n C.size_t) { C.free(p) }

//export stopPlugin
func stopPlugin() {}

//export invoke
func invoke(method *C.char, data *C.uint8_t, n C.size_t, out *C.Buffer) (rc C.int) {
	if out == nil {
		return 1
	}
	out.ptr = nil
	out.len = 0
	defer func() {
		if recover() != nil {
			rc = 1
		}
	}()
	if method == nil || n > 256<<20 || (n != 0 && data == nil) {
		return 1
	}
	result := dispatch(C.GoString(method), C.GoBytes(unsafe.Pointer(data), C.int(n)))
	b, err := json.Marshal(obj{"ok": true, "result": result})
	if err != nil || result == nil {
		return 1
	}
	out.ptr = C.CBytes(b)
	out.len = C.size_t(len(b))
	return 0
}

type obj = map[string]any

func dispatch(m string, b []byte) any {
	switch m {
	case "plugin.register", "plugin.reconfigure":
		return obj{"schema_version": 16, "metadata": obj{"Name": "cpa-fast", "Version": "0.4.0", "Author": "jiemo9527", "GitHubRepository": "https://github.com/jiemo9527/cpa-fast"}, "capabilities": obj{"response_stream_interceptor": true, "stream_chunk_omit_request_bodies_on_header_init": true, "usage_plugin": true, "management_api": true, "request_interceptor": true, "request_interceptor_omit_body_before": true}}
	case "response.intercept_stream_chunk":
		observe(b)
		return obj{}
	case "usage.handle":
		record(b)
		return obj{}
	case "management.register":
		return obj{"routes": []obj{{"Method": "GET", "Path": api}}, "resources": []obj{{"Path": page, "Menu": "Fast 诊断", "Description": "检查 Codex 出站和上游档位"}}}
	case "management.handle":
		return handle(b)
	case "request.intercept_before":
		return obj{}
	case "request.intercept_after":
		var r request
		if json.Unmarshal(b, &r) != nil {
			return nil
		}
		if r.ToFormat == "codex" {
			remember(r.RequestID, r.TraceID)
		}
		if data := apply(r); data != nil {
			return obj{"Body": data}
		}
		return obj{}
	}
	return nil
}
