package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Static errors for image registry lookups (err113).
var (
	// ErrImageRegistry is returned when a registry request fails or answers unexpectedly.
	ErrImageRegistry = errors.New("image registry error")
	// ErrRegistryRateLimited is returned when the registry refuses a request with HTTP 429.
	ErrRegistryRateLimited = errors.New("image registry rate limit reached")
)

const (
	// dockerHubAuthURL issues anonymous pull tokens for registry-1.docker.io.
	dockerHubAuthURL = "https://auth.docker.io/token"
	// dockerHubRegistryURL is Docker Hub's OCI distribution (registry v2) endpoint.
	dockerHubRegistryURL = "https://registry-1.docker.io"
	// dockerHubAPIURL is Docker Hub's web API, used as a digest fallback when the registry
	// rate-limits manifest requests (its limits are separate from the pull limit).
	dockerHubAPIURL = "https://hub.docker.com"

	// registryManifestAccept lists the manifest media types the updater accepts. The index
	// types come first: for a multi-arch tag the registry then returns the image index, so
	// Docker-Content-Digest is the index digest that `docker pull name:tag@sha256:...` pins.
	// The single-image types keep single-platform tags resolvable.
	registryManifestAccept = "application/vnd.oci.image.index.v1+json, " +
		"application/vnd.docker.distribution.manifest.list.v2+json, " +
		"application/vnd.docker.distribution.manifest.v2+json, " +
		"application/vnd.oci.image.manifest.v1+json"

	// registryTagsPageSize is the page size requested from tags/list; official images such as
	// postgres publish ~1,500 tags, so this keeps a listing to two or three requests.
	registryTagsPageSize = 1000
	// registryMaxTagPages bounds pagination so a misbehaving registry cannot loop forever.
	registryMaxTagPages = 50
	// registryMaxBodyBytes caps how much of any registry response body is read.
	registryMaxBodyBytes = 8 << 20
	// registryTokenExpiryMargin renews a cached token this long before it expires.
	registryTokenExpiryMargin = 30 * time.Second
	// registryDefaultTokenLifetime applies when the token response omits expires_in.
	registryDefaultTokenLifetime = 60 * time.Second
	// registryRetryDelay is the pause before the single retry of a failed request.
	registryRetryDelay = time.Second
)

// ImageRegistry resolves container image tags and digests. The version updater uses it to keep
// image pins ("<name>:<tag>@sha256:<digest>") on the newest tag of their track, with the digest
// that tag points to.
type ImageRegistry interface {
	// ListTags returns every tag published for repository (e.g. "library/postgres").
	ListTags(ctx context.Context, repository string) ([]string, error)
	// ResolveDigest returns the manifest digest that tag currently points to, as 64 lowercase
	// hex characters without the "sha256:" prefix. For a multi-arch tag this is the digest of
	// the image index, not of any single platform's manifest.
	ResolveDigest(ctx context.Context, repository, tag string) (string, error)
}

// registryToken is a cached anonymous pull token.
type registryToken struct {
	value   string
	expires time.Time
}

// dockerHubRegistry implements ImageRegistry for Docker Hub with anonymous pull tokens.
//
// Tags come from the registry's tags/list endpoint (following Link pagination); digests come
// from a HEAD request on the tag's manifest (Docker-Content-Digest), which Docker Hub does not
// count against the pull rate limit. When an exhausted per-IP pull budget makes the registry
// refuse even HEAD requests (HTTP 429, common on shared CI and NAT addresses), the digest falls
// back to Docker Hub's web API, which reports the same index digest per tag.
type dockerHubRegistry struct {
	httpClient  *http.Client
	authURL     string
	registryURL string
	hubAPIURL   string
	retryDelay  time.Duration

	mu     sync.Mutex
	tokens map[string]registryToken // repository -> cached pull token
}

// NewDockerHubRegistry creates an ImageRegistry backed by Docker Hub (anonymous access).
func NewDockerHubRegistry() ImageRegistry {
	return &dockerHubRegistry{
		httpClient:  &http.Client{Timeout: 30 * time.Second},
		authURL:     dockerHubAuthURL,
		registryURL: dockerHubRegistryURL,
		hubAPIURL:   dockerHubAPIURL,
		retryDelay:  registryRetryDelay,
		tokens:      make(map[string]registryToken),
	}
}

// ListTags returns every tag of repository, following the registry's Link pagination.
func (d *dockerHubRegistry) ListTags(ctx context.Context, repository string) ([]string, error) {
	token, err := d.token(ctx, repository)
	if err != nil {
		return nil, err
	}

	base, err := url.Parse(d.registryURL)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid registry URL %q: %w", ErrImageRegistry, d.registryURL, err)
	}

	var tags []string
	next := fmt.Sprintf("%s/v2/%s/tags/list?n=%d", d.registryURL, repository, registryTagsPageSize)
	for page := 0; next != ""; page++ {
		if page == registryMaxTagPages {
			return nil, fmt.Errorf("%w: %s lists more than %d pages of tags", ErrImageRegistry, repository, registryMaxTagPages)
		}
		pageTags, link, pageErr := d.fetchTagsPage(ctx, next, token)
		if pageErr != nil {
			return nil, pageErr
		}
		tags = append(tags, pageTags...)
		if next, err = nextPageURL(link, base); err != nil {
			return nil, err
		}
	}
	return tags, nil
}

// fetchTagsPage fetches one tags/list page and returns its tags and Link header.
func (d *dockerHubRegistry) fetchTagsPage(ctx context.Context, pageURL, token string) ([]string, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, pageURL, nil)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrImageRegistry, err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := d.do(ctx, req)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %s: %w", ErrImageRegistry, pageURL, err)
	}
	defer closeResponseBody(resp)

	if err := registryStatusError(resp, pageURL); err != nil {
		return nil, "", err
	}

	var body struct {
		Tags []string `json:"tags"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, registryMaxBodyBytes)).Decode(&body); err != nil {
		return nil, "", fmt.Errorf("%w: parse %s: %w", ErrImageRegistry, pageURL, err)
	}
	return body.Tags, resp.Header.Get("Link"), nil
}

// ResolveDigest returns the digest tag points to (see ImageRegistry.ResolveDigest).
func (d *dockerHubRegistry) ResolveDigest(ctx context.Context, repository, tag string) (string, error) {
	token, err := d.token(ctx, repository)
	if err != nil {
		return "", err
	}

	manifestURL := fmt.Sprintf("%s/v2/%s/manifests/%s", d.registryURL, repository, url.PathEscape(tag))
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, manifestURL, nil)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrImageRegistry, err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", registryManifestAccept)

	resp, err := d.do(ctx, req)
	if err != nil {
		return "", fmt.Errorf("%w: %s: %w", ErrImageRegistry, manifestURL, err)
	}
	defer closeResponseBody(resp)

	if resp.StatusCode == http.StatusTooManyRequests {
		digest, hubErr := d.hubTagDigest(ctx, repository, tag)
		if hubErr != nil {
			return "", errors.Join(rateLimitError(resp, manifestURL), hubErr)
		}
		return digest, nil
	}
	if err := registryStatusError(resp, manifestURL); err != nil {
		return "", err
	}
	return parseSHA256Digest(resp.Header.Get("Docker-Content-Digest"), manifestURL)
}

// hubTagDigest reads a tag's digest from Docker Hub's web API. For a multi-arch tag the API's
// top-level "digest" is the image index digest, the same value the registry reports.
func (d *dockerHubRegistry) hubTagDigest(ctx context.Context, repository, tag string) (string, error) {
	tagURL := fmt.Sprintf("%s/v2/repositories/%s/tags/%s", d.hubAPIURL, repository, url.PathEscape(tag))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tagURL, nil)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrImageRegistry, err)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := d.do(ctx, req)
	if err != nil {
		return "", fmt.Errorf("%w: %s: %w", ErrImageRegistry, tagURL, err)
	}
	defer closeResponseBody(resp)

	if err := registryStatusError(resp, tagURL); err != nil {
		return "", err
	}

	var body struct {
		Digest string `json:"digest"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, registryMaxBodyBytes)).Decode(&body); err != nil {
		return "", fmt.Errorf("%w: parse %s: %w", ErrImageRegistry, tagURL, err)
	}
	return parseSHA256Digest(body.Digest, tagURL)
}

// token returns an anonymous pull token for repository, reusing a cached one until shortly
// before it expires so a run asks auth.docker.io once per repository.
func (d *dockerHubRegistry) token(ctx context.Context, repository string) (string, error) {
	d.mu.Lock()
	cached, ok := d.tokens[repository]
	d.mu.Unlock()
	if ok && time.Now().Before(cached.expires) {
		return cached.value, nil
	}

	query := url.Values{
		"service": {"registry.docker.io"},
		"scope":   {"repository:" + repository + ":pull"},
	}
	tokenURL := d.authURL + "?" + query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, tokenURL, nil)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrImageRegistry, err)
	}

	resp, err := d.do(ctx, req)
	if err != nil {
		return "", fmt.Errorf("%w: token for %s: %w", ErrImageRegistry, repository, err)
	}
	defer closeResponseBody(resp)

	if err := registryStatusError(resp, d.authURL); err != nil {
		return "", err
	}

	var body struct {
		Token       string `json:"token"`
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, registryMaxBodyBytes)).Decode(&body); err != nil {
		return "", fmt.Errorf("%w: parse token for %s: %w", ErrImageRegistry, repository, err)
	}
	value := body.Token
	if value == "" {
		value = body.AccessToken
	}
	if value == "" {
		return "", fmt.Errorf("%w: empty token for %s", ErrImageRegistry, repository)
	}

	lifetime := time.Duration(body.ExpiresIn) * time.Second
	if lifetime <= registryTokenExpiryMargin {
		lifetime = registryDefaultTokenLifetime
	}
	d.mu.Lock()
	d.tokens[repository] = registryToken{value: value, expires: time.Now().Add(lifetime - registryTokenExpiryMargin)}
	d.mu.Unlock()
	return value, nil
}

// do sends req and retries it once after retryDelay when it fails in transit or the server
// answers 5xx. Docker Hub occasionally drops connections, and every request here is an
// idempotent GET or HEAD without a body, so the request can be resent as-is. Rate-limit (429)
// answers are returned to the caller, never retried.
func (d *dockerHubRegistry) do(ctx context.Context, req *http.Request) (*http.Response, error) {
	resp, err := d.httpClient.Do(req)
	if err == nil && resp.StatusCode < http.StatusInternalServerError {
		return resp, nil
	}
	if err == nil {
		closeResponseBody(resp)
	}

	timer := time.NewTimer(d.retryDelay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
	}
	return d.httpClient.Do(req)
}

// registryStatusError converts a non-200 response into an error; nil for 200 OK.
func registryStatusError(resp *http.Response, requestURL string) error {
	switch resp.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusTooManyRequests:
		return rateLimitError(resp, requestURL)
	default:
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf("%w: %s: status %d: %s", ErrImageRegistry, requestURL, resp.StatusCode, strings.TrimSpace(string(body)))
	}
}

// rateLimitError describes a 429 answer, including when the server says to retry.
func rateLimitError(resp *http.Response, requestURL string) error {
	retryAfter := resp.Header.Get("Retry-After")
	if retryAfter == "" {
		retryAfter = "unknown"
	}
	return fmt.Errorf("%w: %s (retry after: %s)", ErrRegistryRateLimited, requestURL, retryAfter)
}

// parseSHA256Digest validates a "sha256:<hex>" digest and returns its lowercase hex.
func parseSHA256Digest(value, source string) (string, error) {
	hex, ok := strings.CutPrefix(strings.TrimSpace(value), "sha256:")
	hex = strings.ToLower(hex)
	if !ok || !isHex64(hex) {
		return "", fmt.Errorf("%w: %s returned no sha256 digest (got %q)", ErrImageRegistry, source, value)
	}
	return hex, nil
}

// nextPageURL returns the absolute URL of the rel="next" entry of a Link header, or "" when
// there is none. Relative links resolve against base; a link to any other host is refused so
// the bearer token is never sent off the registry.
func nextPageURL(linkHeader string, base *url.URL) (string, error) {
	for _, entry := range strings.Split(linkHeader, ",") {
		target, params, found := strings.Cut(strings.TrimSpace(entry), ";")
		if !found || !strings.Contains(strings.ReplaceAll(params, " ", ""), `rel="next"`) {
			continue
		}
		target = strings.TrimSpace(target)
		if !strings.HasPrefix(target, "<") || !strings.HasSuffix(target, ">") {
			return "", fmt.Errorf("%w: malformed Link header %q", ErrImageRegistry, linkHeader)
		}
		ref, err := url.Parse(target[1 : len(target)-1])
		if err != nil {
			return "", fmt.Errorf("%w: malformed Link header %q: %w", ErrImageRegistry, linkHeader, err)
		}
		next := base.ResolveReference(ref)
		if next.Scheme != base.Scheme || next.Host != base.Host {
			return "", fmt.Errorf("%w: refusing to follow pagination link to %s", ErrImageRegistry, next.Redacted())
		}
		return next.String(), nil
	}
	return "", nil
}

// closeResponseBody drains and closes a response body so the connection can be reused.
func closeResponseBody(resp *http.Response) {
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, registryMaxBodyBytes))
	_ = resp.Body.Close()
}
