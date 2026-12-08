package test_test

import (
	"context"
	"fmt"
	"reflect"
	"testing"

	"github.com/gruntwork-io/terratest/modules/terraform"
	test_structure "github.com/gruntwork-io/terratest/modules/test-structure"
	"github.com/kr/pretty"
)

func TestExamplesComplete(t *testing.T) {
	ctx := context.Background()
	t.Parallel()

	rootFolder := "../"
	terraformFolderRelativeToRoot := "examples/complete"

	tempTestFolder := test_structure.CopyTerraformFolderToTemp(t, rootFolder, terraformFolderRelativeToRoot)

	terraformOptions := &terraform.Options{
		// The path to where our Terraform code is located
		TerraformDir: tempTestFolder,
		Upgrade:      false,
		VarFiles:     []string{"complete.tfvars"},
	}

	// At the end of the test, run `terraform destroy` to clean up any resources that were created.
	// t.Cleanup, not defer: the subtests below run in parallel, so they finish after this function
	// returns, and a deferred destroy would run before them.
	t.Cleanup(func() { terraform.DestroyContext(t, ctx, terraformOptions) })

	// This will run `terraform init` and `terraform apply` and fail the test if there are any errors
	terraform.InitAndApplyContext(t, ctx, terraformOptions)

	// Test the Label ID
	idExpected := "ex-env-example-thing-attr1"
	idOutput := terraform.OutputContext(t, ctx, terraformOptions, "label_id")
	if idExpected != idOutput {
		t.Fatal(makediff(idExpected, idOutput))
	}

	// Type for running tests
	idTests := []struct {
		outputVar string
		labelID   string
		tags      map[string]string
	}{
		{
			outputVar: "label",
			labelID:   "ex-env-example-thing-attr1",
			tags: map[string]string{
				"Attributes":  "attr1",
				"Environment": "env",
				"ExtraTag":    "ExtraTagValue",
				"Instance":    "demo",
				"Name":        "ex-env-example-thing-attr1",
				"Namespace":   "ex",
				"Project":     "example",
				"Region":      "us-west-2",
				"Role":        "production",
				"Stage":       "example",
				"Workspace":   "default",
			},
		},
		{
			outputVar: "label_with_proj",
			labelID:   "ex-env-test-thing-attr1",
			tags: map[string]string{
				"Attributes":  "attr1",
				"Environment": "env",
				"ExtraTag":    "ExtraTagValue",
				"Instance":    "demo",
				"Name":        "ex-env-test-thing-attr1",
				"Namespace":   "ex",
				"Project":     "test",
				"Region":      "us-west-2",
				"Role":        "production",
				"Stage":       "test",
				"Workspace":   "default",
			},
		},
	}

	for _, tc := range idTests {
		t.Run(tc.outputVar, checkLabel(ctx, terraformOptions, tc.outputVar, tc.labelID, tc.tags))
	}
}

// checkLabel builds the subtest for one label output. The closure captures this
// function's parameters, not the range variable, which DeepSource's loop-closure
// check (VET-V0010) reports in parallel subtests even on Go 1.22+.
func checkLabel(
	ctx context.Context,
	opts *terraform.Options,
	outputVar, wantID string,
	wantTags map[string]string,
) func(*testing.T) {
	return func(tt *testing.T) {
		tt.Parallel()

		outputID := terraform.OutputContext(tt, ctx, opts, outputVar+"_id")
		if !reflect.DeepEqual(wantID, outputID) {
			tt.Fatal(makediff(wantID, outputID))
		}
		outputTags := terraform.OutputMapContext(tt, ctx, opts, outputVar+"_tags")
		if !reflect.DeepEqual(wantTags, outputTags) {
			tt.Fatal(makediff(wantTags, outputTags))
		}
	}
}

func makediff(want, got interface{}) string {
	s := fmt.Sprintf("\nwant: %# v", pretty.Formatter(want))
	s = fmt.Sprintf("%s\ngot: %# v", s, pretty.Formatter(got))
	diffs := pretty.Diff(want, got)
	s = fmt.Sprintf("%s\ndifferences: ", s)
	for _, d := range diffs {
		s = fmt.Sprintf("%s\n  - %s", s, d)
	}
	return s
}
