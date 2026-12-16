package csgoapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_Do(t *testing.T) {
	r := require.New(t)
	a := assert.New(t)

	const somePrefix = "/some-prefix"
	const somePath = "/some-path"
	someURL, err := url.Parse("https://some-host.com" + path.Join(somePrefix, string(LanguageRU), somePath))
	r.NoError(err, "creating some url")

	server := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.NotNil(r.TLS) {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if !a.Equal(someURL.Host, r.Host) {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if !a.Equal(someURL.Path, r.URL.String()) {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, "1") //nolint:errcheck
	}))

	apiClient := NewClient(ClientConfig{
		// setting BaseURL according to ClientConfig requirments
		BaseURL:    someURL.Scheme + "://" + someURL.Host + somePrefix,
		HTTPClient: server.Client(),
		Language:   LanguageRU,
	})

	var someInt int
	r.NoError(apiClient.do(t.Context(), somePath, &someInt), "calling do")
	r.Equal(1, someInt)
}

func TestClient_Non200(t *testing.T) {
	r := require.New(t)

	server := httptest.NewTestServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))

	apiClient := NewClient(ClientConfig{
		HTTPClient: server.Client(),
	})

	var someInt int
	r.EqualError(apiClient.do(t.Context(), "", &someInt), "unexpected http status: 500 Internal Server Error")
	r.Equal(0, someInt)
}
