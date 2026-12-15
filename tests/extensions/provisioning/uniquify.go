package provisioning

import (
	namegen "github.com/rancher/shepherd/pkg/namegenerator"
	"github.com/rancher/tfp-automation/config"
)

const uniqueSuffixLength = 3

// UniquifyTerraform appends a short random suffix to the resource prefix.
func UniquifyTerraform(terraformConfig *config.TerraformConfig) *config.TerraformConfig {
	if terraformConfig.ResourcePrefix == "" {
		terraformConfig.ResourcePrefix = config.DefaultResourcePrefix
	}

	terraformConfig.ResourcePrefix = terraformConfig.ResourcePrefix + "-" + namegen.RandStringLower(uniqueSuffixLength)

	return terraformConfig
}
