package onelogin

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/onelogin/onelogin-go-sdk/v4/pkg/onelogin"

	"github.com/onelogin/terraform-provider-onelogin/utils"
)

// appConfigurationImporter returns an importer that writes the app's whole
// configuration, rendered by flatten, to state before the read that follows an
// import.
//
// That read keeps only the configuration keys already in state
// (appconfigurationschema.RetainManaged), and records nothing from an empty
// state so that an app with no configuration block converges. Without this an
// imported app's configuration would be empty.
func appConfigurationImporter(resourceType string, flatten func(map[string]interface{}) map[string]interface{}) schema.StateContextFunc {
	return func(ctx context.Context, d *schema.ResourceData, m interface{}) ([]*schema.ResourceData, error) {
		aid, err := strconv.Atoi(d.Id())
		if err != nil {
			return nil, fmt.Errorf("%s ID must be a number, got %q", resourceType, d.Id())
		}

		result, err := m.(*onelogin.OneloginSDK).GetAppByID(aid, nil)
		if utils.IsNotFoundError(err) {
			return nil, fmt.Errorf("%s %d not found", resourceType, aid)
		}
		if err != nil {
			return nil, fmt.Errorf("reading %s %d: %w", resourceType, aid, err)
		}
		if result == nil {
			return nil, fmt.Errorf("%s %d not found", resourceType, aid)
		}
		appMap, ok := result.(map[string]interface{})
		if !ok {
			return nil, fmt.Errorf("failed to parse %s %d response", resourceType, aid)
		}

		config, _ := appMap["configuration"].(map[string]interface{})
		if err := d.Set("configuration", flatten(config)); err != nil {
			return nil, err
		}
		return []*schema.ResourceData{d}, nil
	}
}
