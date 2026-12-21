//go:build unit

package obj

import (
	"context"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/linode/terraform-provider-linode/v4/linode/helper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResourceReadObjectRefresh(t *testing.T) {
	for _, tt := range []struct {
		name        string
		status      int
		wantRemoved bool
		wantError   bool
	}{
		{name: "missing object", status: http.StatusNotFound, wantRemoved: true},
		{name: "existing object", status: http.StatusOK},
		{name: "API error", status: http.StatusBadRequest, wantError: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				assert.Equal(t, http.MethodHead, req.Method)
				assert.Equal(t, "/example-bucket/example.txt", req.URL.Path)
				if tt.status == http.StatusOK {
					w.Header().Set("ETag", `"updated-etag"`)
					w.Header().Set("Content-Type", "text/plain")
				}
				w.WriteHeader(tt.status)
			}))
			defer server.Close()

			// Trust only the local mock server and avoid loading the developer's AWS config.
			dir := t.TempDir()
			caPath := filepath.Join(dir, "ca.pem")
			require.NoError(t, os.WriteFile(caPath, pem.EncodeToMemory(&pem.Block{
				Type: "CERTIFICATE", Bytes: server.Certificate().Raw,
			}), 0o600))
			configPath := filepath.Join(dir, "config")
			require.NoError(t, os.WriteFile(configPath, nil, 0o600))
			t.Setenv("AWS_CA_BUNDLE", caPath)
			t.Setenv("AWS_CONFIG_FILE", configPath)
			t.Setenv("AWS_SHARED_CREDENTIALS_FILE", configPath)

			r := NewResource().(*Resource)
			r.Meta = &helper.FrameworkProviderMeta{Config: &helper.FrameworkProviderModel{}}
			model := ResourceModel{
				ID: types.StringValue("example-bucket/example.txt"),
				BaseModel: BaseModel{
					Bucket:    types.StringValue("example-bucket"),
					Region:    types.StringValue("us-east"),
					Key:       types.StringValue("example.txt"),
					Endpoint:  types.StringValue(strings.TrimPrefix(server.URL, "https://")),
					AccessKey: types.StringValue("test-access-key"),
					SecretKey: types.StringValue("test-secret-key"),
					ETag:      types.StringValue("original-etag"),
					Metadata:  types.MapNull(types.StringType),
				},
			}
			state := tfsdk.State{Schema: frameworkResourceSchema}
			require.False(t, state.Set(ctx, &model).HasError())
			resp := resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, &resp)

			require.Equal(t, tt.wantError, resp.Diagnostics.HasError(), "%v", resp.Diagnostics)
			require.Equal(t, tt.wantRemoved, resp.State.Raw.IsNull())
			if tt.wantRemoved {
				require.Len(t, resp.Diagnostics, 1)
				assert.Equal(t, diag.SeverityWarning, resp.Diagnostics[0].Severity())
				assert.Equal(t, "Object Not Found", resp.Diagnostics[0].Summary())
			} else if tt.wantError {
				assert.True(t, state.Raw.Equal(resp.State.Raw), "API errors must preserve prior state")
			} else {
				var refreshed ResourceModel
				require.False(t, resp.State.Get(ctx, &refreshed).HasError())
				assert.Equal(t, "updated-etag", refreshed.ETag.ValueString())
				assert.Equal(t, "text/plain", refreshed.ContentType.ValueString())
			}
		})
	}
}

func TestRefreshObjectMissingWithoutRemovalCallback(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()
	client := s3.New(s3.Options{
		Region: "us-east-1", BaseEndpoint: aws.String(server.URL), UsePathStyle: true,
		Credentials: aws.AnonymousCredentials{},
	})
	model := ResourceModel{BaseModel: BaseModel{
		Bucket: types.StringValue("example-bucket"), Key: types.StringValue("example.txt"),
	}}
	var diagnostics diag.Diagnostics
	// Create and Update do not supply a removal callback; a missing object remains an error.
	RefreshObject(context.Background(), &model, client, &diagnostics, nil, true)
	require.True(t, diagnostics.HasError())
	require.Len(t, diagnostics, 1)
	assert.Equal(t, "Failed to Refresh the Object", diagnostics[0].Summary())
}
