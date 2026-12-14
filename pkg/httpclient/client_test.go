package httpclient

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRequestCarriesAPIKeyOnlyInHeader(t *testing.T) {
	var received *http.Request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		received = req
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewStackStateClient(&ClientHost{
		APIKey:          "svctok-test-key",
		HostURL:         server.URL,
		ContentEncoding: IdentityContentType,
	})

	response := client.Post("intake", []byte("{}"))

	assert.NoError(t, response.Err)
	assert.Equal(t, "/intake", received.URL.Path)
	assert.Empty(t, received.URL.RawQuery)
	assert.Equal(t, "svctok-test-key", received.Header.Get("sts-api-key"))
}
