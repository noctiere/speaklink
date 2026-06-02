package platform_transport_http_middleware

import "net/http"

type basicWriter struct {
	http.ResponseWriter
	code        int
	wroteHeader bool
}

type WrapResponseWriter interface {
	http.ResponseWriter
	Status() int
	Unwrap() http.ResponseWriter
}

func NewWrapResponseWriter(w http.ResponseWriter) WrapResponseWriter {
	bw := basicWriter{ResponseWriter: w}
	return &bw
}

func (b *basicWriter) WriteHeader(code int) {
	if !b.wroteHeader {
		b.code = code
		b.wroteHeader = true
		b.ResponseWriter.WriteHeader(code)
	}
}

func (b *basicWriter) Status() int {
	return b.code
}

func (b *basicWriter) Unwrap() http.ResponseWriter {
	return b.ResponseWriter
}
