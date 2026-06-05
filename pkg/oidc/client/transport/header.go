package transport

import "net/http"

// WithHeader is a RoundTripper that adds custom headers to each request.
//
// Token retrievel fails when an auth code has been retrieved using Azure AD
// Single Page Application due to the missing "Origin" header for CORS
// validation.
// https://github.com/int128/kubelogin/issues/1048
type WithHeader struct {
	Base           http.RoundTripper
	RequestHeaders map[string]string
}

func (t *WithHeader) RoundTrip(req *http.Request) (*http.Response, error) {
	// Default to negotiating JSON responses. Some proxies (e.g. Cloudflare Zero
	// Trust) and WAFs return HTML error pages or opportunistic browser challenges
	// when they cannot tell the caller is a programmatic client. Advertising a
	// JSON Accept header coaxes well-behaved errors that are parseable in logs.
	// Set before applying RequestHeaders so an explicitly configured Accept wins.
	if req.Header.Get("Accept") == "" {
		req.Header.Set("Accept", "application/json")
	}
	for key, value := range t.RequestHeaders {
		req.Header.Set(key, value)
	}
	return t.Base.RoundTrip(req)
}
