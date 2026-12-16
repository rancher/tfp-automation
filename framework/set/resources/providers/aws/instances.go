package aws

import (
	"fmt"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/rancher/tfp-automation/config"
	"github.com/rancher/tfp-automation/framework/format"
	"github.com/rancher/tfp-automation/framework/set/defaults/general"
	"github.com/rancher/tfp-automation/framework/set/defaults/providers/aws"
	"github.com/zclconf/go-cty/cty"
)

const (
	auth     = "auth"
	ecr      = "ecr"
	registry = "registry"
)

// CreateAWSInstances is a function that will set the AWS instances configurations in the main.tf file.
func CreateAWSInstances(rootBody *hclwrite.Body, terraformConfig *config.TerraformConfig, terratestConfig *config.TerratestConfig,
	hostnamePrefix string) {
	configBlock := rootBody.AppendNewBlock(general.Resource, []string{aws.AwsInstance, hostnamePrefix})
	configBlockBody := configBlock.Body()

	if terraformConfig.MixedArchitecture {
		if strings.Contains(hostnamePrefix, serverOne) {
			configBlockBody.SetAttributeValue(aws.Ami, cty.StringVal(terraformConfig.AWSConfig.ARMAMI))
			configBlockBody.SetAttributeValue(aws.InstanceType, cty.StringVal(terraformConfig.AWSConfig.ARMInstanceType))
		} else {
			configBlockBody.SetAttributeValue(aws.Ami, cty.StringVal(terraformConfig.AWSConfig.AMI))
			configBlockBody.SetAttributeValue(aws.InstanceType, cty.StringVal(terraformConfig.AWSConfig.AWSInstanceType))
		}
	} else {
		configBlockBody.SetAttributeValue(aws.Ami, cty.StringVal(terraformConfig.AWSConfig.AMI))
		configBlockBody.SetAttributeValue(aws.InstanceType, cty.StringVal(terraformConfig.AWSConfig.AWSInstanceType))
	}

	configBlockBody.SetAttributeValue(aws.SubnetId, cty.StringVal(terraformConfig.AWSConfig.AWSSubnetID))

	securityGroups := format.ListOfStrings(terraformConfig.AWSConfig.AWSSecurityGroups)
	configBlockBody.SetAttributeRaw(aws.VpcSecurityGroupIds, securityGroups)
	configBlockBody.SetAttributeValue(aws.KeyName, cty.StringVal(terraformConfig.AWSConfig.AWSKeyName))

	configBlockBody.AppendNewline()

	if terraformConfig.AWSConfig.IPAddressType == aws.IPv6 {
		configBlockBody.SetAttributeValue(aws.EnablePrimaryIPv6, cty.BoolVal(true))
		configBlockBody.SetAttributeValue(aws.IPV6AddressCount, cty.NumberIntVal(1))

		metadataOptionsBlock := configBlockBody.AppendNewBlock(metadataOptions, nil)
		metadataOptionsBlockBody := metadataOptionsBlock.Body()

		metadataOptionsBlockBody.SetAttributeValue(httpProtocolIPv6, cty.StringVal(terraformConfig.AWSConfig.HTTPProtocolIPv6))
		configBlockBody.AppendNewline()
	}

	rootBlockDevice := configBlockBody.AppendNewBlock(aws.RootBlockDevice, nil)
	rootBlockDeviceBody := rootBlockDevice.Body()

	if strings.Contains(hostnamePrefix, general.Registry) || strings.Contains(hostnamePrefix, auth) || strings.Contains(hostnamePrefix, ecr) {
		rootBlockDeviceBody.SetAttributeValue(aws.VolumeSize, cty.NumberIntVal(terraformConfig.AWSConfig.RegistryRootSize))
	} else {
		rootBlockDeviceBody.SetAttributeValue(aws.VolumeSize, cty.NumberIntVal(terraformConfig.AWSConfig.AWSRootSize))
	}

	configBlockBody.AppendNewline()

	tagsBlock := configBlockBody.AppendNewBlock(general.Tags+" =", nil)
	tagsBlockBody := tagsBlock.Body()

	expression := fmt.Sprintf(`"%s`, terraformConfig.ResourcePrefix+"-"+hostnamePrefix+`"`)
	tags := hclwrite.Tokens{
		{Type: hclsyntax.TokenIdent, Bytes: []byte(expression)},
	}

	tagsBlockBody.SetAttributeRaw(aws.Name, tags)
	setResourceTags(tagsBlockBody, terraformConfig)

	configBlockBody.AppendNewline()

	connectionBlock := configBlockBody.AppendNewBlock(general.Connection, nil)
	connectionBlockBody := connectionBlock.Body()

	connectionBlockBody.SetAttributeValue(general.Type, cty.StringVal(general.Ssh))
	connectionBlockBody.SetAttributeValue(general.User, cty.StringVal(terraformConfig.AWSConfig.AWSUser))
	hostExpression := general.Self + "." + general.PublicIp
	host := hclwrite.Tokens{
		{Type: hclsyntax.TokenIdent, Bytes: []byte(hostExpression)},
	}

	connectionBlockBody.SetAttributeRaw(general.Host, host)

	keyPathExpression := general.File + `("` + terraformConfig.PrivateKeyPath + `")`
	keyPath := hclwrite.Tokens{
		{Type: hclsyntax.TokenIdent, Bytes: []byte(keyPathExpression)},
	}

	connectionBlockBody.SetAttributeRaw(general.PrivateKey, keyPath)
	connectionBlockBody.SetAttributeValue(aws.Timeout, cty.StringVal(terraformConfig.AWSConfig.Timeout))

	configBlockBody.AppendNewline()

	provisionerBlock := configBlockBody.AppendNewBlock(general.Provisioner, []string{general.RemoteExec})
	provisionerBlockBody := provisionerBlock.Body()

	provisionerBlockBody.SetAttributeValue(general.Inline, cty.ListVal([]cty.Value{
		cty.StringVal("echo Connected!!!"),
	}))
}

// CreateAirgappedAWSInstances is a function that will set the AWS instances configurations in the main.tf file.
func CreateAirgappedAWSInstances(rootBody *hclwrite.Body, terraformConfig *config.TerraformConfig, hostnamePrefix string) {
	configBlock := rootBody.AppendNewBlock(general.Resource, []string{aws.AwsInstance, hostnamePrefix})
	configBlockBody := configBlock.Body()

	configBlockBody.SetAttributeValue(aws.AssociatePublicIPAddress, cty.BoolVal(false))
	configBlockBody.SetAttributeValue(aws.Ami, cty.StringVal(terraformConfig.AWSConfig.AMI))
	configBlockBody.SetAttributeValue(aws.InstanceType, cty.StringVal(terraformConfig.AWSConfig.AWSInstanceType))
	configBlockBody.SetAttributeValue(aws.SubnetId, cty.StringVal(terraformConfig.AWSConfig.AWSSubnetID))

	securityGroups := format.ListOfStrings(terraformConfig.AWSConfig.AWSSecurityGroups)
	configBlockBody.SetAttributeRaw(aws.VpcSecurityGroupIds, securityGroups)
	configBlockBody.SetAttributeValue(aws.KeyName, cty.StringVal(terraformConfig.AWSConfig.AWSKeyName))
	configBlockBody.AppendNewline()

	rootBlockDevice := configBlockBody.AppendNewBlock(aws.RootBlockDevice, nil)
	rootBlockDeviceBody := rootBlockDevice.Body()
	rootBlockDeviceBody.SetAttributeValue(aws.VolumeSize, cty.NumberIntVal(terraformConfig.AWSConfig.AWSRootSize))

	configBlockBody.AppendNewline()

	tagsBlock := configBlockBody.AppendNewBlock(general.Tags+" =", nil)
	tagsBlockBody := tagsBlock.Body()

	expression := fmt.Sprintf(`"%s`, terraformConfig.ResourcePrefix+"-"+hostnamePrefix+`"`)
	tags := hclwrite.Tokens{
		{Type: hclsyntax.TokenIdent, Bytes: []byte(expression)},
	}

	tagsBlockBody.SetAttributeRaw(aws.Name, tags)
	setResourceTags(tagsBlockBody, terraformConfig)

	configBlockBody.AppendNewline()

	connectionBlock := configBlockBody.AppendNewBlock(general.Connection, nil)
	connectionBlockBody := connectionBlock.Body()

	connectionBlockBody.SetAttributeValue(general.Type, cty.StringVal(general.Ssh))
	connectionBlockBody.SetAttributeValue(general.User, cty.StringVal(terraformConfig.AWSConfig.AWSUser))
	var hostExpression string
	if terraformConfig.AWSConfig.IPAddressType == aws.IPv6 {
		hostExpression = general.Self + "." + general.IPV6Addresses + `[0]`
	} else {
		hostExpression = general.Self + "." + general.PrivateIp
	}

	host := hclwrite.Tokens{
		{Type: hclsyntax.TokenIdent, Bytes: []byte(hostExpression)},
	}

	connectionBlockBody.SetAttributeRaw(general.Host, host)

	keyPathExpression := general.File + `("` + terraformConfig.PrivateKeyPath + `")`
	keyPath := hclwrite.Tokens{
		{Type: hclsyntax.TokenIdent, Bytes: []byte(keyPathExpression)},
	}

	connectionBlockBody.SetAttributeRaw(general.PrivateKey, keyPath)
	connectionBlockBody.SetAttributeValue(aws.Timeout, cty.StringVal(terraformConfig.AWSConfig.Timeout))
}

// CreateCustomClusterAWSInstances is a function that will set the AWS instances configurations in the main.tf file for a RKE2/K3s cluster.
func CreateCustomClusterAWSInstances(rootBody *hclwrite.Body, terraformConfig *config.TerraformConfig, terratestConfig *config.TerratestConfig,
	hostnamePrefix, ami, instanceType string, count int64) {
	configBlock := rootBody.AppendNewBlock(general.Resource, []string{aws.AwsInstance, hostnamePrefix})
	configBlockBody := configBlock.Body()

	configBlockBody.SetAttributeValue(general.Count, cty.NumberIntVal(count))
	configBlockBody.SetAttributeValue(aws.Ami, cty.StringVal(ami))
	configBlockBody.SetAttributeValue(aws.InstanceType, cty.StringVal(instanceType))

	configBlockBody.SetAttributeValue(aws.SubnetId, cty.StringVal(terraformConfig.AWSConfig.AWSSubnetID))

	securityGroups := format.ListOfStrings(terraformConfig.AWSConfig.AWSSecurityGroups)
	configBlockBody.SetAttributeRaw(aws.VpcSecurityGroupIds, securityGroups)
	configBlockBody.SetAttributeValue(aws.KeyName, cty.StringVal(terraformConfig.AWSConfig.AWSKeyName))

	configBlockBody.AppendNewline()

	rootBlockDevice := configBlockBody.AppendNewBlock(aws.RootBlockDevice, nil)
	rootBlockDeviceBody := rootBlockDevice.Body()

	rootBlockDeviceBody.SetAttributeValue(aws.VolumeSize, cty.NumberIntVal(terraformConfig.AWSConfig.AWSRootSize))

	configBlockBody.AppendNewline()

	tagsBlock := configBlockBody.AppendNewBlock(general.Tags+" =", nil)
	tagsBlockBody := tagsBlock.Body()

	expression := fmt.Sprintf(`"%s-${`+general.Count+`.`+general.Index+`}"`, terraformConfig.ResourcePrefix+"-"+hostnamePrefix)
	tags := hclwrite.Tokens{
		{Type: hclsyntax.TokenIdent, Bytes: []byte(expression)},
	}

	tagsBlockBody.SetAttributeRaw(aws.Name, tags)
	setResourceTags(tagsBlockBody, terraformConfig)

	configBlockBody.AppendNewline()

	connectionBlock := configBlockBody.AppendNewBlock(general.Connection, nil)
	connectionBlockBody := connectionBlock.Body()

	connectionBlockBody.SetAttributeValue(general.Type, cty.StringVal(general.Ssh))
	connectionBlockBody.SetAttributeValue(general.User, cty.StringVal(terraformConfig.AWSConfig.AWSUser))
	hostExpression := general.Self + "." + general.PublicIp
	host := hclwrite.Tokens{
		{Type: hclsyntax.TokenIdent, Bytes: []byte(hostExpression)},
	}

	connectionBlockBody.SetAttributeRaw(general.Host, host)

	keyPathExpression := general.File + `("` + terraformConfig.PrivateKeyPath + `")`
	keyPath := hclwrite.Tokens{
		{Type: hclsyntax.TokenIdent, Bytes: []byte(keyPathExpression)},
	}

	connectionBlockBody.SetAttributeRaw(general.PrivateKey, keyPath)
	connectionBlockBody.SetAttributeValue(aws.Timeout, cty.StringVal(terraformConfig.AWSConfig.Timeout))

	configBlockBody.AppendNewline()

	provisionerBlock := configBlockBody.AppendNewBlock(general.Provisioner, []string{general.RemoteExec})
	provisionerBlockBody := provisionerBlock.Body()

	provisionerBlockBody.SetAttributeValue(general.Inline, cty.ListVal([]cty.Value{
		cty.StringVal("echo Connected!!!"),
	}))
}

// setResourceTags sets the configured AWS tags directly on an instance. The provider default_tags also carry them, but tagging the
// instance itself means its tags do not depend on which provider block the instance is created under.
func setResourceTags(tagsBlockBody *hclwrite.Body, terraformConfig *config.TerraformConfig) {
	keys := make([]string, 0, len(terraformConfig.AWSConfig.Tags))
	for key := range terraformConfig.AWSConfig.Tags {
		if hclsyntax.ValidIdentifier(key) && key != aws.Name {
			keys = append(keys, key)
		}
	}

	sort.Strings(keys)

	for _, key := range keys {
		tagsBlockBody.SetAttributeValue(key, cty.StringVal(terraformConfig.AWSConfig.Tags[key]))
	}
}
