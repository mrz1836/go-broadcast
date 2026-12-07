package main

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errConnectionReset = errors.New("connection reset by peer")

// newStubRegistry builds a dockerHubRegistry whose HTTP traffic is served entirely by rt, with
// no retry delay, so registry behavior can be exercised offline and deterministically.
func newStubRegistry(rt roundTripFunc) *dockerHubRegistry {
	return &dockerHubRegistry{
		httpClient:  &http.Client{Transport: rt},
		authURL:     dockerHubAuthURL,
		registryURL: dockerHubRegistryURL,
		hubAPIURL:   dockerHubAPIURL,
		tokens:      make(map[string]registryToken),
	}
}

// registryStub routes stubbed requests by host and path and records what it served.
type registryStub struct {
	mu         sync.Mutex
	tokenCalls int
	requests   []*http.Request
	handle     func(req *http.Request) *http.Response // registry and hub requests
}

func (s *registryStub) roundTrip(req *http.Request) (*http.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, req)
	if req.URL.Host == "auth.docker.io" {
		s.tokenCalls++
		return textResponse(http.StatusOK, `{"token":"stub-token","expires_in":300}`), nil
	}
	return s.handle(req), nil
}

func headerResponse(status int, header http.Header) *http.Response {
	resp := textResponse(status, "")
	for k, v := range header {
		resp.Header[k] = v
	}
	return resp
}

func TestDockerHubRegistryListTags(t *testing.T) {
	t.Run("follows Link pagination and reuses the pull token", func(t *testing.T) {
		stub := &registryStub{handle: func(req *http.Request) *http.Response {
			switch req.URL.Query().Get("last") {
			case "":
				resp := textResponse(http.StatusOK, `{"name":"library/postgres","tags":["17.2","18.6"]}`)
				resp.Header.Set("Link", `</v2/library/postgres/tags/list?last=18.6&n=1000>; rel="next"`)
				return resp
			case "18.6":
				return textResponse(http.StatusOK, `{"name":"library/postgres","tags":["18.7","18.8"]}`)
			}
			return textResponse(http.StatusNotFound, "unexpected page")
		}}
		registry := newStubRegistry(stub.roundTrip)

		tags, err := registry.ListTags(t.Context(), "library/postgres")
		require.NoError(t, err)
		assert.Equal(t, []string{"17.2", "18.6", "18.7", "18.8"}, tags)

		_, err = registry.ListTags(t.Context(), "library/postgres")
		require.NoError(t, err)
		assert.Equal(t, 1, stub.tokenCalls, "the cached token must be reused within its lifetime")

		first := stub.requests[1]
		assert.Equal(t, "https://registry-1.docker.io/v2/library/postgres/tags/list?n=1000", first.URL.String())
		assert.Equal(t, "Bearer stub-token", first.Header.Get("Authorization"))
		tokenURL := stub.requests[0].URL
		assert.Equal(t, "repository:library/postgres:pull", tokenURL.Query().Get("scope"))
		assert.Equal(t, "registry.docker.io", tokenURL.Query().Get("service"))
	})

	t.Run("refuses a pagination link to another host", func(t *testing.T) {
		stub := &registryStub{handle: func(_ *http.Request) *http.Response {
			resp := textResponse(http.StatusOK, `{"tags":["18.7"]}`)
			resp.Header.Set("Link", `<https://evil.example.com/v2/library/postgres/tags/list?last=18.7>; rel="next"`)
			return resp
		}}
		_, err := newStubRegistry(stub.roundTrip).ListTags(t.Context(), "library/postgres")
		require.ErrorIs(t, err, ErrImageRegistry)
		assert.Contains(t, err.Error(), "refusing to follow")
	})

	t.Run("rate limit is reported distinctly", func(t *testing.T) {
		stub := &registryStub{handle: func(_ *http.Request) *http.Response {
			return headerResponse(http.StatusTooManyRequests, http.Header{"Retry-After": {"60"}})
		}}
		_, err := newStubRegistry(stub.roundTrip).ListTags(t.Context(), "library/postgres")
		require.ErrorIs(t, err, ErrRegistryRateLimited)
		assert.Contains(t, err.Error(), "retry after: 60")
	})

	t.Run("unexpected status is an error", func(t *testing.T) {
		stub := &registryStub{handle: func(_ *http.Request) *http.Response {
			return textResponse(http.StatusNotFound, `{"errors":[{"code":"NAME_UNKNOWN"}]}`)
		}}
		_, err := newStubRegistry(stub.roundTrip).ListTags(t.Context(), "library/nope")
		require.ErrorIs(t, err, ErrImageRegistry)
		assert.Contains(t, err.Error(), "status 404")
	})

	t.Run("malformed tag list is an error", func(t *testing.T) {
		stub := &registryStub{handle: func(_ *http.Request) *http.Response {
			return textResponse(http.StatusOK, `not json`)
		}}
		_, err := newStubRegistry(stub.roundTrip).ListTags(t.Context(), "library/postgres")
		require.ErrorIs(t, err, ErrImageRegistry)
	})
}

func TestDockerHubRegistryResolveDigest(t *testing.T) {
	indexDigest := hexDigest("a")

	t.Run("reads Docker-Content-Digest from a HEAD that accepts image indexes", func(t *testing.T) {
		var manifestReq *http.Request
		stub := &registryStub{handle: func(req *http.Request) *http.Response {
			manifestReq = req
			return headerResponse(http.StatusOK, http.Header{"Docker-Content-Digest": {"sha256:" + indexDigest}})
		}}

		digest, err := newStubRegistry(stub.roundTrip).ResolveDigest(t.Context(), "library/redis", "7.4.12-alpine")
		require.NoError(t, err)
		assert.Equal(t, indexDigest, digest)

		require.NotNil(t, manifestReq)
		assert.Equal(t, http.MethodHead, manifestReq.Method, "HEAD does not count against the pull limit")
		assert.Equal(t, "https://registry-1.docker.io/v2/library/redis/manifests/7.4.12-alpine", manifestReq.URL.String())
		accept := manifestReq.Header.Get("Accept")
		assert.True(t, strings.HasPrefix(accept, "application/vnd.oci.image.index.v1+json"), "index types first: %s", accept)
		assert.Contains(t, accept, "application/vnd.docker.distribution.manifest.list.v2+json")
		assert.Equal(t, "Bearer stub-token", manifestReq.Header.Get("Authorization"))
	})

	t.Run("falls back to the Hub API when the registry rate-limits", func(t *testing.T) {
		stub := &registryStub{handle: func(req *http.Request) *http.Response {
			if req.URL.Host == "hub.docker.com" {
				assert.Equal(t, "/v2/repositories/library/postgres/tags/18.7", req.URL.Path)
				return textResponse(http.StatusOK, `{"name":"18.7","digest":"sha256:`+indexDigest+`","media_type":"application/vnd.oci.image.index.v1+json"}`)
			}
			return headerResponse(http.StatusTooManyRequests, nil)
		}}

		digest, err := newStubRegistry(stub.roundTrip).ResolveDigest(t.Context(), "library/postgres", "18.7")
		require.NoError(t, err)
		assert.Equal(t, indexDigest, digest)
	})

	t.Run("rate limit with a failing fallback is an error", func(t *testing.T) {
		stub := &registryStub{handle: func(req *http.Request) *http.Response {
			if req.URL.Host == "hub.docker.com" {
				return textResponse(http.StatusInternalServerError, "down")
			}
			return headerResponse(http.StatusTooManyRequests, nil)
		}}

		_, err := newStubRegistry(stub.roundTrip).ResolveDigest(t.Context(), "library/postgres", "18.7")
		require.ErrorIs(t, err, ErrRegistryRateLimited)
		require.ErrorIs(t, err, ErrImageRegistry)
	})

	t.Run("missing or malformed digest header is an error", func(t *testing.T) {
		for _, header := range []string{"", "sha512:abc", "sha256:not-hex"} {
			stub := &registryStub{handle: func(_ *http.Request) *http.Response {
				return headerResponse(http.StatusOK, http.Header{"Docker-Content-Digest": {header}})
			}}
			_, err := newStubRegistry(stub.roundTrip).ResolveDigest(t.Context(), "library/busybox", "1.38.0")
			require.ErrorIs(t, err, ErrImageRegistry, "header %q", header)
		}
	})

	t.Run("unknown tag is an error", func(t *testing.T) {
		stub := &registryStub{handle: func(_ *http.Request) *http.Response {
			return textResponse(http.StatusNotFound, "")
		}}
		_, err := newStubRegistry(stub.roundTrip).ResolveDigest(t.Context(), "library/busybox", "9.9.9")
		require.ErrorIs(t, err, ErrImageRegistry)
	})

	t.Run("retries once after a dropped connection", func(t *testing.T) {
		attempts := 0
		registry := newStubRegistry(func(req *http.Request) (*http.Response, error) {
			if req.URL.Host == "auth.docker.io" {
				return textResponse(http.StatusOK, `{"token":"t"}`), nil
			}
			attempts++
			if attempts == 1 {
				return nil, errConnectionReset
			}
			return headerResponse(http.StatusOK, http.Header{"Docker-Content-Digest": {"sha256:" + indexDigest}}), nil
		})

		digest, err := registry.ResolveDigest(t.Context(), "library/busybox", "1.38.0")
		require.NoError(t, err)
		assert.Equal(t, indexDigest, digest)
		assert.Equal(t, 2, attempts)
	})

	t.Run("token failures are errors", func(t *testing.T) {
		tests := []struct {
			name    string
			status  int
			body    string
			wantErr error
		}{
			{"unauthorized", http.StatusUnauthorized, "denied", ErrImageRegistry},
			{"rate limited", http.StatusTooManyRequests, "", ErrRegistryRateLimited},
			{"empty token", http.StatusOK, `{}`, ErrImageRegistry},
			{"malformed body", http.StatusOK, `{`, ErrImageRegistry},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				registry := newStubRegistry(func(_ *http.Request) (*http.Response, error) {
					return textResponse(tt.status, tt.body), nil
				})
				_, err := registry.ResolveDigest(t.Context(), "library/busybox", "1.38.0")
				require.ErrorIs(t, err, tt.wantErr)
			})
		}
	})
}

func TestNextPageURL(t *testing.T) {
	base, err := url.Parse(dockerHubRegistryURL)
	require.NoError(t, err)

	tests := []struct {
		name    string
		header  string
		want    string
		wantErr bool
	}{
		{"no header", "", "", false},
		{"relative next link", `</v2/library/redis/tags/list?last=7.4&n=1000>; rel="next"`, "https://registry-1.docker.io/v2/library/redis/tags/list?last=7.4&n=1000", false},
		{"absolute next link on the registry", `<https://registry-1.docker.io/v2/x/tags/list?last=a>; rel="next"`, "https://registry-1.docker.io/v2/x/tags/list?last=a", false},
		{"only a prev link", `</v2/x/tags/list?last=a>; rel="prev"`, "", false},
		{"next among several links", `</v2/x/tags/list?last=a>; rel="prev", </v2/x/tags/list?last=b>; rel="next"`, "https://registry-1.docker.io/v2/x/tags/list?last=b", false},
		{"off-host link", `<https://example.com/v2/x>; rel="next"`, "", true},
		{"malformed link", `/v2/x; rel="next"`, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := nextPageURL(tt.header, base)
			if tt.wantErr {
				require.ErrorIs(t, err, ErrImageRegistry)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDockerHubRegistryIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}

	registry := NewDockerHubRegistry()
	tags, err := registry.ListTags(t.Context(), "library/busybox")
	if err != nil {
		t.Logf("Network error (expected in some envs): %v", err)
		return
	}
	assert.Contains(t, tags, "1.37.0")

	digest, err := registry.ResolveDigest(t.Context(), "library/busybox", "1.37.0")
	if err != nil {
		t.Logf("Network error (expected in some envs): %v", err)
		return
	}
	assert.True(t, isHex64(digest), "digest must be 64 lowercase hex chars, got %q", digest)
}
