// Package testregistry provides a minimal fake container registry (Registry HTTP API v2)
// to test code working with registries without network access.
package testregistry

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
)

const (
	tokenPath    = "/service/token"
	tokenService = "test-registry"
	validToken   = "test-token"
)

// Registry is a fake registry serving the tags and manifests of a single repository.
type Registry struct {
	server           *httptest.Server
	repository       string
	manifests        map[string]string
	maxPageSize      int
	omitDigestHeader atomic.Bool
	requireBearer    atomic.Bool
	requireBasic     atomic.Bool
	denyTokens       atomic.Bool
	tokenRequests    atomic.Int32
}

// Start starts a fake registry listening on a loopback address.
//
//   - repository: The only repository served, e.g. "ubuntu".
//   - manifests: Maps tag name to the manifest content. Tags with the same content have the same digest.
//   - maxPageSize: Maximum number of tags per page of the tag list. Values <= 0 mean no limit.
//
// Close must be called to stop the registry.
func Start(repository string, manifests map[string]string, maxPageSize int) *Registry {
	ret := &Registry{
		repository:  repository,
		manifests:   manifests,
		maxPageSize: maxPageSize,
	}

	ret.server = httptest.NewServer(http.HandlerFunc(ret.handle))

	return ret
}

// GetHostPort returns "host:port" of the registry, e.g. "127.0.0.1:41234".
func (r *Registry) GetHostPort() string {
	return strings.TrimPrefix(r.server.URL, "http://")
}

// OmitDigestHeader stops the registry from sending the "Docker-Content-Digest" header.
// This simulates registries not sending this header.
func (r *Registry) OmitDigestHeader() {
	r.omitDigestHeader.Store(true)
}

// RequireBearerToken makes the registry answer all requests without a valid token with
// "401 Unauthorized" and a "WWW-Authenticate: Bearer ..." header like Harbor does.
//
// The token is handed out anonymously by the token endpoint of the registry (see DenyTokenRequests).
func (r *Registry) RequireBearerToken() {
	r.requireBearer.Store(true)
}

// DenyTokenRequests makes the token endpoint refuse to hand out tokens ("401 Unauthorized").
// This simulates a private repository which needs credentials.
func (r *Registry) DenyTokenRequests() {
	r.denyTokens.Store(true)
}

// RequireBasicAuth makes the registry answer all requests with "401 Unauthorized"
// and a "WWW-Authenticate: Basic ..." header.
func (r *Registry) RequireBasicAuth() {
	r.requireBasic.Store(true)
}

// GetTokenRequestCount returns the number of requests the token endpoint has received.
func (r *Registry) GetTokenRequestCount() int {
	return int(r.tokenRequests.Load())
}

// Close stops the registry.
func (r *Registry) Close() {
	r.server.Close()
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"errors":[{"code":"UNAUTHORIZED","message":"authentication required"}]}`))
}

func (r *Registry) handle(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path == tokenPath {
		r.handleToken(w, req)
		return
	}

	if r.requireBasic.Load() {
		w.Header().Set("WWW-Authenticate", `Basic realm="test-registry"`)
		writeUnauthorized(w)
		return
	}

	if r.requireBearer.Load() && req.Header.Get("Authorization") != "Bearer "+validToken {
		w.Header().Set(
			"WWW-Authenticate",
			fmt.Sprintf(`Bearer realm="http://%s%s",service="%s",scope="repository:%s:pull"`, req.Host, tokenPath, tokenService, r.repository),
		)
		writeUnauthorized(w)
		return
	}

	base := "/v2/" + r.repository

	switch {
	case req.URL.Path == base+"/tags/list":
		r.handleTagList(w, req)
	case strings.HasPrefix(req.URL.Path, base+"/manifests/"):
		r.handleManifest(w, req, strings.TrimPrefix(req.URL.Path, base+"/manifests/"))
	default:
		http.NotFound(w, req)
	}
}

func (r *Registry) handleToken(w http.ResponseWriter, req *http.Request) {
	r.tokenRequests.Add(1)

	if r.denyTokens.Load() {
		writeUnauthorized(w)
		return
	}

	// The service and the scope of the challenge must be forwarded by the client.
	if req.URL.Query().Get("service") != tokenService || req.URL.Query().Get("scope") != "repository:"+r.repository+":pull" {
		http.Error(w, "unexpected service or scope", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"token":      validToken,
		"expires_in": 300,
	})
}

func (r *Registry) handleTagList(w http.ResponseWriter, req *http.Request) {
	names := make([]string, 0, len(r.manifests))
	for name := range r.manifests {
		names = append(names, name)
	}
	sort.Strings(names)

	last := req.URL.Query().Get("last")

	pageSize, err := strconv.Atoi(req.URL.Query().Get("n"))
	if err != nil || pageSize <= 0 {
		pageSize = len(names)
	}
	if r.maxPageSize > 0 && pageSize > r.maxPageSize {
		pageSize = r.maxPageSize
	}

	page := []string{}
	for _, name := range names {
		if last != "" && name <= last {
			continue
		}

		if len(page) >= pageSize {
			break
		}

		page = append(page, name)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"name": r.repository,
		"tags": page,
	})
}

func (r *Registry) handleManifest(w http.ResponseWriter, req *http.Request, tag string) {
	manifest, ok := r.manifests[tag]
	if !ok {
		http.NotFound(w, req)
		return
	}

	if !r.omitDigestHeader.Load() {
		sum := sha256.Sum256([]byte(manifest))
		w.Header().Set("Docker-Content-Digest", "sha256:"+hex.EncodeToString(sum[:]))
	}

	w.Header().Set("Content-Type", "application/vnd.oci.image.index.v1+json")
	_, _ = w.Write([]byte(manifest))
}
