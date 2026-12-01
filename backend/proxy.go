// The proxy sits in front of the real API.
// Every call goes through it, so it can see who calls what.
package main

import (
	"net/http"
	"net/http/httputil"
	"net/url"
)

// newProxy makes a handler that sends every request on to target.
// target is the address of the real API, for example "http://localhost:9000".
func newProxy(target string) (http.Handler, error) {
	targetURL, err := url.Parse(target)
	if err != nil {
		return nil, err
	}
	// Go has a ready-made reverse proxy. It copies the request to the
	// real API and copies the answer back to the caller.
	return httputil.NewSingleHostReverseProxy(targetURL), nil
}