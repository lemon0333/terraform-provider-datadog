package fwprovider

import (
	"context"
	"reflect"
	"testing"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	frameworkresource "github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const workflowServiceAccountIDForTest = "00000000-0000-0000-0000-000000000007"

func TestWorkflowAutomationModelToApiRequestRunAs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		runAs types.Object
		want  *datadogV2.WorkflowRunAs
	}{
		{
			name:  "null",
			runAs: types.ObjectNull(workflowAutomationRunAsAttributeTypes),
		},
		{
			name:  "owner",
			runAs: workflowAutomationRunAsObjectForTest("owner", "ignored"),
			want:  workflowRunAsForTest("owner", ""),
		},
		{
			name:  "service account",
			runAs: workflowAutomationRunAsObjectForTest("service_account", workflowServiceAccountIDForTest),
			want:  workflowRunAsForTest("service_account", workflowServiceAccountIDForTest),
		},
		{
			name:  "initiator",
			runAs: workflowAutomationRunAsObjectForTest("initiator", "ignored"),
			want:  workflowRunAsForTest("initiator", ""),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			model := workflowAutomationResourceModel{
				Name:        types.StringValue("workflow"),
				Description: types.StringValue("description"),
				Tags:        []types.String{},
				Published:   types.BoolValue(false),
				SpecJson:    jsontypes.NewNormalizedValue(`{"steps":[],"triggers":[]}`),
				RunAs:       tc.runAs,
			}

			createRequest, err := workflowAutomationModelToCreateApiRequest(model)
			if err != nil {
				t.Fatalf("create request: %v", err)
			}
			if !reflect.DeepEqual(createRequest.Data.Attributes.RunAs, tc.want) {
				t.Fatalf("create run_as = %#v, want %#v", createRequest.Data.Attributes.RunAs, tc.want)
			}

			updateRequest, err := workflowAutomationModelToUpdateApiRequest(model)
			if err != nil {
				t.Fatalf("update request: %v", err)
			}
			if !reflect.DeepEqual(updateRequest.Data.Attributes.RunAs, tc.want) {
				t.Fatalf("update run_as = %#v, want %#v", updateRequest.Data.Attributes.RunAs, tc.want)
			}
		})
	}
}

func TestWorkflowAutomationValidateConfigRunAs(t *testing.T) {
	t.Parallel()

	runAsType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"id":   tftypes.String,
		"type": tftypes.String,
	}}
	tests := []struct {
		name      string
		runAs     tftypes.Value
		wantError bool
	}{
		{
			name:  "nil",
			runAs: tftypes.NewValue(runAsType, nil),
		},
		{
			name: "type is required",
			runAs: tftypes.NewValue(runAsType, map[string]tftypes.Value{
				"id":   tftypes.NewValue(tftypes.String, nil),
				"type": tftypes.NewValue(tftypes.String, nil),
			}),
			wantError: true,
		},
		{
			name: "service account requires id",
			runAs: tftypes.NewValue(runAsType, map[string]tftypes.Value{
				"id":   tftypes.NewValue(tftypes.String, nil),
				"type": tftypes.NewValue(tftypes.String, "service_account"),
			}),
			wantError: true,
		},
		{
			name: "service account rejects empty id",
			runAs: tftypes.NewValue(runAsType, map[string]tftypes.Value{
				"id":   tftypes.NewValue(tftypes.String, ""),
				"type": tftypes.NewValue(tftypes.String, "service_account"),
			}),
			wantError: true,
		},
		{
			name: "service account rejects invalid id",
			runAs: tftypes.NewValue(runAsType, map[string]tftypes.Value{
				"id":   tftypes.NewValue(tftypes.String, "not-a-uuid"),
				"type": tftypes.NewValue(tftypes.String, "service_account"),
			}),
			wantError: true,
		},
		{
			name: "service account rejects uppercase uuid",
			runAs: tftypes.NewValue(runAsType, map[string]tftypes.Value{
				"id":   tftypes.NewValue(tftypes.String, "123E4567-E89B-12D3-A456-426614174000"),
				"type": tftypes.NewValue(tftypes.String, "service_account"),
			}),
			wantError: true,
		},
		{
			name: "service account rejects compact uuid",
			runAs: tftypes.NewValue(runAsType, map[string]tftypes.Value{
				"id":   tftypes.NewValue(tftypes.String, "123e4567e89b12d3a456426614174000"),
				"type": tftypes.NewValue(tftypes.String, "service_account"),
			}),
			wantError: true,
		},
		{
			name: "service account accepts uuid",
			runAs: tftypes.NewValue(runAsType, map[string]tftypes.Value{
				"id":   tftypes.NewValue(tftypes.String, workflowServiceAccountIDForTest),
				"type": tftypes.NewValue(tftypes.String, "service_account"),
			}),
		},
		{
			name: "owner omits id",
			runAs: tftypes.NewValue(runAsType, map[string]tftypes.Value{
				"id":   tftypes.NewValue(tftypes.String, "not-allowed"),
				"type": tftypes.NewValue(tftypes.String, "owner"),
			}),
			wantError: true,
		},
		{
			name: "initiator omits id",
			runAs: tftypes.NewValue(runAsType, map[string]tftypes.Value{
				"id":   tftypes.NewValue(tftypes.String, "not-allowed"),
				"type": tftypes.NewValue(tftypes.String, "initiator"),
			}),
			wantError: true,
		},
		{
			name: "unknown service account id",
			runAs: tftypes.NewValue(runAsType, map[string]tftypes.Value{
				"id":   tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"type": tftypes.NewValue(tftypes.String, "service_account"),
			}),
		},
		{
			name: "unknown owner id",
			runAs: tftypes.NewValue(runAsType, map[string]tftypes.Value{
				"id":   tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
				"type": tftypes.NewValue(tftypes.String, "owner"),
			}),
		},
		{
			name: "unknown type",
			runAs: tftypes.NewValue(runAsType, map[string]tftypes.Value{
				"id":   tftypes.NewValue(tftypes.String, "not-evaluated"),
				"type": tftypes.NewValue(tftypes.String, tftypes.UnknownValue),
			}),
		},
	}

	resource := &workflowAutomationResource{}
	var schemaResponse frameworkresource.SchemaResponse
	resource.Schema(context.Background(), frameworkresource.SchemaRequest{}, &schemaResponse)
	rootType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"description":    tftypes.String,
		"id":             tftypes.String,
		"name":           tftypes.String,
		"published":      tftypes.Bool,
		"run_as":         runAsType,
		"spec_json":      tftypes.String,
		"tags":           tftypes.Set{ElementType: tftypes.String},
		"webhook_secret": tftypes.String,
	}}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			config := tfsdk.Config{
				Schema: schemaResponse.Schema,
				Raw: tftypes.NewValue(rootType, map[string]tftypes.Value{
					"description":    tftypes.NewValue(tftypes.String, "description"),
					"id":             tftypes.NewValue(tftypes.String, nil),
					"name":           tftypes.NewValue(tftypes.String, "workflow"),
					"published":      tftypes.NewValue(tftypes.Bool, false),
					"run_as":         tc.runAs,
					"spec_json":      tftypes.NewValue(tftypes.String, `{}`),
					"tags":           tftypes.NewValue(tftypes.Set{ElementType: tftypes.String}, []tftypes.Value{}),
					"webhook_secret": tftypes.NewValue(tftypes.String, nil),
				}),
			}
			var response frameworkresource.ValidateConfigResponse
			resource.ValidateConfig(context.Background(), frameworkresource.ValidateConfigRequest{Config: config}, &response)
			if response.Diagnostics.HasError() != tc.wantError {
				t.Fatalf("diagnostics = %v, want error %t", response.Diagnostics, tc.wantError)
			}
		})
	}
}

func TestWorkflowAutomationResponseRunAs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name                 string
		runAsUserMode        *datadogV2.WorkflowRunAsUserMode
		serviceAccountID     string
		hasRunAsRelationship bool
		want                 types.Object
		wantError            bool
	}{
		{name: "nil", wantError: true},
		{
			name:          "owner",
			runAsUserMode: workflowRunAsUserModeForTest("owner"),
			want:          workflowAutomationRunAsObjectForTest("owner", ""),
		},
		{
			name:                 "service account",
			runAsUserMode:        workflowRunAsUserModeForTest("service_account"),
			serviceAccountID:     workflowServiceAccountIDForTest,
			hasRunAsRelationship: true,
			want:                 workflowAutomationRunAsObjectForTest("service_account", workflowServiceAccountIDForTest),
		},
		{
			name:          "service account without relationship",
			runAsUserMode: workflowRunAsUserModeForTest("service_account"),
			wantError:     true,
		},
		{
			name:                 "service account with empty id",
			runAsUserMode:        workflowRunAsUserModeForTest("service_account"),
			hasRunAsRelationship: true,
			wantError:            true,
		},
		{
			name:          "initiator",
			runAsUserMode: workflowRunAsUserModeForTest("initiator"),
			want:          workflowAutomationRunAsObjectForTest("initiator", ""),
		},
		{
			name:          "internal user",
			runAsUserMode: workflowRunAsUserModeForTest("internal_user"),
			wantError:     true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			attributes := datadogV2.NewWorkflowDataAttributes("workflow", *datadogV2.NewSpec())
			if tc.runAsUserMode != nil {
				attributes.SetRunAsUserMode(*tc.runAsUserMode)
			}
			data := datadogV2.NewWorkflowData(*attributes, datadogV2.WORKFLOWDATATYPE_WORKFLOWS)
			data.SetId("workflow-id")
			if tc.hasRunAsRelationship {
				data.SetRelationships(*workflowRunAsRelationshipsForTest(tc.serviceAccountID))
			}
			response := datadogV2.NewGetWorkflowResponse()
			response.SetData(*data)

			resourceModel, resourceErr := apiResponseToWorkflowAutomationResourceModel(response)
			datasourceModel, datasourceErr := apiResponseToWorkflowAutomationDatasourceModel(response)
			if (resourceErr != nil) != tc.wantError {
				t.Fatalf("resource error = %v, want error %t", resourceErr, tc.wantError)
			}
			if (datasourceErr != nil) != tc.wantError {
				t.Fatalf("data source error = %v, want error %t", datasourceErr, tc.wantError)
			}
			if tc.wantError {
				return
			}
			assertWorkflowRunAsModel(t, resourceModel.RunAs, tc.want)
			assertWorkflowRunAsModel(t, datasourceModel.RunAs, tc.want)
		})
	}
}

func TestWorkflowAutomationResponseRunAsFallback(t *testing.T) {
	t.Parallel()

	serviceAccountRunAs := workflowAutomationRunAsObjectForTest("service_account", workflowServiceAccountIDForTest)
	tests := []struct {
		name          string
		runAsUserMode *datadogV2.WorkflowRunAsUserMode
		configured    types.Object
		planned       types.Object
		want          types.Object
		wantError     bool
	}{
		{
			name:       "explicit owner normalizes unknown id",
			configured: types.ObjectUnknown(workflowAutomationRunAsAttributeTypes),
			planned:    workflowAutomationRunAsObjectValueForTest(types.StringValue("owner"), types.StringUnknown()),
			want:       workflowAutomationRunAsObjectForTest("owner", ""),
		},
		{
			name:       "explicit service account preserves id",
			configured: serviceAccountRunAs,
			planned:    serviceAccountRunAs,
			want:       serviceAccountRunAs,
		},
		{
			name:       "omitted preserves planned state",
			configured: types.ObjectNull(workflowAutomationRunAsAttributeTypes),
			planned:    serviceAccountRunAs,
			want:       serviceAccountRunAs,
		},
		{
			name:       "omitted with unknown plan fails",
			configured: types.ObjectNull(workflowAutomationRunAsAttributeTypes),
			planned:    types.ObjectUnknown(workflowAutomationRunAsAttributeTypes),
			wantError:  true,
		},
		{
			name:          "service account response without relationship uses matching plan",
			runAsUserMode: workflowRunAsUserModeForTest("service_account"),
			configured:    serviceAccountRunAs,
			planned:       serviceAccountRunAs,
			want:          serviceAccountRunAs,
		},
		{
			name:          "service account response without relationship rejects owner plan",
			runAsUserMode: workflowRunAsUserModeForTest("service_account"),
			configured:    workflowAutomationRunAsObjectForTest("owner", ""),
			planned:       workflowAutomationRunAsObjectForTest("owner", ""),
			wantError:     true,
		},
		{
			name:          "unsupported response does not use fallback",
			runAsUserMode: workflowRunAsUserModeForTest("internal_user"),
			configured:    serviceAccountRunAs,
			planned:       serviceAccountRunAs,
			wantError:     true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := apiWorkflowRunAsToModelWithFallback(tc.runAsUserMode, nil, tc.configured, tc.planned)
			if (err != nil) != tc.wantError {
				t.Fatalf("error = %v, want error %t", err, tc.wantError)
			}
			if !tc.wantError {
				assertWorkflowRunAsModel(t, got, tc.want)
			}
		})
	}
}

func workflowRunAsForTest(runAsType, id string) *datadogV2.WorkflowRunAs {
	var runAs datadogV2.WorkflowRunAs
	switch runAsType {
	case "owner":
		runAs = datadogV2.WorkflowRunAsOwnerAsWorkflowRunAs(
			datadogV2.NewWorkflowRunAsOwner(datadogV2.WORKFLOWRUNASOWNERTYPE_OWNER),
		)
	case "service_account":
		runAs = datadogV2.WorkflowRunAsServiceAccountAsWorkflowRunAs(
			datadogV2.NewWorkflowRunAsServiceAccount(uuid.MustParse(id), datadogV2.WORKFLOWRUNASSERVICEACCOUNTTYPE_SERVICE_ACCOUNT),
		)
	case "initiator":
		runAs = datadogV2.WorkflowRunAsInitiatorAsWorkflowRunAs(
			datadogV2.NewWorkflowRunAsInitiator(datadogV2.WORKFLOWRUNASINITIATORTYPE_INITIATOR),
		)
	}
	return &runAs
}

func workflowRunAsUserModeForTest(runAsType string) *datadogV2.WorkflowRunAsUserMode {
	mode := datadogV2.WorkflowRunAsUserMode(runAsType)
	return &mode
}

func workflowRunAsRelationshipsForTest(serviceAccountID string) *datadogV2.WorkflowDataRelationships {
	data := datadogV2.NewWorkflowUserRelationshipData(serviceAccountID, datadogV2.WorkflowUserRelationshipType("users"))
	runAs := datadogV2.NewWorkflowUserRelationship()
	runAs.SetData(*data)
	relationships := datadogV2.NewWorkflowDataRelationships()
	relationships.SetRunAs(*runAs)
	return relationships
}

func workflowAutomationRunAsObjectForTest(runAsType, id string) types.Object {
	idValue := types.StringNull()
	if id != "" {
		idValue = types.StringValue(id)
	}
	return workflowAutomationRunAsObjectValueForTest(types.StringValue(runAsType), idValue)
}

func workflowAutomationRunAsObjectValueForTest(runAsType, id types.String) types.Object {
	return types.ObjectValueMust(
		workflowAutomationRunAsAttributeTypes,
		map[string]attr.Value{
			"type": runAsType,
			"id":   id,
		},
	)
}

func assertWorkflowRunAsModel(t *testing.T, got, want types.Object) {
	t.Helper()
	if !got.Equal(want) {
		t.Fatalf("run_as = %#v, want %#v", got, want)
	}
}
