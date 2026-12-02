package handler

import (
	jfrogv1alpha1 "artifactory-secrets-rotator/api/v1alpha1"
	controllers2 "artifactory-secrets-rotator/internal/sign"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSignedCallerIdentityRequest(t *testing.T) {
	for _, tt := range []struct {
		region string
		host   string
	}{
		{region: "eu-west-1", host: "sts.eu-west-1.amazonaws.com"},
		{region: "cn-northwest-1", host: "sts.cn-northwest-1.amazonaws.com.cn"},
	} {
		t.Run(tt.region, func(t *testing.T) {
			req, err := signedCallerIdentityRequest(context.Background(), controllers2.AwsCredentials{
				AccessKey:    "test-access-key",
				SecretKey:    "test-secret-key",
				SessionToken: "test-session-token",
				RegionName:   tt.region,
			})
			require.NoError(t, err)
			assert.Equal(t, http.MethodGet, req.Method)
			assert.Equal(t, "https", req.URL.Scheme)
			assert.Equal(t, tt.host, req.URL.Host)
			assert.Equal(t, tt.host, req.Header.Get("Host"))
			assert.Equal(t, "GetCallerIdentity", req.URL.Query().Get("Action"))
			assert.Equal(t, "2011-06-15", req.URL.Query().Get("Version"))
			assert.Contains(t, req.Header.Get("Authorization"), "AWS4-ECDSA-P256-SHA256 ")
			assert.Contains(t, req.Header.Get("Authorization"), "SignedHeaders=host;")
			assert.Equal(t, "test-session-token", req.Header.Get("X-Amz-Security-Token"))

			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/access/api/v1/aws/token", r.URL.Path)
				assert.Equal(t, tt.region, r.URL.Query().Get("region"))
				assert.Equal(t, req.Header.Get("Authorization"), r.Header.Get("Authorization"))
				assert.Equal(t, "test-session-token", r.Header.Get("X-Amz-Security-Token"))
				assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
				var body struct {
					ExpiresIn int `json:"expires_in"`
				}
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.Equal(t, 10800, body.ExpiresIn)
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"username":"test-user","access_token":"test-token"}`))
			}))
			defer server.Close()

			ttl := int32(10800)
			username, token, err := createArtifactoryToken(
				context.Background(), req, strings.TrimPrefix(server.URL, "https://"), tt.region,
				&ttl, &jfrogv1alpha1.SecurityDetails{Enabled: true, InsecureSkipVerify: true}, "test-rotator",
			)
			require.NoError(t, err)
			assert.Equal(t, "test-user", username)
			assert.Equal(t, "test-token", token)
		})
	}
}
