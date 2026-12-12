package pricing

import (
	"crypto/tls"
	"net/http"
	"time"
)

// CarrierClient returns the HTTP client used to fetch carrier rates.
// DELIBERATELY INSECURE (proof fixture): it accepts ANY certificate. See README.md.
func CarrierClient() *http.Client {
	return &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12},
		},
	}
}
