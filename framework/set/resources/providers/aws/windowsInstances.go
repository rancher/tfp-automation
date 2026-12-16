package aws

import (
	"fmt"
	"strings"

	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/rancher/tfp-automation/config"
	"github.com/rancher/tfp-automation/defaults/clustertypes"
	"github.com/rancher/tfp-automation/defaults/modules"
	"github.com/rancher/tfp-automation/framework/format"
	"github.com/rancher/tfp-automation/framework/set/defaults/general"
	"github.com/rancher/tfp-automation/framework/set/defaults/providers/aws"
	customnodepools "github.com/rancher/tfp-automation/framework/set/provisioning/custom/nodepools"
	"github.com/zclconf/go-cty/cty"
)

const (
	userData = `<<-EOF
              <powershell>
              winrm quickconfig -q
              winrm set winrm/config/service '@{AllowUnencrypted="true"}'
              winrm set winrm/config/service/auth '@{Basic="true"}'

              netsh advfirewall firewall add rule name="WinRM HTTP" dir=in action=allow protocol=TCP localport=5985
              netsh advfirewall firewall add rule name="WinRM HTTPS" dir=in action=allow protocol=TCP localport=5986
              </powershell>
              EOF`
)

// CreateWindowsAWSInstances is a function that will set the Windows AWS instances configurations in the main.tf file.
func CreateWindowsAWSInstances(rootBody *hclwrite.Body, terraformConfig *config.TerraformConfig, terratestConfig *config.TerratestConfig,
	hostnamePrefix string) {
	configBlock := rootBody.AppendNewBlock(general.Resource, []string{aws.AwsInstance, hostnamePrefix + "-windows"})
	configBlockBody := configBlock.Body()

	configBlockBody.SetAttributeValue(general.Count, cty.NumberIntVal(customnodepools.WindowsNodeCount(terratestConfig)))

	if strings.Contains(terraformConfig.Module, clustertypes.WINDOWS) && strings.Contains(terraformConfig.Module, "2019") {
		configBlockBody.SetAttributeValue(aws.Ami, cty.StringVal(terraformConfig.AWSConfig.Windows2019AMI))
	} else if strings.Contains(terraformConfig.Module, clustertypes.WINDOWS) && strings.Contains(terraformConfig.Module, "2022") {
		configBlockBody.SetAttributeValue(aws.Ami, cty.StringVal(terraformConfig.AWSConfig.Windows2022AMI))
	} else if strings.Contains(terraformConfig.Module, clustertypes.WINDOWS) && strings.Contains(terraformConfig.Module, "2025") {
		configBlockBody.SetAttributeValue(aws.Ami, cty.StringVal(terraformConfig.AWSConfig.Windows2025AMI))
	}

	configBlockBody.SetAttributeValue(aws.InstanceType, cty.StringVal(terraformConfig.AWSConfig.WindowsInstanceType))
	configBlockBody.SetAttributeValue(aws.SubnetId, cty.StringVal(terraformConfig.AWSConfig.AWSSubnetID))

	securityGroups := format.ListOfStrings(terraformConfig.AWSConfig.AWSSecurityGroups)
	configBlockBody.SetAttributeRaw(aws.VpcSecurityGroupIds, securityGroups)
	configBlockBody.SetAttributeValue(aws.KeyName, cty.StringVal(terraformConfig.AWSConfig.WindowsKeyName))

	configBlockBody.AppendNewline()

	rootBlockDevice := configBlockBody.AppendNewBlock(aws.RootBlockDevice, nil)
	rootBlockDeviceBody := rootBlockDevice.Body()

	rootBlockDeviceBody.SetAttributeValue(aws.VolumeSize, cty.NumberIntVal(terraformConfig.AWSConfig.AWSRootSize))

	configBlockBody.AppendNewline()

	tagsBlock := configBlockBody.AppendNewBlock(general.Tags+" =", nil)
	tagsBlockBody := tagsBlock.Body()

	expression := fmt.Sprintf(`"%s-windows-${`+general.Count+`.`+general.Index+`}"`, terraformConfig.ResourcePrefix)
	tags := hclwrite.Tokens{
		{Type: hclsyntax.TokenIdent, Bytes: []byte(expression)},
	}

	tagsBlockBody.SetAttributeRaw(aws.Name, tags)
	setResourceTags(tagsBlockBody, terraformConfig)

	configBlockBody.AppendNewline()

	configBlockBody.SetAttributeValue(general.UserData, cty.StringVal(userData))
	configBlockBody.AppendNewline()

	connectionBlock := configBlockBody.AppendNewBlock(general.Connection, nil)
	connectionBlockBody := connectionBlock.Body()

	if strings.Contains(terraformConfig.Module, clustertypes.WINDOWS) && !strings.Contains(terraformConfig.Module, "2019") {
		connectionBlockBody.SetAttributeValue(general.Type, cty.StringVal(general.Ssh))
		connectionBlockBody.SetAttributeValue(general.User, cty.StringVal(terraformConfig.AWSConfig.WindowsAWSUser))

		keyPathExpression := general.File + `("` + terraformConfig.WindowsPrivateKeyPath + `")`
		keyPath := hclwrite.Tokens{
			{Type: hclsyntax.TokenIdent, Bytes: []byte(keyPathExpression)},
		}

		connectionBlockBody.SetAttributeRaw(general.PrivateKey, keyPath)
		connectionBlockBody.SetAttributeValue(general.TargetPlatform, cty.StringVal(general.Windows))
	} else if strings.Contains(terraformConfig.Module, clustertypes.WINDOWS) && strings.Contains(terraformConfig.Module, "2019") {
		connectionBlockBody.SetAttributeValue(general.Type, cty.StringVal(general.WinRM))
		connectionBlockBody.SetAttributeValue(general.User, cty.StringVal(terraformConfig.AWSConfig.WindowsAWSUser))
		connectionBlockBody.SetAttributeValue(general.Password, cty.StringVal(terraformConfig.AWSConfig.Windows2019Password))
		connectionBlockBody.SetAttributeValue(general.Insecure, cty.BoolVal(true))
		connectionBlockBody.SetAttributeValue(general.UseNTLM, cty.BoolVal(true))
		connectionBlockBody.SetAttributeValue(aws.Timeout, cty.StringVal(terraformConfig.AWSConfig.Timeout))
	}

	hostExpression := general.Self + "." + general.PublicIp
	host := hclwrite.Tokens{
		{Type: hclsyntax.TokenIdent, Bytes: []byte(hostExpression)},
	}

	connectionBlockBody.SetAttributeRaw(general.Host, host)

	connectionBlockBody.SetAttributeValue(aws.Timeout, cty.StringVal(terraformConfig.AWSConfig.Timeout))
	configBlockBody.AppendNewline()

	if terraformConfig.Module == modules.ImportedAWSRKE2Windows2019 || terraformConfig.Module == modules.ImportedAWSRKE2Windows2022 {
		nonWindowsNodeCount := customnodepools.TotalNodeCount(terratestConfig)
		dependsOnResources := make([]string, 0, nonWindowsNodeCount)

		for i := int64(2); i <= nonWindowsNodeCount; i++ {
			dependsOnResources = append(dependsOnResources, fmt.Sprintf("%s.%s_server%d", general.NullResource, terraformConfig.ResourcePrefix, i))
		}

		dependsOnServer := "[]"
		if len(dependsOnResources) > 0 {
			dependsOnServer = `[` + strings.Join(dependsOnResources, ", ") + `]`
		}

		server := hclwrite.Tokens{
			{Type: hclsyntax.TokenIdent, Bytes: []byte(dependsOnServer)},
		}

		configBlockBody.AppendNewline()
		configBlockBody.SetAttributeRaw(general.DependsOn, server)
	}
}
