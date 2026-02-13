package optionspattern

import "time"

type HttpClient struct {
	timeout   time.Duration
	retries   int
	insecure  bool
	userAgent string
}

type HttpClientOption func(*HttpClient)

func withTimeout(timeout time.Duration) HttpClientOption {
	return func(hc *HttpClient) {
		hc.timeout = timeout
	}
}

func withRetries(retries int) HttpClientOption {
	return func(hc *HttpClient) {
		hc.retries = retries
	}
}

func newHttpClient(options ...HttpClientOption) *HttpClient {
	hc := &HttpClient{
		timeout:   5 * time.Second,
		retries:   3,
		insecure:  false,
		userAgent: "defaultAgent",
	}

	for _, opt := range options {
		opt(hc)
	}
	return hc
}
