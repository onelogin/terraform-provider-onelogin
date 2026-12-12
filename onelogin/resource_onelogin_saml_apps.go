package onelogin

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-log/tflog"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"

	"github.com/onelogin/onelogin-go-sdk/v4/pkg/onelogin"
	"github.com/onelogin/onelogin-go-sdk/v4/pkg/onelogin/models"
	appschema "github.com/onelogin/terraform-provider-onelogin/ol_schema/app"
	appconfigurationschema "github.com/onelogin/terraform-provider-onelogin/ol_schema/app/configuration"
	appparametersschema "github.com/onelogin/terraform-provider-onelogin/ol_schema/app/parameters"
	appprovisioningschema "github.com/onelogin/terraform-provider-onelogin/ol_schema/app/provisioning"
	appssoschema "github.com/onelogin/terraform-provider-onelogin/ol_schema/app/sso"
	"github.com/onelogin/terraform-provider-onelogin/utils"
)

// SAMLApps attaches additional configuration and sso schemas and
// returns a resource with the CRUD methods and Terraform Schema defined
func SAMLApps() *schema.Resource {
	appSchema := appschema.Schema()
	appSchema["configuration"] = &schema.Schema{
		Type:     schema.TypeMap,
		Optional: true,
		Elem:     &schema.Schema{Type: schema.TypeString},
	}
	// Computed only, so a configuration cannot set it. Every sso attribute is
	// read-only at the API -- the certificate, the ACS and metadata URLs, the
	// issuer -- and appschema.Inflate has never sent any of them. Accepting
	// configuration for it meant a practitioner could write a value, see a
	// clean apply, and get whatever OneLogin decided instead. #236.
	appSchema["sso"] = &schema.Schema{
		Type:     schema.TypeMap,
		Computed: true,
		Elem:     &schema.Schema{Type: schema.TypeString},
	}
	addBearerTokenSchema(appSchema)
	return &schema.Resource{
		CreateContext: samlAppCreate,
		ReadContext:   samlAppRead,
		UpdateContext: samlAppUpdate,
		DeleteContext: samlAppDelete,
		Importer:      &schema.ResourceImporter{StateContext: samlAppImport},
		CustomizeDiff: appparametersschema.CustomizeDiff,
		Schema:        appSchema,
		SchemaVersion: 1,
		StateUpgraders: []schema.StateUpgrader{
			{
				Version: 0,
				Type:    samlAppsV0().CoreConfigSchema().ImpliedType(),
				Upgrade: appparametersschema.UpgradeParameterValuesV0,
			},
		},
	}
}

// samlAppImport writes the app's whole configuration to state before the read
// that follows an import. That read keeps only the configuration keys already
// in state (appconfigurationschema.RetainManagedSAML), so without this an
// imported app's configuration would be empty.
func samlAppImport(ctx context.Context, d *schema.ResourceData, m interface{}) ([]*schema.ResourceData, error) {
	aid, err := strconv.Atoi(d.Id())
	if err != nil {
		return nil, fmt.Errorf("SAML app ID must be a number, got %q", d.Id())
	}

	result, err := m.(*onelogin.OneloginSDK).GetAppByID(aid, nil)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, fmt.Errorf("SAML app %d not found", aid)
	}
	appMap, ok := result.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("failed to parse SAML app response")
	}

	config, _ := appMap["configuration"].(map[string]interface{})
	if err := d.Set("configuration", appconfigurationschema.FlattenSAMLApp(config)); err != nil {
		return nil, err
	}
	return []*schema.ResourceData{d}, nil
}

// samlAppsV0 describes state written before a parameter's values and
// default_values became lists. sso is a map either way -- only whether a
// configuration may set it changed, which does not affect decoding.
func samlAppsV0() *schema.Resource {
	appSchema := appschema.SchemaV0()
	appSchema["configuration"] = &schema.Schema{
		Type:     schema.TypeMap,
		Optional: true,
		Elem:     &schema.Schema{Type: schema.TypeString},
	}
	appSchema["sso"] = &schema.Schema{
		Type:     schema.TypeMap,
		Computed: true,
		Elem:     &schema.Schema{Type: schema.TypeString},
	}
	return &schema.Resource{Schema: appSchema}
}

// samlAppCreate takes a pointer to the ResourceData Struct and a HTTP client and
// makes the POST request to OneLogin to create an SAML App with its sub-resources
func samlAppCreate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	samlApp, err := samlAppBody(d, true)
	if err != nil {
		return utils.HandleSchemaError(ctx, err, utils.ErrorCategoryCreate, "SAML App", "")
	}

	client := m.(*onelogin.OneloginSDK)
	tflog.Info(ctx, "[CREATE] Creating SAML app", map[string]interface{}{
		"name": d.Get("name").(string),
	})

	result, err := client.CreateApp(samlApp)
	if err != nil {
		return utils.HandleAPIError(ctx, err, utils.ErrorCategoryCreate, "SAML App", "")
	}

	// Extract app ID from the result
	appMap, ok := result.(map[string]interface{})
	if !ok {
		return diag.Errorf("failed to parse SAML app creation response")
	}

	id, ok := appMap["id"].(float64)
	if !ok {
		return diag.Errorf("failed to extract SAML app ID from response")
	}

	appID := int(id)
	tflog.Info(ctx, "[CREATED] Created SAML app", map[string]interface{}{
		"id": appID,
	})

	d.SetId(fmt.Sprintf("%d", appID))
	return samlAppRead(ctx, d, m)
}

// samlAppRead takes a pointer to the ResourceData Struct and a HTTP client and
// makes the GET request to OneLogin to read an SAML App with its sub-resources
func samlAppRead(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*onelogin.OneloginSDK)
	aid, _ := strconv.Atoi(d.Id())

	tflog.Info(ctx, "[READ] Reading SAML app", map[string]interface{}{
		"id": aid,
	})

	result, err := client.GetAppByID(aid, nil)
	if err != nil {
		return utils.HandleAPIError(ctx, err, utils.ErrorCategoryRead, "SAML App", d.Id())
	}

	// Check if app exists
	if result == nil {
		tflog.Info(ctx, "[NOT FOUND] SAML app not found", map[string]interface{}{
			"id": aid,
		})
		d.SetId("")
		return nil
	}

	// Parse the app map from the result
	appMap, ok := result.(map[string]interface{})
	if !ok {
		return diag.Errorf("failed to parse SAML app response")
	}

	// Set basic fields
	utils.SetResourceFields(d, appMap, appBasicReadFields)

	// Handle parameters if they exist
	if v, ok := appMap["parameters"]; ok {
		if params, ok := v.(map[string]interface{}); ok {
			d.Set("parameters", appparametersschema.RetainManaged(d.Get("parameters"), appparametersschema.FlattenV4(params)))
		}
	}

	// Handle provisioning if it exists
	if v, ok := appMap["provisioning"]; ok {
		if provData, ok := v.(map[string]interface{}); ok {
			d.Set("provisioning", appprovisioningschema.FlattenMap(provData))
		}
	}

	// Handle configuration if it exists
	if v, ok := appMap["configuration"]; ok {
		tflog.Debug(ctx, "Processing configuration data", map[string]interface{}{
			"raw_configuration": v,
		})
		if configData, ok := v.(map[string]interface{}); ok {
			tflog.Debug(ctx, "Configuration is a map", map[string]interface{}{
				"config_data": configData,
			})
			flattenedConfig := appconfigurationschema.RetainManagedSAML(d.Get("configuration"), configData)
			tflog.Debug(ctx, "Flattened configuration", map[string]interface{}{
				"flattened_config": flattenedConfig,
			})
			// Always set the configuration field, even if empty
			d.Set("configuration", flattenedConfig)
		} else {
			tflog.Debug(ctx, "Configuration is not a map", map[string]interface{}{
				"type": fmt.Sprintf("%T", v),
			})
			// If configuration exists but isn't a map, set an empty map
			d.Set("configuration", map[string]interface{}{})
		}
	} else {
		tflog.Debug(ctx, "No configuration found in app data")
		// If configuration doesn't exist, set an empty map
		d.Set("configuration", map[string]interface{}{})
	}

	// Handle SSO if it exists
	if v, ok := appMap["sso"]; ok {
		if ssoData, ok := v.(map[string]interface{}); ok {
			tflog.Debug(ctx, "Flattening SSO data", map[string]interface{}{
				"sso_data": ssoData,
			})
			d.Set("sso", appssoschema.Flatten(ssoData))
		}
	}

	return nil
}

// samlAppUpdate takes a pointer to the ResourceData Struct and a HTTP client and
// makes the PUT request to OneLogin to update an SAML App with its sub-resources
func samlAppUpdate(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	aid, _ := strconv.Atoi(d.Id())

	samlApp, err := samlAppBody(d, false)
	if err != nil {
		return utils.HandleSchemaError(ctx, err, utils.ErrorCategoryUpdate, "SAML App", d.Id())
	}

	client := m.(*onelogin.OneloginSDK)
	tflog.Info(ctx, "[UPDATE] Updating SAML app", map[string]interface{}{
		"id": aid,
	})

	_, err = client.UpdateApp(aid, samlApp)
	if err != nil {
		return utils.HandleAPIError(ctx, err, utils.ErrorCategoryUpdate, "SAML App", d.Id())
	}

	tflog.Info(ctx, "[UPDATED] Updated SAML app", map[string]interface{}{
		"id": aid,
	})

	return samlAppRead(ctx, d, m)
}

// samlAppDelete takes a pointer to the ResourceData Struct and a HTTP client and
// makes the DELETE request to OneLogin to delete an SAML App and its sub-resources
func samlAppDelete(ctx context.Context, d *schema.ResourceData, m interface{}) diag.Diagnostics {
	client := m.(*onelogin.OneloginSDK)

	return utils.StandardDeleteFunc(ctx, d, func(id string) (interface{}, error) {
		aid, _ := strconv.Atoi(id)
		return client.DeleteApp(aid)
	}, "SAML App")
}

// samlAppBody builds the app a create or update sends.
//
// bearer_token_wo is added after Inflate rather than put in the map, because
// d.Get cannot read it; see bearerTokenToSend.
func samlAppBody(d *schema.ResourceData, create bool) (models.App, error) {
	inflateMap := samlAppUpdateMap(d)
	if create {
		inflateMap = samlAppCreateMap(d)
	}

	app, err := appschema.Inflate(inflateMap)
	if err != nil {
		return app, err
	}
	return app, addBearerToken(d, &app, create)
}

// samlAppCreateMap builds the map handed to appschema.Inflate.
//
// Extracted so that the wiring is testable. brand_id was declared on this
// resource for a long time while never being put in this map, which no test
// could notice while the map was built inline.
func samlAppCreateMap(d *schema.ResourceData) map[string]interface{} {
	inflateMap := map[string]interface{}{
		"name":                 d.Get("name"),
		"visible":              d.Get("visible"),
		"description":          d.Get("description"),
		"notes":                d.Get("notes"),
		"connector_id":         d.Get("connector_id"),
		"allow_assumed_signin": d.Get("allow_assumed_signin"),
		"parameters":           d.Get("parameters"),
		"provisioning":         d.Get("provisioning"),
		"configuration":        d.Get("configuration"),
		"sso":                  d.Get("sso"),

		appschema.ConfigurationKindKey: appschema.ConfigurationKindSAML,
	}
	addAppAssignmentForCreate(d, inflateMap, "policy_id")
	addAppAssignmentForCreate(d, inflateMap, "brand_id")
	addAppAssignmentForCreate(d, inflateMap, "role_ids")
	return inflateMap
}

// samlAppUpdateMap builds the map handed to appschema.Inflate.
//
// Extracted so that the wiring is testable. brand_id was declared on this
// resource for a long time while never being put in this map, which no test
// could notice while the map was built inline.
func samlAppUpdateMap(d *schema.ResourceData) map[string]interface{} {
	inflateMap := map[string]interface{}{
		"id":                   d.Id(),
		"name":                 d.Get("name"),
		"description":          d.Get("description"),
		"notes":                d.Get("notes"),
		"connector_id":         d.Get("connector_id"),
		"visible":              d.Get("visible"),
		"allow_assumed_signin": d.Get("allow_assumed_signin"),
		"parameters":           d.Get("parameters"),
		"provisioning":         d.Get("provisioning"),
		"configuration":        d.Get("configuration"),
		"sso":                  d.Get("sso"),

		appschema.ConfigurationKindKey: appschema.ConfigurationKindSAML,
	}
	addAppAssignmentForUpdate(d, inflateMap, "policy_id")
	addAppAssignmentForUpdate(d, inflateMap, "brand_id")
	addAppAssignmentForUpdate(d, inflateMap, "role_ids")
	return inflateMap
}
