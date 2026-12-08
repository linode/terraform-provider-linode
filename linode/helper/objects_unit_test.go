//go:build unit

package helper

import (
	"slices"
	"strings"
	"testing"

	aws "github.com/aws/aws-sdk-go-v2/aws"
	s3 "github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
)

func TestDeleteObjectsErr(t *testing.T) {
	tests := []struct {
		name     string
		output   *s3.DeleteObjectsOutput
		wantErr  bool
		wantText []string
	}{
		{
			name: "all deleted",
			output: &s3.DeleteObjectsOutput{
				Deleted: []s3types.DeletedObject{{Key: aws.String("a.txt")}},
			},
		},
		{
			name: "per-key failures",
			output: &s3.DeleteObjectsOutput{
				Deleted: []s3types.DeletedObject{{Key: aws.String("a.txt")}},
				Errors: []s3types.Error{
					{Key: aws.String("locked.txt"), Code: aws.String("AccessDenied"), Message: aws.String("Access Denied")},
					{Key: aws.String("other.txt"), Code: aws.String("InternalError")},
				},
			},
			wantErr:  true,
			wantText: []string{"2 object(s)", `"locked.txt"`, "AccessDenied"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := deleteObjectsErr(tt.output)
			if (err != nil) != tt.wantErr {
				t.Fatalf("deleteObjectsErr(%+v) = %v, want error %t", tt.output, err, tt.wantErr)
			}
			for _, want := range tt.wantText {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("deleteObjectsErr(%+v) = %q, want it to contain %q", tt.output, err, want)
				}
			}
		})
	}
}

func TestVersionsOfKey(t *testing.T) {
	// "logs/a.bak" shares the "logs/a" prefix, so a prefix listing for "logs/a" returns it too.
	page := &s3.ListObjectVersionsOutput{
		Versions: []s3types.ObjectVersion{
			{Key: aws.String("logs/a"), VersionId: aws.String("v1")},
			{Key: aws.String("logs/a.bak"), VersionId: aws.String("v2")},
		},
		DeleteMarkers: []s3types.DeleteMarkerEntry{
			{Key: aws.String("logs/a"), VersionId: aws.String("m1")},
			{Key: aws.String("logs/a.bak"), VersionId: aws.String("m2")},
		},
	}

	tests := []struct {
		name string
		key  string
		want []string
	}{
		{name: "exact key", key: "logs/a", want: []string{"logs/a@v1", "logs/a@m1"}},
		{name: "prefix-sharing key", key: "logs/a.bak", want: []string{"logs/a.bak@v2", "logs/a.bak@m2"}},
		{name: "empty key purges bucket", key: "", want: []string{"logs/a@v1", "logs/a.bak@v2", "logs/a@m1", "logs/a.bak@m2"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, object := range versionsOfKey(page, tt.key) {
				got = append(got, aws.ToString(object.Key)+"@"+aws.ToString(object.VersionId))
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("versionsOfKey(page, %q) = %v, want %v", tt.key, got, tt.want)
			}
		})
	}
}
