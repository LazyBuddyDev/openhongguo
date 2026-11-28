package httptransport

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/beilunyang/openhongguo/sdk"
)

type oversizedRoundTripper struct{}

func (oversizedRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(strings.Repeat(" ", (8<<20)-2) + "{}EXTRA"))}, nil
}
func TestTransportRejectsOversizedBodyBeforeSDKDecoding(t *testing.T) {
	tr := New()
	tr.client.Transport = oversizedRoundTripper{}
	_, err := tr.Do(context.Background(), &sdk.Request{Method: http.MethodGet, URL: "https://example.invalid/"})
	if !errors.Is(err, sdk.ErrTransport) {
		t.Fatalf("oversized transport must fail: %v", err)
	}
}

func TestTransportRefusesCredentialHeaders(t *testing.T) {
	tr := New()
	_, err := tr.Do(context.Background(), &sdk.Request{
		Method: http.MethodGet, URL: "http://127.0.0.1/unused",
		Headers: map[string]string{"Cookie": "session=nope"},
	})
	if !errors.Is(err, sdk.ErrAuthenticationRequired) {
		t.Fatalf("err = %v", err)
	}
}

func TestTransportAllowsAnonymousGuestCookie(t *testing.T) {
	tr := New()
	_, err := tr.Do(context.Background(), &sdk.Request{
		Method: http.MethodGet, URL: "http://127.0.0.1:1/unused",
		Headers: map[string]string{"Cookie": "passport_csrf_token=; passport_csrf_token_default=; store-region=cn; store-region-src=did; install_id=1; ttreq=abc"},
	})
	if errors.Is(err, sdk.ErrAuthenticationRequired) {
		t.Fatal("guest cookie refused")
	}
}
