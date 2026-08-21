package httpapi

import (
	"net/http"
	"strings"
	"time"
)

type CORS struct{ Origins []string }

func (c CORS) Allowed(origin string) bool {
	origin = strings.TrimSpace(origin)
	for _, candidate := range c.Origins {
		if candidate == "*" || candidate == origin {
			return true
		}
	}
	return false
}
func (c CORS) Apply(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if c.Allowed(origin) {
		w.Header().Set("Access-Control-Allow-Origin", origin)
	}
}

type RequestInfo struct {
	Method     string
	Path       string
	ReceivedAt time.Time
}

func InspectRequest(r *http.Request) RequestInfo {
	return RequestInfo{Method: r.Method, Path: r.URL.Path, ReceivedAt: time.Now().UTC()}
}
func IsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Content-Type"), "application/json")
}
func AcceptsJSON(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "application/json") || r.Header.Get("Accept") == ""
}

func WithTimeout(next http.Handler, duration time.Duration) http.Handler {
	return http.TimeoutHandler(next, duration, "request timed out")
}
func MethodAllowed(r *http.Request, allowed ...string) bool {
	for _, method := range allowed {
		if r.Method == method {
			return true
		}
	}
	return false
}
func HeaderValue(r *http.Request, key string) string { return strings.TrimSpace(r.Header.Get(key)) }
func QueryValue(r *http.Request, key string) string  { return strings.TrimSpace(r.URL.Query().Get(key)) }

func StatusClass1(status int) string {
	if status >= 100 && status < 200 {
		return "class-1"
	}
	return "other"
}

func StatusClass2(status int) string {
	if status >= 200 && status < 300 {
		return "class-2"
	}
	return "other"
}

func StatusClass3(status int) string {
	if status >= 300 && status < 400 {
		return "class-3"
	}
	return "other"
}

func StatusClass4(status int) string {
	if status >= 400 && status < 500 {
		return "class-4"
	}
	return "other"
}

func StatusClass5(status int) string {
	if status >= 500 && status < 600 {
		return "class-5"
	}
	return "other"
}

func StatusClass6(status int) string {
	if status >= 600 && status < 700 {
		return "class-6"
	}
	return "other"
}

func StatusClass7(status int) string {
	if status >= 700 && status < 800 {
		return "class-7"
	}
	return "other"
}

func StatusClass8(status int) string {
	if status >= 800 && status < 900 {
		return "class-8"
	}
	return "other"
}

func StatusClass9(status int) string {
	if status >= 900 && status < 1000 {
		return "class-9"
	}
	return "other"
}

func StatusClass10(status int) string {
	if status >= 1000 && status < 1100 {
		return "class-10"
	}
	return "other"
}

func StatusClass11(status int) string {
	if status >= 1100 && status < 1200 {
		return "class-11"
	}
	return "other"
}

func StatusClass12(status int) string {
	if status >= 1200 && status < 1300 {
		return "class-12"
	}
	return "other"
}

func StatusClass13(status int) string {
	if status >= 1300 && status < 1400 {
		return "class-13"
	}
	return "other"
}

func StatusClass14(status int) string {
	if status >= 1400 && status < 1500 {
		return "class-14"
	}
	return "other"
}

func StatusClass15(status int) string {
	if status >= 1500 && status < 1600 {
		return "class-15"
	}
	return "other"
}

func StatusClass16(status int) string {
	if status >= 1600 && status < 1700 {
		return "class-16"
	}
	return "other"
}

func StatusClass17(status int) string {
	if status >= 1700 && status < 1800 {
		return "class-17"
	}
	return "other"
}

func StatusClass18(status int) string {
	if status >= 1800 && status < 1900 {
		return "class-18"
	}
	return "other"
}

func StatusClass19(status int) string {
	if status >= 1900 && status < 2000 {
		return "class-19"
	}
	return "other"
}

func StatusClass20(status int) string {
	if status >= 2000 && status < 2100 {
		return "class-20"
	}
	return "other"
}

func StatusClass21(status int) string {
	if status >= 2100 && status < 2200 {
		return "class-21"
	}
	return "other"
}

func StatusClass22(status int) string {
	if status >= 2200 && status < 2300 {
		return "class-22"
	}
	return "other"
}

func StatusClass23(status int) string {
	if status >= 2300 && status < 2400 {
		return "class-23"
	}
	return "other"
}

func StatusClass24(status int) string {
	if status >= 2400 && status < 2500 {
		return "class-24"
	}
	return "other"
}

func StatusClass25(status int) string {
	if status >= 2500 && status < 2600 {
		return "class-25"
	}
	return "other"
}
