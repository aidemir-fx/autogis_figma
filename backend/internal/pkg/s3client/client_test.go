package s3client

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/aws/smithy-go"
)

func TestPublicReadPolicyOnlyExposesShowcasePrefixes(t *testing.T) {
	policyBytes, err := publicReadPolicy("autogis-media")
	if err != nil {
		t.Fatal(err)
	}
	var policy map[string]any
	if err := json.Unmarshal(policyBytes, &policy); err != nil {
		t.Fatal(err)
	}
	serialized, _ := json.Marshal(policy)
	text := string(serialized)
	for _, allowed := range []string{"autogis-media/accounts/*", "autogis-media/works/*"} {
		if !strings.Contains(text, allowed) {
			t.Errorf("public policy is missing expected public prefix %q", allowed)
		}
	}
	for _, private := range []string{"objects/", "uploads/", "stories/"} {
		if strings.Contains(text, private) {
			t.Errorf("public policy unexpectedly exposes private prefix %q", private)
		}
	}
}

func TestMissingBucketPolicyIsIgnorable(t *testing.T) {
	missing := fmt.Errorf("delete policy: %w", &smithy.GenericAPIError{Code: "NoSuchBucketPolicy"})
	if !isMissingBucketPolicy(missing) {
		t.Fatal("expected missing policy error to be treated as idempotent")
	}
	denied := &smithy.GenericAPIError{Code: "AccessDenied"}
	if isMissingBucketPolicy(denied) {
		t.Fatal("must not ignore a policy deletion permission error")
	}
}
