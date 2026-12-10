package hosted

import (
	"os"
	"testing"

	"github.com/rancher/shepherd/pkg/config/operations"
	"github.com/rancher/shepherd/pkg/session"
	infraConfig "github.com/rancher/tests/validation/recurring/infrastructure/config"
	"github.com/rancher/tfp-automation/config"
	"github.com/rancher/tfp-automation/defaults/keypath"
	"github.com/rancher/tfp-automation/defaults/providers"
	"github.com/rancher/tfp-automation/framework"
	"github.com/rancher/tfp-automation/framework/set/resources/hosted"
	"github.com/rancher/tfp-automation/framework/set/resources/rancher2"
	rancherinternal "github.com/rancher/tfp-automation/tests/infrastructure/ranchers/internal"
	ranchersetup "github.com/rancher/tfp-automation/tests/infrastructure/ranchers/setup"
	"github.com/stretchr/testify/require"
)

// CreateHostedClusterRancher is a function that creates a hosted-cluster Rancher setup, either via CLI or web application
func CreateHostedClusterRancher(t *testing.T, provider string, cattleConfig map[string]any) error {
	os.Getenv("CLOUD_PROVIDER_VERSION")

	rancherConfig, terraformConfig, terratestConfig, standaloneConfig := config.LoadTFPConfigs(cattleConfig)

	if provider != "" {
		terraformConfig.Provider = provider
	}

	_, keyPath := rancher2.SetKeyPath(keypath.HostedKeyPath, terratestConfig.PathToRepo, terraformConfig.Provider)
	terraformOptions := framework.Setup(t, terraformConfig, terratestConfig, keyPath)

	_, err := hosted.CreateMainTF(t, terraformOptions, keyPath, rancherConfig, terraformConfig.RancherTerraformConfig(), terratestConfig)
	if err != nil {
		return err
	}

	if terraformConfig.Provider != providers.AKS && terraformConfig.Provider != providers.EKS {
		// For providers that do not have built-in DNS records, this will update the Rancher server URL.
		_, err = operations.ReplaceValue([]string{"rancher", "host"}, terraformConfig.Standalone.RancherHostname, cattleConfig)
		require.NoError(t, err)
	}

	rancherConfig, terraformConfig, terratestConfig, standaloneConfig = config.LoadTFPConfigs(cattleConfig)
	infraConfig.WriteConfigToFile(os.Getenv(rancherinternal.ConfigEnvironmentKey), cattleConfig)

	testSession := session.NewSession()

	_, err = ranchersetup.PostRancherSetup(t, terraformOptions, rancherConfig, standaloneConfig, testSession, terraformConfig.Standalone.RancherHostname, keyPath, false)
	if err != nil {
		return err
	}

	return nil
}
