package state

import "sync"

type appState struct {
	StageMsg string
	ErrorMsg string
	Mutex    sync.Mutex
}

var State = &appState{}

var ClusterStageMessage = []string{
	"Please do not close this window while the setup is in progress.",
	"\n\nAirgap RKE2/K3S Cluster : ~35 minutes",
	"\nDualstack RKE2/K3S Cluster : ~5 minutes",
	"\nIPv6 RKE2/K3S Cluster : ~5 minutes",
	"\nStandard RKE2/K3S Cluster : ~5 minutes",
	"\nProxy RKE2/K3S Cluster : ~5 minutes",
	"\n\nThe cluster access information will be displayed once the setup successfully finishes.",
}

var RancherStageMessage = []string{
	"Please do not close this window while the setup is in progress.",
	"\n\nAirgap Rancher : ~45 minutes",
	"\nDualstack Rancher : ~15 minutes",
	"\nIPv6 Rancher : ~15 minutes",
	"\nStandard Rancher : ~15 minutes",
	"\nProxy Rancher : ~15 minutes",
	"\nRegistry Rancher : ~2.5 hours",
	"\n\nThe Rancher URL will be displayed once the setup successfully finishes.",
}

var RegistryStageMessage = []string{
	"Please do not close this window while the setup is in progress.",
	"\n\nAll Registries : ~2 hours",
	"\nAuthenticated Registry : ~40 minutes",
	"\nNon-Authenticated Registry : ~25 minutes",
	"\nECR : ~30 minutes",
	"\n\nThe registry access information will be displayed once the setup successfully finishes.",
}
