package standard

import (
	"context"
	"os"
	"testing"

	"github.com/gruntwork-io/terratest/modules/terraform"
	"github.com/hashicorp/hcl/v2/hclwrite"
	shepherdConfig "github.com/rancher/shepherd/clients/rancher"
	"github.com/rancher/tfp-automation/config"
	"github.com/rancher/tfp-automation/defaults/configs"
	"github.com/rancher/tfp-automation/defaults/providers"
	"github.com/rancher/tfp-automation/framework/cleanup"
	"github.com/rancher/tfp-automation/framework/scripts"
	"github.com/rancher/tfp-automation/framework/set/resources/k3s"
	tunnel "github.com/rancher/tfp-automation/framework/set/resources/providers"
	"github.com/rancher/tfp-automation/framework/set/resources/rke2"
	"github.com/rancher/tfp-automation/framework/set/resources/standard/rancher"
	"github.com/sirupsen/logrus"
)

const (
	googleLoadBalancerAddress = "google_load_balancer_ip_address"
	linodeBalancerHostname    = "linode_node_balancer_hostname"

	serverOne           = "server1"
	serverTwo           = "server2"
	serverThree         = "server3"
	serverOnePublicIP   = "server1_public_ip"
	serverOnePrivateIP  = "server1_private_ip"
	serverTwoPublicIP   = "server2_public_ip"
	serverThreePublicIP = "server3_public_ip"

	sslipioSuffix  = ".sslip.io"
	terraformConst = "terraform"
)

// CreateMainTF is a helper function that will create the main.tf file for creating a Rancher server.
func CreateMainTF(t *testing.T, terraformOptions *terraform.Options, keyPath string, rancherConfig *shepherdConfig.Config,
	terraformConfig *config.TerraformConfig, terratestConfig *config.TerratestConfig) (string, error) {
	var file *os.File
	file = OpenFile(file, keyPath)
	defer file.Close()

	newFile := hclwrite.NewEmptyFile()
	rootBody := newFile.Body()

	tfBlock := rootBody.AppendNewBlock(terraformConst, nil)
	tfBlockBody := tfBlock.Body()

	var err error
	var loadBalancerHostname string

	instances := []string{serverOne, serverTwo, serverThree}

	providerTunnel := tunnel.TunnelToProvider(terraformConfig.Provider)
	file, err = providerTunnel.CreateNonAirgap(file, newFile, tfBlockBody, rootBody, terraformConfig, terratestConfig, instances)
	if err != nil {
		return "", err
	}

	_, err = scripts.InitAndApplyE(t, terraformOptions)
	if err != nil {
		if *rancherConfig.Cleanup {
			logrus.Infof("Error while creating resources. Cleaning up...")
			cleanup.Cleanup(t, terraformOptions, keyPath)
		}

		return "", err
	}

	switch terraformConfig.Provider {
	case providers.Google:
		loadBalancerHostname = terraform.OutputContext(t, context.Background(), terraformOptions, googleLoadBalancerAddress) + sslipioSuffix
		terraformConfig.Standalone.RancherHostname = loadBalancerHostname
	case providers.Linode:
		loadBalancerHostname = terraform.OutputContext(t, context.Background(), terraformOptions, linodeBalancerHostname)
		terraformConfig.Standalone.RancherHostname = loadBalancerHostname
	case providers.Harvester, providers.Vsphere:
		loadBalancerHostname = terraform.OutputContext(t, context.Background(), terraformOptions, serverOnePublicIP) + sslipioSuffix
		terraformConfig.Standalone.RancherHostname = loadBalancerHostname
	}

	serverOnePublicIP := terraform.OutputContext(t, context.Background(), terraformOptions, serverOnePublicIP)
	serverOnePrivateIP := terraform.OutputContext(t, context.Background(), terraformOptions, serverOnePrivateIP)
	serverTwoPublicIP := terraform.OutputContext(t, context.Background(), terraformOptions, serverTwoPublicIP)
	serverThreePublicIP := terraform.OutputContext(t, context.Background(), terraformOptions, serverThreePublicIP)

	file = OpenFile(file, keyPath)
	switch terraformConfig.LocalCluster {
	case "k3s":
		logrus.Infof("Creating K3S cluster...")
		file, err = k3s.CreateK3SCluster(file, newFile, rootBody, terraformConfig, terratestConfig, serverOnePublicIP, serverOnePrivateIP, serverTwoPublicIP, serverThreePublicIP)
		if err != nil {
			return "", err
		}
	case "rke2":
		logrus.Infof("Creating RKE2 cluster...")
		file, err = rke2.CreateRKE2Cluster(file, newFile, rootBody, terraformConfig, terratestConfig, serverOnePublicIP, serverOnePrivateIP, serverTwoPublicIP, serverThreePublicIP)
		if err != nil {
			return "", err
		}
	}

	_, err = scripts.InitAndApplyE(t, terraformOptions)
	if err != nil {
		if *rancherConfig.Cleanup {
			logrus.Infof("Error while creating local cluster. Cleaning up...")
			cleanup.Cleanup(t, terraformOptions, keyPath)
		}

		return "", err
	}

	file = OpenFile(file, keyPath)
	logrus.Infof("Creating Rancher server...")
	file, err = rancher.CreateRancher(file, newFile, rootBody, terraformConfig, terratestConfig, serverOnePublicIP)
	if err != nil {
		return "", err
	}

	_, err = scripts.InitAndApplyE(t, terraformOptions)
	if err != nil {
		if *rancherConfig.Cleanup {
			logrus.Infof("Error while creating Rancher server. Cleaning up...")
			cleanup.Cleanup(t, terraformOptions, keyPath)
		}

		return "", err
	}

	return serverOnePublicIP, nil
}

// OpenFile is a helper function that will open the main.tf file.
func OpenFile(file *os.File, keyPath string) *os.File {
	file, err := os.Create(keyPath + configs.MainTF)
	if err != nil {
		logrus.Infof("Failed to reset/overwrite main.tf file. Error: %v", err)
		return nil
	}

	return file
}
