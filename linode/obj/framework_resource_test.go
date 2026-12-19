package obj

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRefreshObjectNotFoundRemovesResource(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusNotFound)
		_, _ = io.WriteString(w, `<Error><Code>NoSuchKey</Code></Error>`)
	}))
	t.Cleanup(server.Close)
	client := s3.NewFromConfig(aws.Config{
		Region:      "us-east-1",
		Credentials: aws.AnonymousCredentials{},
		HTTPClient:  server.Client(),
	}, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(server.URL)
		o.UsePathStyle = true
		o.RetryMaxAttempts = 1
	})
	data := ResourceModel{BaseModel: BaseModel{
		Bucket: types.StringValue("example-bucket"),
		Key:    types.StringValue("repro.txt"),
	}}

	var diags diag.Diagnostics
	removed := false
	refreshed := RefreshObject(
		context.Background(), &data, client, &diags,
		func(context.Context) { removed = true }, false,
	)

	if refreshed || !removed || diags.HasError() {
		t.Fatalf("expected removal without error, got refreshed=%v removed=%v diags=%v", refreshed, removed, diags)
	}
	if warnings := diags.Warnings(); len(warnings) != 1 || warnings[0].Summary() != "Object Not Found" {
		t.Fatalf("expected Object Not Found warning, got %v", diags)
	}
}
