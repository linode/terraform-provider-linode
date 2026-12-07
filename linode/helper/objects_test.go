//go:build unit

package helper

import (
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
			name:   "nil output",
			output: nil,
		},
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
