package main

import (
	"context"
	"errors"
	"fmt"
	"net/rpc"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

const (
	agentRPCQuickReadTimeout    = 20 * time.Second
	agentRPCStandardReadTimeout = 60 * time.Second
	// The host identity: the Agent asks a busy systemd for about half a
	// minute before it says that it got no answer (internal/hostplatform).
	agentRPCHostIdentityTimeout = 45 * time.Second
	agentRPCNetworkReadTimeout  = 2 * time.Minute
	// The install preview: longer than the Agent's own bound (225 s).
	agentRPCInstallPreviewTimeout = serviceInstallPreviewBound
	agentRPCMutationTimeout       = 3 * time.Minute
	agentRPCDatabaseTimeout       = 10 * time.Minute
	agentRPCDeploymentTimeout     = 20 * time.Minute
	// A zone's publication on a slow server: the Agent asks for its proof up
	// to four times, two minutes each, and its undo has five minutes of its own.
	agentRPCDNSPublicationTimeout = 20 * time.Minute
	agentRPCBulkImportTimeout     = 30 * time.Minute
	// The Agent tries this check twice, 45 s each with 5 s between
	// (cmd/agent/mail_enrollment_preview_linux.go).
	agentRPCMailEnrollmentPreviewTimeout = 2 * time.Minute
	// alpha.118: a whole-site malware scan or WordPress copy; the Agent
	// bounds its own work at two hours.
	agentRPCSiteLongTimeout = 135 * time.Minute
	// Search inside messages: one mailbox is indexed in one call; the Agent
	// bounds it at six hours.
	agentRPCMailSearchMailboxTimeout = 6*time.Hour + 5*time.Minute
	// Nightly copies of mailboxes: one mailbox is copied in one call; the
	// Agent bounds it at twenty minutes.
	agentRPCMailNightTimeout = 25 * time.Minute
)

type agentRPCEffect uint8

const (
	agentRPCEffectInvalid agentRPCEffect = iota
	agentRPCEffectRead
	agentRPCEffectControl
	agentRPCEffectHostMutation
	agentRPCEffectHostRepairMutation
	// agentRPCEffectAccessNarrowing (alpha.130, D5) only takes access away
	// (an address out of CelikPanel's own nftables filter), uses no package
	// or service manager and therefore needs no host identity: a closing
	// must not wait for a server that never finishes starting.
	agentRPCEffectAccessNarrowing
)

type agentRPCCapability string

const (
	agentRPCCapabilityPackageLifecycle agentRPCCapability = "package.lifecycle"
	agentRPCCapabilityServiceLifecycle agentRPCCapability = "service.lifecycle"
	agentRPCCapabilityHostConfig       agentRPCCapability = "host.config"
	agentRPCCapabilityHostingSite      agentRPCCapability = "hosting.site"
	agentRPCCapabilityHostingVHost     agentRPCCapability = "hosting.vhost"
	agentRPCCapabilityHostingApp       agentRPCCapability = "hosting.app"
	agentRPCCapabilityCertificate      agentRPCCapability = "certificate"
	agentRPCCapabilityFirewall         agentRPCCapability = "firewall"
	agentRPCCapabilityDNS              agentRPCCapability = "dns"
	agentRPCCapabilityMail             agentRPCCapability = "mail"
	agentRPCCapabilityFilesystem       agentRPCCapability = "filesystem"
	agentRPCCapabilityCron             agentRPCCapability = "cron"
	agentRPCCapabilityBackup           agentRPCCapability = "backup"
	agentRPCCapabilityRuntimeNode      agentRPCCapability = "runtime.node"
	agentRPCCapabilityVPN              agentRPCCapability = "vpn"
	agentRPCCapabilityDatabase         agentRPCCapability = "database"
	agentRPCCapabilitySystemSQLite     agentRPCCapability = "system-sqlite"
	agentRPCCapabilitySystemUpdate     agentRPCCapability = "system-update"
)

var validAgentRPCCapabilities = map[agentRPCCapability]struct{}{
	agentRPCCapabilityPackageLifecycle: {},
	agentRPCCapabilityServiceLifecycle: {},
	agentRPCCapabilityHostConfig:       {},
	agentRPCCapabilityHostingSite:      {},
	agentRPCCapabilityHostingVHost:     {},
	agentRPCCapabilityHostingApp:       {},
	agentRPCCapabilityCertificate:      {},
	agentRPCCapabilityFirewall:         {},
	agentRPCCapabilityDNS:              {},
	agentRPCCapabilityMail:             {},
	agentRPCCapabilityFilesystem:       {},
	agentRPCCapabilityCron:             {},
	agentRPCCapabilityBackup:           {},
	agentRPCCapabilityRuntimeNode:      {},
	agentRPCCapabilityVPN:              {},
	agentRPCCapabilityDatabase:         {},
	agentRPCCapabilitySystemSQLite:     {},
	agentRPCCapabilitySystemUpdate:     {},
}

type agentRPCPolicy struct {
	timeout    time.Duration
	effect     agentRPCEffect
	capability agentRPCCapability
}

func (p agentRPCPolicy) validate() error {
	if p.timeout <= 0 {
		return errors.New("timeout must be positive")
	}
	switch p.effect {
	case agentRPCEffectRead, agentRPCEffectControl:
		if p.capability != "" {
			return errors.New("read/control policy carries a host capability")
		}
		return nil
	case agentRPCEffectAccessNarrowing:
		if p.capability != agentRPCCapabilityFirewall {
			return errors.New("access narrowing policy must carry the firewall capability")
		}
		return nil
	case agentRPCEffectHostMutation, agentRPCEffectHostRepairMutation:
		if _, ok := validAgentRPCCapabilities[p.capability]; !ok {
			return errors.New("host mutation policy lacks a known capability")
		}
		return nil
	default:
		return errors.New("effect is invalid")
	}
}

type agentRPCAuthorizationGroup struct {
	effect     agentRPCEffect
	capability agentRPCCapability
	methods    []string
}

func agentRPCAuthGroup(effect agentRPCEffect, capability agentRPCCapability, methods string) agentRPCAuthorizationGroup {
	return agentRPCAuthorizationGroup{effect, capability, strings.Fields(methods)}
}

var agentRPCAuthorizationGroups = []agentRPCAuthorizationGroup{
	agentRPCAuthGroup(agentRPCEffectRead, "", `
		Agent.InspectSiteFile Agent.InspectSitePool Agent.InspectAppUnit Agent.SitePHPSettingsV1
		Agent.AppUnitLogs Agent.AppUnitStatus Agent.CheckInstalledServices Agent.CheckRBL
		Agent.CheckSystemSQLiteDatabase Agent.DNSBackendReadiness Agent.DNSClusterReadiness
		Agent.DNSEngineRollbackEvidenceV1
		Agent.DNSSECStatus Agent.DovecotStats Agent.Fail2banConfig Agent.Fail2banStatus
		Agent.FirewallStatus Agent.GetAccessLogs Agent.GetCertificateInfo Agent.GetConfig
		Agent.GetDKIMStatus Agent.GetErrorLogs Agent.GetExtendedPHPConfig Agent.GetMailPolicy
		Agent.GetMailQuotaStatus Agent.GetMySQLConfig Agent.GetPHPConfig Agent.GetPHPConfiguration
		Agent.GetPHPExtensions Agent.GetPHPLogs Agent.GetPHPPoolConfig Agent.GetPHPPools
		Agent.GetServices Agent.HostPlatform Agent.InspectBackup Agent.BackupContentsV1 Agent.InspectCpmove
		Agent.InspectInstalledCertificate Agent.InstalledPackageVersionsV1 Agent.InstalledRepoPackages Agent.InstalledServiceIDs
		Agent.InstalledServiceIDsStrict Agent.ListBackups Agent.ListCronJobs Agent.ListFiles
		Agent.CheckMailCopyV1 Agent.MailCopyStatusV1
		Agent.MailSearchStatusV1
		Agent.MailBackCopiesV1 Agent.MailBackStatusV1 Agent.MailBackMessagesV1 Agent.MailBackRunningV1
		Agent.MailEngineStateV1 Agent.MailEngineRunStateV1
		Agent.ListNodeLTS Agent.ListNodeVersions Agent.ListServiceInstances
		Agent.ListSystemSQLiteDatabases Agent.MailFilterWiringState Agent.MailHealth
		Agent.NginxInspect Agent.PanelRenewalReadiness Agent.MailHostCertificateStatus Agent.MailEnrollmentStatusV1 Agent.MailEnrollmentPreviewV1 Agent.PkgFamily
		Agent.PostfixQueue Agent.ReadBackupChunk Agent.ReadFile
		Agent.ReadSystemSQLiteSnapshotChunk Agent.RepoPackages Agent.ServiceCandidateVersion Agent.ServiceCandidateVersions Agent.PDNSFreshPrimaryCandidateV1
		Agent.ServiceJournal Agent.ServiceMutationReadiness Agent.ServiceRemovalPreviewV1 Agent.ServiceInstallPreviewV1 Agent.PHPToolBindingsV1 Agent.SiteUsage Agent.Version Agent.VPNStatus Agent.VPNRulesGuardV1
		Agent.CheckSystemUpdate Agent.SecurityAudit Agent.SystemUpdateStatus
		Agent.OSUpdatesStatusV1 Agent.RoundcubeUpdateCheckV1 Agent.WebmailProofV1 Agent.WebmailAddressStatusV1 Agent.RestartNeedsV1
		Agent.UnfinishedPackagesV1
		Agent.NodePatchesV1 Agent.OSReleaseFactsV1 Agent.RepoConfinePreviewV1 Agent.VendorLanePlanV1
		Agent.PostgreSQLClustersV1 Agent.PostgreSQLClusterPortPreviewV1 Agent.PostgreSQLSourceCheckV1
		Agent.PostgreSQLDatabaseEncodingsV1 Agent.PostgreSQLRoleNamesV1
		Agent.SiteCertificateRenewalStateV1 Agent.PanelListenConfigV1 Agent.MailAutoresponderState
		Agent.MailRelayStatusV1 Agent.MailServerSettingsStatusV1 Agent.PasswordlessMailReportV1 Agent.OutgoingMailLimitsStatusV1 Agent.OutgoingMailActivityV1 Agent.MailDeliveryLookupV1 Agent.MailVirusScanStateV1 Agent.VirusDoorStateV1
		Agent.MailPasswordFingerprintV1
		Agent.FileAccessStateV1 Agent.FileAccessPreviewV1 Agent.SuspensionInspectV1
		Agent.FTPLoginsStateV1
		Agent.DatabaseRemoteStatusV1 Agent.DatabaseGrantFormsScanV1 Agent.DatabaseIdentityV1
		Agent.PostgreSQLPublicAccessScanV1 Agent.PostgreSQLPublicAccessRunningV1
		Agent.TrafficCollectV1 Agent.SubscriptionDiskUsageV1
		Agent.AppPrerequisitesV1
		Agent.EmergencyUnitsInspectV1
		Agent.WordPressStatusV1 Agent.MalwareScannerStatusV1 Agent.MalwareScanSiteV1
		Agent.ServiceAppProbeV1 Agent.ServiceAppStatusV1 Agent.ServiceAppLogsV1 Agent.ServiceAppUnitStateV1 Agent.SandboxCapsV1
		Agent.RuntimeAppCheckV1 Agent.RuntimeAppStatusV1 Agent.RuntimeAppLogsV1 Agent.RuntimeAppUnitStateV1
		Agent.NodeSiteInstallStatusV1 Agent.SiteLogStatusV1 Agent.GitDeployStatusV1
		Agent.RuntimePythonV1 Agent.RuntimeVersionUsersV1
		Agent.DNSPeerInspectorToolStatusV1
		Agent.ServiceHealthV1 Agent.SSHPasswordLoginStatusV1
		Agent.DatabaseToolsInfoV1 Agent.DatabaseExportReadV1
		Agent.SiteVisitorStatsV1 Agent.ServerIPAddressesV1
		Agent.DeletionHoldingInventoryV1 Agent.LeftMailFoldersV1
		Agent.MailboxOnServerV1 Agent.WebmailAddressFormsV1
		Agent.ReadSideDoorsV1 Agent.ReadReachV1 Agent.ReachHeldPortsV1
		Agent.SiteSlicesStatusV1 Agent.SiteTasksMovedV1
		Agent.SitePHPServicesV1
		DBManager.State
		Agent.CheckDatabaseUserPasswordV1
	`),
	agentRPCAuthGroup(agentRPCEffectControl, "", `
		Agent.BeginServiceMutation Agent.CancelServiceMutation Agent.FinishServiceMutation
		Agent.HeartbeatServiceMutation Agent.ServiceMutationStatus
	`),
	agentRPCAuthGroup(agentRPCEffectHostRepairMutation, agentRPCCapabilityPackageLifecycle, `
		Agent.RepoStatus
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityPackageLifecycle, `
		Agent.ConfigureDBTools Agent.ConfigureWebmail Agent.DisableRepo Agent.EnableRepo
		Agent.InstallRoundcube Agent.InstallService Agent.RemoveRoundcube Agent.UninstallService
		Agent.BindPHPToolV1 Agent.ProvePHPToolV1 Agent.ConfineRepoV1 Agent.WriteVendorUpdateOriginsV1 Agent.SetOSUpdatesModeV1 Agent.EnableVendorLaneV1 Agent.InstallJailToolsV1
		Agent.FinishPackagesV1
		Agent.UpdateRoundcubeV1 Agent.MoveAppFilesOwnerV1 Agent.EnableWebmailAddressV1 Agent.RemoveWebmailAddressV1
		Agent.CloseSideDoorsV1 Agent.SyncReachV1
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityServiceLifecycle, `
		Agent.EnsureNginxReady Agent.EnsureApacheReady Agent.ResetFailedUnitMutation Agent.ServiceMutationAction
		Agent.StartServiceMutation Agent.SetEmergencyUnitLockV1
		Agent.ServerRebootV1
		DBManager.Prepare DBManager.Stop DBManager.StopInstances
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityHostConfig, `
		Agent.SetSSHPasswordLoginV1
		Agent.DeletePHPPool Agent.TogglePHPExtension Agent.UpdateConfig
		Agent.UpdateExtendedPHPConfig Agent.UpdateMySQLConfig Agent.UpdatePHPConfig
		Agent.UpdatePHPConfiguration Agent.UpdatePHPPoolConfig Agent.ApplySitePool
		Agent.SetPanelListenPortV1 Agent.RemoveSitePHPServiceV1
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityHostingSite, `
		Agent.CreateSite Agent.DeleteSite Agent.InstallWordPress Agent.ApplyFileAccessV1
		Agent.ApplyFTPLoginV1
		Agent.InstallCatalogAppV1 Agent.SetupCatalogAppV1 Agent.RemoveCatalogAppV1
		Agent.SetSiteAccountSuspensionV1 Agent.SetFileAccessReadOnlyV1
		Agent.WordPressUpdateV1 Agent.WordPressCloneV1 Agent.SiteCopyV1
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityHostingVHost, `
		Agent.ApplyVhost Agent.ApplyVhosts Agent.ReconcileDefaultHTTPSServerV1 Agent.ApplySiteSettingsIncludeV1
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityHostingApp, `
		Agent.ApplyAppUnit Agent.ControlAppUnit Agent.RemoveAppUnit Agent.SetAppUnitSuspensionV1
		Agent.SetEmergencyAppLockV1
		Agent.ServiceAppPrepareV1 Agent.ServiceAppActivateV1 Agent.ServiceAppFinalizeV1
		Agent.ServiceAppControlV1 Agent.ServiceAppSecretsV1 Agent.ServiceAppRemoveV1
		Agent.SetServiceAppSuspensionV1
		Agent.RuntimeAppRenderV1 Agent.RuntimeAppControlV1 Agent.RuntimeAppEnvV1 Agent.RuntimeAppRemoveV1
		Agent.RuntimeAppBuildV1 Agent.RuntimeAppBuildAdvanceV1
		Agent.SetRuntimeAppSuspensionV1
		Agent.NodeSiteInstallV1 Agent.NodeSiteEnvV1 Agent.SitePageCacheClearV1 Agent.SiteLogRetentionV1
		Agent.SyncVirusDoorV1
		Agent.GitDeployKeyV1 Agent.GitDeployV1
		Agent.ApplySiteSlicesV1 Agent.MoveSiteSliceV1
		Agent.MoveSiteTasksV1 Agent.UndoSiteTasksMoveV1 Agent.RebuildSiteTaskSourceV1
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityCertificate, `
		Agent.DeleteCertLineage Agent.InstallCustomCertificate Agent.IssueLetsEncryptCertificate
		Agent.IssuePanelCertificateV2 Agent.IssueMailHostCertificateV1 Agent.ReconcileSiteCertLineages
		Agent.RenewLetsEncryptCertificate Agent.ValidateCertificate
		Agent.SetSiteCertificateAutoRenewV1 Agent.RetireSiteCertificateLineagesV1
		Agent.CertificateRequestCreateV1 Agent.CertificateRequestDiscardV1
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityFirewall, `
		Agent.ApplyFirewallV2 Agent.Fail2banToggleJail Agent.Fail2banUnban
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityDNS, `
		Agent.ConfigureDNSClusterV2 Agent.ConfigurePowerDNSSQLite Agent.SecureDNSZoneV2
		Agent.RecoverDNSZoneV3 Agent.SwitchDNSEngineV1 Agent.SyncDNSZoneV2 Agent.SyncDNSZoneV3
		Agent.DNSPeerInspectionPrimaryV1 Agent.DNSPeerInspectionSecondaryV1
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityMail, `
		Agent.AddMailAccount Agent.ConfigureDKIMSigning Agent.ConfigureMailStack
		Agent.ConfigureMailSubmission Agent.DeleteMailAccount Agent.DeleteMailDomain
		Agent.EnsureDKIMKey Agent.ImportMailAccount Agent.PostfixQueueAction Agent.RemoveDKIMKey
		Agent.SetMailPolicy Agent.SyncMailTLSV2 Agent.StartMailEnrollmentV1 Agent.ContinueMailEnrollmentV1
		Agent.UpdateMailForwarding Agent.UpdateMailPassword Agent.UpdateMailQuota
		Agent.WireMailFilters Agent.SetMailAutoresponder Agent.SetMailDomainSuspensionV1
		Agent.EndMailSessionsV1 Agent.ReconcileMailQuotaV1 Agent.SendAccountMailV1
		Agent.ApplyOutgoingMailLimitsV1 Agent.EmptyMailboxV1 Agent.SetMailDomainOptionsV1
		Agent.SetMailPasswordIfUnchangedV1
		Agent.MailRelayApplyV1 Agent.MailSubaddressingV1 Agent.MailSenderListV1
		Agent.HoldLeftMailFolderV1 Agent.StartMailCopyV1 Agent.StopMailCopyV1
		Agent.MailSearchPackageV1 Agent.MailSearchApplyV1 Agent.MailSearchMailboxV1 Agent.MailSearchStopV1
		Agent.MailNightMakeV1 Agent.MailNightFinishV1
		Agent.MailNightFloorV1 Agent.MailNightThinV1
		Agent.MailBackLookV1 Agent.MailBackPutV1 Agent.MailBackStopV1
		Agent.MailEngineInstallV1 Agent.MailEngineRunV1 Agent.MailEngineStopV1
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityFilesystem, `
		Agent.ChmodFile Agent.ClearLogs Agent.CreateFileOrDir Agent.DeleteFileOrDir
		Agent.RenameFile Agent.UploadFile Agent.WriteFile
		Agent.MalwareQuarantineV1 Agent.MalwareRestoreV1 Agent.MalwareDeleteQuarantinedV1
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityCron, `
		Agent.AddCronJob Agent.DeleteCronJob Agent.UpdateCronJob Agent.KeepCronLineV1
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityBackup, `
		Agent.CreateBackup Agent.DeleteBackup Agent.ExtractCpmoveFiles Agent.RestoreBackup
		Agent.ImportBackupChunk Agent.AbortBackupImport
		Agent.RemoveHeldItemV1
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityRuntimeNode, `
		Agent.InstallNodeVersion Agent.RemoveNodeVersion
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityVPN, `
		Agent.GenerateVPNKeys Agent.SetupVPN Agent.SyncVPNPeersV2 Agent.VPNForwardFilterV1
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilityDatabase, `
		Agent.CreateDatabase Agent.DeleteDatabase Agent.ImportCpmoveDatabase
		Agent.ProvisionDatabaseAdminAccount Agent.RemoveDatabaseAdminAccount
		Agent.SetPostgreSQLClusterPortV1 Agent.CopyPostgreSQLDatabaseV1 Agent.DropPostgreSQLDatabaseV1
		Agent.PostgreSQLLeftoverCleanupV1 Agent.RemovePostgreSQLLeftoverV1
		Agent.SetDatabaseUserSuspensionV1 Agent.RotateDatabaseUserPasswordV1
		Agent.DatabaseExportV1 Agent.DatabaseImportUploadV1 Agent.DatabaseImportSafetyV1
		Agent.DatabaseImportV1 Agent.DatabaseCopyV1 Agent.DatabaseCheckV1
		Agent.CreateDatabaseAccessUserV1 Agent.RemoveDatabaseAccessUserV1
		Agent.SetPostgreSQLRoleLimitsV1
		Agent.RemoveDroppedDatabaseRightsV1 Agent.DatabaseGrantFormConvertV1
		Agent.ApplyDatabaseRemoteV1 Agent.DropDatabaseOnceV1
		Agent.PostgreSQLPublicAccessCloseV1 Agent.PostgreSQLPublicAccessUndoV1
	`),
	agentRPCAuthGroup(agentRPCEffectAccessNarrowing, agentRPCCapabilityFirewall, `
		Agent.NarrowDatabaseRemoteFilterV1
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilitySystemSQLite, `
		Agent.CreateSystemSQLiteSnapshot Agent.OptimizeSystemSQLiteDatabase
		Agent.ReleaseSystemSQLiteSnapshot
	`),
	agentRPCAuthGroup(agentRPCEffectHostMutation, agentRPCCapabilitySystemUpdate, `
		Agent.AbandonSystemUpdate Agent.StartSystemUpdate
	`),
}

var (
	errAgentRPCPolicyMissing               = errors.New("agent RPC policy is missing")
	errAgentRPCPolicyInvalid               = errors.New("agent RPC policy is invalid")
	errAgentRPCPlatformCapabilityDenied    = errors.New("agent RPC platform capability is denied")
	errAgentRPCPlatformIdentityUnavailable = errors.New("agent RPC platform identity is unavailable")
	errAgentRPCClientUnavailable           = errors.New("agent RPC client is unavailable")
	errAgentRPCTimeoutPolicyMissing        = errAgentRPCPolicyMissing
)

// agentRPCTimeouts is the timeout facet of the typed, fail-closed registry. A new
// privileged RPC cannot accidentally inherit an arbitrary global timeout: its
// expected work class must be reviewed and added here before the panel can call
// it through callAgent. Long package/import operations therefore do not share
// the deadline used by small status reads.
var agentRPCTimeouts = map[string]time.Duration{
	// Small local status/configuration reads.
	"Agent.AppUnitStatus":               agentRPCQuickReadTimeout,
	"Agent.CheckInstalledServices":      agentRPCQuickReadTimeout,
	"Agent.CheckSystemUpdate":           agentRPCNetworkReadTimeout,
	"Agent.DNSSECStatus":                agentRPCQuickReadTimeout,
	"Agent.DNSBackendReadiness":         agentRPCStandardReadTimeout,
	"Agent.DNSEngineRollbackEvidenceV1": agentRPCStandardReadTimeout,
	"Agent.DovecotStats":                agentRPCQuickReadTimeout,
	"Agent.Fail2banConfig":              agentRPCQuickReadTimeout,
	"Agent.Fail2banStatus":              agentRPCQuickReadTimeout,
	"Agent.PanelRenewalReadiness":       agentRPCStandardReadTimeout,
	"Agent.MailEnrollmentStatusV1":      agentRPCQuickReadTimeout,
	"Agent.MailEnrollmentPreviewV1":     agentRPCMailEnrollmentPreviewTimeout,
	"Agent.StartMailEnrollmentV1":       agentRPCQuickReadTimeout,
	"Agent.ContinueMailEnrollmentV1":    agentRPCQuickReadTimeout,
	"Agent.MailHostCertificateStatus":   agentRPCStandardReadTimeout,
	"Agent.FirewallStatus":              agentRPCQuickReadTimeout,
	"Agent.PanelListenConfigV1":         agentRPCQuickReadTimeout,
	"Agent.SetPanelListenPortV1":        agentRPCMutationTimeout,
	"Agent.GetCertificateInfo":          agentRPCQuickReadTimeout,
	"Agent.GetConfig":                   agentRPCQuickReadTimeout,
	"Agent.GetDKIMStatus":               agentRPCQuickReadTimeout,
	"Agent.GetExtendedPHPConfig":        agentRPCQuickReadTimeout,
	"Agent.GetMailPolicy":               agentRPCQuickReadTimeout,
	"Agent.MailFilterWiringState":       agentRPCQuickReadTimeout,
	"Agent.GetMailQuotaStatus":          agentRPCQuickReadTimeout,
	"Agent.MailAutoresponderState":      agentRPCQuickReadTimeout,
	"Agent.GetMySQLConfig":              agentRPCQuickReadTimeout,
	"Agent.GetPHPConfig":                agentRPCQuickReadTimeout,
	"Agent.GetPHPConfiguration":         agentRPCQuickReadTimeout,
	"Agent.GetPHPExtensions":            agentRPCQuickReadTimeout,
	"Agent.GetPHPPoolConfig":            agentRPCQuickReadTimeout,
	"Agent.GetPHPPools":                 agentRPCQuickReadTimeout,
	"Agent.GetServices":                 agentRPCQuickReadTimeout,
	"Agent.HostPlatform":                agentRPCHostIdentityTimeout,
	// One package question per listed program: most of the 6 to 16 s a slow
	// server needs for setup's component list (serverSetupCatalogLimit).
	"Agent.InstalledServiceIDsStrict":     agentRPCStandardReadTimeout,
	"Agent.ListServiceInstances":          agentRPCQuickReadTimeout,
	"Agent.ListCronJobs":                  agentRPCQuickReadTimeout,
	"Agent.NginxInspect":                  agentRPCQuickReadTimeout,
	"Agent.PkgFamily":                     agentRPCHostIdentityTimeout,
	"Agent.ServiceRemovalPreviewV1":       agentRPCStandardReadTimeout,
	"Agent.ServiceInstallPreviewV1":       agentRPCInstallPreviewTimeout,
	"Agent.PHPToolBindingsV1":             agentRPCQuickReadTimeout,
	"Agent.PostfixQueue":                  agentRPCQuickReadTimeout,
	"Agent.ServiceHealthV1":               agentRPCQuickReadTimeout,
	"Agent.SSHPasswordLoginStatusV1":      agentRPCQuickReadTimeout,
	"Agent.SetSSHPasswordLoginV1":         agentRPCMutationTimeout,
	"Agent.RepoStatus":                    agentRPCDeploymentTimeout,
	"Agent.SiteUsage":                     agentRPCQuickReadTimeout,
	"Agent.Version":                       agentRPCQuickReadTimeout,
	"Agent.SystemUpdateStatus":            agentRPCQuickReadTimeout,
	"Agent.SecurityAudit":                 agentRPCStandardReadTimeout,
	"Agent.VPNStatus":                     agentRPCQuickReadTimeout,
	"Agent.VPNRulesGuardV1":               agentRPCQuickReadTimeout,
	"Agent.CheckSystemSQLiteDatabase":     agentRPCQuickReadTimeout,
	"Agent.InspectInstalledCertificate":   agentRPCQuickReadTimeout,
	"Agent.SiteCertificateRenewalStateV1": agentRPCQuickReadTimeout,
	"Agent.InstalledRepoPackages":         agentRPCQuickReadTimeout,
	// One bounded read-only package database query per component scan
	// (alpha.97, D-036); the Agent bounds it at 10 s itself.
	"Agent.InstalledPackageVersionsV1": agentRPCQuickReadTimeout,
	"Agent.InstalledServiceIDs":        agentRPCQuickReadTimeout,
	"Agent.ListNodeVersions":           agentRPCQuickReadTimeout,
	"Agent.ListSystemSQLiteDatabases":  agentRPCQuickReadTimeout,
	"Agent.ServiceMutationReadiness":   agentRPCQuickReadTimeout,

	// Bounded disk/log reads.
	"Agent.AppUnitLogs":   agentRPCStandardReadTimeout,
	"Agent.GetAccessLogs": agentRPCStandardReadTimeout,
	"Agent.GetErrorLogs":  agentRPCStandardReadTimeout,
	"Agent.GetPHPLogs":    agentRPCStandardReadTimeout,
	"Agent.InspectCpmove": agentRPCStandardReadTimeout,
	"Agent.ListFiles":     agentRPCStandardReadTimeout,
	"Agent.MailHealth":    agentRPCStandardReadTimeout,
	// One bounded journal read of Postfix lines (45 s in the Agent).
	"Agent.PasswordlessMailReportV1": agentRPCStandardReadTimeout,
	// alpha.128: one bounded journal read (45 s) and a status with a
	// self-test request to postfwd on loopback.
	"Agent.MailDeliveryLookupV1":          agentRPCStandardReadTimeout,
	"Agent.OutgoingMailActivityV1":        agentRPCStandardReadTimeout,
	"Agent.OutgoingMailLimitsStatusV1":    agentRPCQuickReadTimeout,
	"Agent.MailRelayStatusV1":             agentRPCQuickReadTimeout,
	"Agent.MailVirusScanStateV1":          agentRPCQuickReadTimeout,
	"Agent.VirusDoorStateV1":              agentRPCQuickReadTimeout,
	"Agent.MailServerSettingsStatusV1":    agentRPCQuickReadTimeout,
	"Agent.ReadFile":                      agentRPCStandardReadTimeout,
	"Agent.InspectBackup":                 agentRPCStandardReadTimeout,
	"Agent.BackupContentsV1":              agentRPCStandardReadTimeout, // one walk, 45 s in the Agent
	"Agent.ListBackups":                   agentRPCStandardReadTimeout,
	"Agent.DeletionHoldingInventoryV1":    agentRPCStandardReadTimeout,
	"Agent.RemoveHeldItemV1":              agentRPCMutationTimeout,
	"Agent.LeftMailFoldersV1":             agentRPCStandardReadTimeout,
	"Agent.MailboxOnServerV1":             agentRPCQuickReadTimeout,
	"Agent.WebmailAddressFormsV1":         agentRPCQuickReadTimeout,
	"Agent.HoldLeftMailFolderV1":          agentRPCMutationTimeout,
	"Agent.ReadBackupChunk":               agentRPCStandardReadTimeout,
	"Agent.ReadSystemSQLiteSnapshotChunk": agentRPCStandardReadTimeout,
	"Agent.ServiceJournal":                agentRPCStandardReadTimeout,

	// Reads that may contact repositories or public DNS.
	"Agent.CheckRBL":                    agentRPCNetworkReadTimeout,
	"Agent.DNSClusterReadiness":         agentRPCNetworkReadTimeout,
	"Agent.RepoPackages":                agentRPCNetworkReadTimeout,
	"Agent.ServiceCandidateVersion":     agentRPCNetworkReadTimeout,
	"Agent.ServiceCandidateVersions":    agentRPCNetworkReadTimeout,
	"Agent.PDNSFreshPrimaryCandidateV1": agentRPCNetworkReadTimeout,
	"Agent.ListNodeLTS":                 agentRPCNetworkReadTimeout,

	// Short, bounded host mutations.
	"Agent.BeginServiceMutation":     agentRPCMutationTimeout,
	"Agent.CancelServiceMutation":    agentRPCMutationTimeout,
	"Agent.FinishServiceMutation":    agentRPCMutationTimeout,
	"Agent.HeartbeatServiceMutation": agentRPCMutationTimeout,
	"Agent.ServiceMutationStatus":    agentRPCMutationTimeout,
	"Agent.AddCronJob":               agentRPCMutationTimeout,
	"Agent.AddMailAccount":           agentRPCMutationTimeout,
	// One sendmail run, bounded at 30 s by the Agent (passwordless mail closed).
	"Agent.SendAccountMailV1": agentRPCMutationTimeout,
	// alpha.130: one passwd-file read, one hash and one write.
	"Agent.SetMailPasswordIfUnchangedV1": agentRPCMutationTimeout,
	"Agent.MailPasswordFingerprintV1":    agentRPCQuickReadTimeout,
	"Agent.ApplyFirewallV2":              agentRPCMutationTimeout,
	"Agent.ApplyVhost":                   agentRPCMutationTimeout,
	// One nginx -T, at most one file write, nginx -t and one reload.
	"Agent.ReconcileDefaultHTTPSServerV1": agentRPCMutationTimeout,
	"Agent.InspectSiteFile":               agentRPCStandardReadTimeout,
	"Agent.InspectSitePool":               agentRPCStandardReadTimeout,
	"Agent.SitePHPSettingsV1":             agentRPCStandardReadTimeout,
	"Agent.InspectAppUnit":                agentRPCStandardReadTimeout,
	"Agent.ChmodFile":                     agentRPCMutationTimeout,
	"Agent.ClearLogs":                     agentRPCMutationTimeout,
	"Agent.ConfigureDNSClusterV2":         agentRPCMutationTimeout,
	// The owner tool's enrollment steps for this pair: a key, a few files,
	// sshd -t, useradd and one OpenSSH reload, and one bounded SSH probe.
	"Agent.DNSPeerInspectionPrimaryV1":      agentRPCMutationTimeout,
	"Agent.DNSPeerInspectionSecondaryV1":    agentRPCMutationTimeout,
	"Agent.DNSPeerInspectorToolStatusV1":    agentRPCStandardReadTimeout,
	"Agent.ConfigureDKIMSigning":            agentRPCMutationTimeout,
	"Agent.ConfigurePowerDNSSQLite":         agentRPCMutationTimeout,
	"Agent.CreateFileOrDir":                 agentRPCMutationTimeout,
	"Agent.DeleteCertLineage":               agentRPCMutationTimeout,
	"Agent.SetSiteCertificateAutoRenewV1":   agentRPCMutationTimeout,
	"Agent.RetireSiteCertificateLineagesV1": agentRPCMutationTimeout,
	"Agent.DeleteBackup":                    agentRPCMutationTimeout,
	"Agent.DeleteCronJob":                   agentRPCMutationTimeout,
	"Agent.KeepCronLineV1":                  agentRPCMutationTimeout,
	"Agent.DeleteFileOrDir":                 agentRPCMutationTimeout,
	"Agent.DeleteMailAccount":               agentRPCMutationTimeout,
	"Agent.DeleteMailDomain":                agentRPCMutationTimeout,
	"Agent.RemoveDKIMKey":                   agentRPCMutationTimeout,
	"Agent.DeletePHPPool":                   agentRPCMutationTimeout,
	"Agent.Fail2banToggleJail":              agentRPCMutationTimeout,
	"Agent.Fail2banUnban":                   agentRPCMutationTimeout,
	"Agent.GenerateVPNKeys":                 agentRPCMutationTimeout,
	"Agent.ReleaseSystemSQLiteSnapshot":     agentRPCMutationTimeout,
	"Agent.ResetFailedUnitMutation":         agentRPCMutationTimeout,
	"Agent.StartServiceMutation":            agentRPCMutationTimeout,
	"Agent.SyncVPNPeersV2":                  agentRPCMutationTimeout,
	"Agent.VPNForwardFilterV1":              agentRPCMutationTimeout,
	"Agent.ValidateCertificate":             agentRPCMutationTimeout,
	"Agent.PostfixQueueAction":              agentRPCMutationTimeout,
	"Agent.ReconcileSiteCertLineages":       agentRPCDeploymentTimeout,
	"Agent.RemoveAppUnit":                   agentRPCMutationTimeout,
	"Agent.RenameFile":                      agentRPCMutationTimeout,
	"Agent.SetMailPolicy":                   agentRPCMutationTimeout,
	"Agent.SetMailDomainOptionsV1":          agentRPCMutationTimeout,
	"Agent.ApplyOutgoingMailLimitsV1":       agentRPCMutationTimeout,
	"Agent.MailRelayApplyV1":                agentRPCMutationTimeout,
	"Agent.MailSubaddressingV1":             agentRPCMutationTimeout,
	"Agent.MailSenderListV1":                agentRPCMutationTimeout,
	// alpha.128: doveadm expunge of one mailbox (the Agent bounds it at 9 min).
	"Agent.EmptyMailboxV1": agentRPCDatabaseTimeout,
	// Copying mail from another server: the check reads every message's
	// size and Message-ID at the old server (the Agent bounds it at nine
	// minutes); start and stop only queue or cancel; status reads memory.
	"Agent.CheckMailCopyV1":  agentRPCDatabaseTimeout,
	"Agent.StartMailCopyV1":  agentRPCMutationTimeout,
	"Agent.StopMailCopyV1":   agentRPCMutationTimeout,
	"Agent.MailCopyStatusV1": agentRPCQuickReadTimeout,
	// Search inside messages: the package step installs one package (the
	// Agent bounds it at 18 minutes); one mailbox is indexed in one call that
	// answers when it ended (the Agent bounds it at six hours).
	"Agent.MailSearchStatusV1":  agentRPCQuickReadTimeout,
	"Agent.MailSearchPackageV1": agentRPCDeploymentTimeout,
	"Agent.MailSearchApplyV1":   agentRPCMutationTimeout,
	"Agent.MailSearchMailboxV1": agentRPCMailSearchMailboxTimeout,
	"Agent.MailSearchStopV1":    agentRPCMutationTimeout,
	// Nightly copies: making one links every message of one mailbox; giving
	// it its name writes the disk out and removes old copies.
	"Agent.MailNightMakeV1":   agentRPCMailNightTimeout,
	"Agent.MailNightFinishV1": agentRPCMailNightTimeout,
	"Agent.MailNightFloorV1":  agentRPCMailNightTimeout,
	"Agent.MailNightThinV1":   agentRPCMailNightTimeout,
	// Bringing mail back: starting and stopping answer at once; the list of
	// copies reads a small file of each (the Agent bounds it at 40 seconds).
	"Agent.MailBackCopiesV1":   agentRPCStandardReadTimeout,
	"Agent.MailBackMessagesV1": agentRPCStandardReadTimeout,
	"Agent.MailBackStatusV1":   agentRPCQuickReadTimeout,
	"Agent.MailBackRunningV1":  agentRPCQuickReadTimeout,
	"Agent.MailBackLookV1":     agentRPCMutationTimeout,
	"Agent.MailBackPutV1":      agentRPCMutationTimeout,
	"Agent.MailBackStopV1":     agentRPCMutationTimeout,
	// Remote copies of mailboxes: a run is started and followed, never
	// waited for; only the installation of the program is one long call.
	"Agent.MailEngineStateV1":            agentRPCStandardReadTimeout,
	"Agent.MailEngineRunStateV1":         agentRPCQuickReadTimeout,
	"Agent.MailEngineInstallV1":          agentRPCDeploymentTimeout,
	"Agent.MailEngineRunV1":              agentRPCMutationTimeout,
	"Agent.MailEngineStopV1":             agentRPCMutationTimeout,
	"Agent.TogglePHPExtension":           agentRPCMutationTimeout,
	"Agent.UpdateConfig":                 agentRPCMutationTimeout,
	"Agent.UpdateCronJob":                agentRPCMutationTimeout,
	"Agent.UpdateExtendedPHPConfig":      agentRPCMutationTimeout,
	"Agent.UpdateMailForwarding":         agentRPCMutationTimeout,
	"Agent.SetMailAutoresponder":         agentRPCMutationTimeout,
	"Agent.UpdateMailPassword":           agentRPCMutationTimeout,
	"Agent.UpdateMailQuota":              agentRPCMutationTimeout,
	"Agent.SuspensionInspectV1":          agentRPCStandardReadTimeout,
	"Agent.TrafficCollectV1":             agentRPCStandardReadTimeout,
	"Agent.SubscriptionDiskUsageV1":      agentRPCDatabaseTimeout,
	"Agent.ReconcileMailQuotaV1":         agentRPCMutationTimeout,
	"Agent.SetFileAccessReadOnlyV1":      agentRPCMutationTimeout,
	"Agent.SetSiteAccountSuspensionV1":   agentRPCMutationTimeout,
	"Agent.SetMailDomainSuspensionV1":    agentRPCMutationTimeout,
	"Agent.SetDatabaseUserSuspensionV1":  agentRPCMutationTimeout,
	"Agent.RotateDatabaseUserPasswordV1": agentRPCMutationTimeout,
	// alpha.129: a database's added users.
	"Agent.CreateDatabaseAccessUserV1": agentRPCMutationTimeout,
	// alpha.149: one site role's limits (one psql run).
	"Agent.SetPostgreSQLRoleLimitsV1":  agentRPCStandardReadTimeout,
	"Agent.RemoveDatabaseAccessUserV1": agentRPCMutationTimeout,
	// alpha.134: the rights naming a deleted database, from every grantee.
	"Agent.RemoveDroppedDatabaseRightsV1": agentRPCMutationTimeout,
	// alpha.134: rights by exact name (read, then one row at a time).
	"Agent.DatabaseGrantFormsScanV1":   agentRPCStandardReadTimeout,
	"Agent.DatabaseGrantFormConvertV1": agentRPCMutationTimeout,
	"Agent.EndMailSessionsV1":          agentRPCMutationTimeout,
	"Agent.SetAppUnitSuspensionV1":     agentRPCMutationTimeout,
	"Agent.EmergencyUnitsInspectV1":    agentRPCStandardReadTimeout,
	"Agent.SetEmergencyUnitLockV1":     agentRPCMutationTimeout,
	"Agent.SetEmergencyAppLockV1":      agentRPCMutationTimeout,
	"Agent.UpdateMySQLConfig":          agentRPCMutationTimeout,
	"Agent.UpdatePHPConfig":            agentRPCMutationTimeout,
	"Agent.UpdatePHPConfiguration":     agentRPCMutationTimeout,
	"Agent.UpdatePHPPoolConfig":        agentRPCMutationTimeout,
	"Agent.UploadFile":                 agentRPCMutationTimeout,
	"Agent.WriteFile":                  agentRPCMutationTimeout,

	// Repository publication/removal refreshes package metadata and can be
	// bounded by network and package-manager latency.
	"Agent.DisableRepo": agentRPCDeploymentTimeout,
	"Agent.EnableRepo":  agentRPCDeploymentTimeout,

	// Database and site lifecycle operations.
	"Agent.ApplyAppUnit":   agentRPCDatabaseTimeout,
	"Agent.ControlAppUnit": agentRPCDatabaseTimeout,
	"Agent.CreateDatabase": agentRPCDatabaseTimeout,
	// alpha.128 (G7): database tools; a dump, load or check of a large
	// database is bounded by the Agent at two hours.
	"Agent.DatabaseToolsInfoV1":    agentRPCStandardReadTimeout,
	"Agent.DatabaseExportReadV1":   agentRPCStandardReadTimeout,
	"Agent.DatabaseImportUploadV1": agentRPCStandardReadTimeout,
	"Agent.DatabaseExportV1":       agentRPCSiteLongTimeout,
	"Agent.DatabaseImportSafetyV1": agentRPCSiteLongTimeout,
	"Agent.DatabaseImportV1":       agentRPCSiteLongTimeout,
	"Agent.DatabaseCopyV1":         agentRPCSiteLongTimeout,
	"Agent.DatabaseCheckV1":        agentRPCSiteLongTimeout,
	// alpha.128 (G24): the Agent bounds one read at 25 s and 1 GiB.
	"Agent.SiteVisitorStatsV1":  agentRPCStandardReadTimeout,
	"Agent.ServerIPAddressesV1": agentRPCQuickReadTimeout,
	"Agent.CreateSite":          agentRPCDatabaseTimeout,
	"Agent.DeleteDatabase":      agentRPCDatabaseTimeout,
	// alpha.140: a deletion bound to the database it was asked for: one
	// identity read, then the drop (database_delete_once.go).
	"Agent.DatabaseIdentityV1": agentRPCQuickReadTimeout,
	"Agent.DropDatabaseOnceV1": agentRPCDatabaseTimeout,
	// S1b: closing databases made before alpha.141 to other accounts.
	"Agent.PostgreSQLPublicAccessScanV1":    agentRPCStandardReadTimeout,
	"Agent.PostgreSQLPublicAccessRunningV1": agentRPCQuickReadTimeout,
	"Agent.PostgreSQLPublicAccessCloseV1":   agentRPCDatabaseTimeout,
	"Agent.PostgreSQLPublicAccessUndoV1":    agentRPCDatabaseTimeout,
	"Agent.ProvisionDatabaseAdminAccount":   agentRPCDatabaseTimeout,
	"Agent.RemoveDatabaseAdminAccount":      agentRPCDatabaseTimeout,
	// alpha.108: PostgreSQL clusters side by side.
	"Agent.PostgreSQLClustersV1":           agentRPCNetworkReadTimeout,
	"Agent.PostgreSQLClusterPortPreviewV1": agentRPCNetworkReadTimeout,
	"Agent.PostgreSQLSourceCheckV1":        agentRPCNetworkReadTimeout,
	"Agent.SetPostgreSQLClusterPortV1":     agentRPCDatabaseTimeout,
	"Agent.CopyPostgreSQLDatabaseV1":       agentRPCDeploymentTimeout,
	"Agent.DropPostgreSQLDatabaseV1":       agentRPCDatabaseTimeout,
	// 20 Nov 2026: every PostgreSQL database's encoding, one read for a list.
	"Agent.PostgreSQLDatabaseEncodingsV1": agentRPCStandardReadTimeout,
	// R4a: which names are PostgreSQL roles on this server (read only).
	"Agent.PostgreSQLRoleNamesV1": agentRPCStandardReadTimeout,
	// alpha.130: leftover clusters of removed majors (archive may be large).
	"Agent.PostgreSQLLeftoverCleanupV1":  agentRPCDatabaseTimeout,
	"Agent.RemovePostgreSQLLeftoverV1":   agentRPCDeploymentTimeout,
	"Agent.DeleteSite":                   agentRPCDatabaseTimeout,
	"Agent.EnsureDKIMKey":                agentRPCDatabaseTimeout,
	"Agent.ImportMailAccount":            agentRPCDatabaseTimeout,
	"Agent.ApplySitePool":                agentRPCDatabaseTimeout,
	"Agent.RemoveSitePHPServiceV1":       agentRPCDatabaseTimeout,
	"Agent.ApplySiteSettingsIncludeV1":   agentRPCDatabaseTimeout,
	"Agent.SecureDNSZoneV2":              agentRPCDatabaseTimeout,
	"Agent.SyncDNSZoneV2":                agentRPCDatabaseTimeout,
	"Agent.SyncDNSZoneV3":                agentRPCDNSPublicationTimeout,
	"Agent.RecoverDNSZoneV3":             agentRPCDNSPublicationTimeout,
	"Agent.SyncMailTLSV2":                agentRPCMutationTimeout,
	"Agent.CreateSystemSQLiteSnapshot":   agentRPCDatabaseTimeout,
	"Agent.OptimizeSystemSQLiteDatabase": agentRPCDatabaseTimeout,

	// Operations that legitimately run package/application installers.
	"Agent.ApplyVhosts":                 agentRPCDeploymentTimeout,
	"Agent.ConfigureDBTools":            agentRPCDeploymentTimeout,
	"Agent.ConfigureMailStack":          agentRPCDeploymentTimeout,
	"Agent.ConfigureMailSubmission":     agentRPCDeploymentTimeout,
	"Agent.ConfigureWebmail":            agentRPCDeploymentTimeout,
	"Agent.EnsureNginxReady":            agentRPCDeploymentTimeout,
	"Agent.EnsureApacheReady":           agentRPCDeploymentTimeout,
	"Agent.InstallCustomCertificate":    agentRPCDeploymentTimeout,
	"Agent.InstallNodeVersion":          agentRPCDeploymentTimeout,
	"Agent.InstallRoundcube":            agentRPCDeploymentTimeout,
	"Agent.InstallService":              agentRPCDeploymentTimeout,
	"Agent.StartSystemUpdate":           agentRPCDeploymentTimeout,
	"Agent.AbandonSystemUpdate":         agentRPCMutationTimeout,
	"Agent.InstallWordPress":            agentRPCDeploymentTimeout,
	"Agent.InstallCatalogAppV1":         agentRPCDeploymentTimeout,
	"Agent.SetupCatalogAppV1":           agentRPCDeploymentTimeout,
	"Agent.RemoveCatalogAppV1":          agentRPCDeploymentTimeout,
	"Agent.AppPrerequisitesV1":          agentRPCNetworkReadTimeout,
	"Agent.IssueLetsEncryptCertificate": agentRPCDeploymentTimeout,
	"Agent.IssuePanelCertificateV2":     agentRPCDeploymentTimeout,
	"Agent.IssueMailHostCertificateV1":  agentRPCDeploymentTimeout,
	"Agent.RemoveNodeVersion":           agentRPCDeploymentTimeout,
	"Agent.RemoveRoundcube":             agentRPCDeploymentTimeout,
	"Agent.RenewLetsEncryptCertificate": agentRPCDeploymentTimeout,
	"Agent.ServiceMutationAction":       agentRPCDeploymentTimeout,
	"Agent.SetupVPN":                    agentRPCDeploymentTimeout,
	"Agent.UninstallService":            agentRPCDeploymentTimeout,
	"Agent.BindPHPToolV1":               agentRPCDeploymentTimeout,
	"Agent.CloseSideDoorsV1":            agentRPCDeploymentTimeout,
	"Agent.SyncReachV1":                 agentRPCDeploymentTimeout,
	"Agent.ProvePHPToolV1":              agentRPCDeploymentTimeout,
	"Agent.ConfineRepoV1":               agentRPCDeploymentTimeout,
	"Agent.WriteVendorUpdateOriginsV1":  agentRPCDeploymentTimeout,
	"Agent.SetOSUpdatesModeV1":          agentRPCDeploymentTimeout,
	"Agent.InstallJailToolsV1":          agentRPCDeploymentTimeout,
	"Agent.OSUpdatesStatusV1":           agentRPCNetworkReadTimeout,
	"Agent.RoundcubeUpdateCheckV1":      agentRPCNetworkReadTimeout,
	"Agent.WebmailProofV1":              agentRPCNetworkReadTimeout,
	"Agent.ReadSideDoorsV1":             agentRPCNetworkReadTimeout,
	"Agent.ReadReachV1":                 agentRPCNetworkReadTimeout,
	"Agent.ReachHeldPortsV1":            agentRPCNetworkReadTimeout,
	"Agent.WebmailAddressStatusV1":      agentRPCNetworkReadTimeout,
	"Agent.EnableWebmailAddressV1":      agentRPCDeploymentTimeout,
	"Agent.RemoveWebmailAddressV1":      agentRPCDeploymentTimeout,
	"Agent.RestartNeedsV1":              agentRPCNetworkReadTimeout,
	"Agent.NodePatchesV1":               agentRPCNetworkReadTimeout,
	"Agent.OSReleaseFactsV1":            agentRPCStandardReadTimeout,
	"Agent.RepoConfinePreviewV1":        agentRPCNetworkReadTimeout,
	"Agent.VendorLanePlanV1":            agentRPCNetworkReadTimeout,
	"Agent.EnableVendorLaneV1":          agentRPCDeploymentTimeout,
	"Agent.UnfinishedPackagesV1":        agentRPCNetworkReadTimeout,
	"Agent.FinishPackagesV1":            agentRPCDeploymentTimeout,
	"Agent.UpdateRoundcubeV1":           agentRPCDeploymentTimeout,
	"Agent.MoveAppFilesOwnerV1":         agentRPCDeploymentTimeout,
	"Agent.WireMailFilters":             agentRPCDeploymentTimeout,
	"Agent.SwitchDNSEngineV1":           agentRPCDeploymentTimeout,

	// Large archive/database imports may process customer-sized data sets.
	"Agent.ExtractCpmoveFiles":   agentRPCBulkImportTimeout,
	"Agent.ImportCpmoveDatabase": agentRPCBulkImportTimeout,
	"Agent.CreateBackup":         agentRPCBulkImportTimeout,
	"Agent.RestoreBackup":        agentRPCBulkImportTimeout,

	// alpha.117: file access of a site (sshd, vsftpd, jail copy).
	"Agent.FileAccessStateV1":   agentRPCStandardReadTimeout,
	"Agent.FileAccessPreviewV1": agentRPCStandardReadTimeout,
	"Agent.ApplyFileAccessV1":   agentRPCDatabaseTimeout,

	// alpha.128: additional FTP/SFTP logins (account, jail unit, sshd, vsftpd).
	"Agent.FTPLoginsStateV1": agentRPCStandardReadTimeout,
	"Agent.ApplyFTPLoginV1":  agentRPCDatabaseTimeout,

	// alpha.129: remote access to databases (pg_hba, MariaDB accounts,
	// nftables filter, TLS, listen address).
	"Agent.DatabaseRemoteStatusV1": agentRPCNetworkReadTimeout,
	"Agent.ApplyDatabaseRemoteV1":  agentRPCDatabaseTimeout,
	// alpha.130 (D5): closing at the address filter only.
	"Agent.NarrowDatabaseRemoteFilterV1": agentRPCMutationTimeout,

	// alpha.118: WordPress tools and malware scanning of hosted sites.
	"Agent.WordPressStatusV1":          agentRPCNetworkReadTimeout,
	"Agent.WordPressUpdateV1":          agentRPCBulkImportTimeout,
	"Agent.WordPressCloneV1":           agentRPCSiteLongTimeout,
	"Agent.SiteCopyV1":                 agentRPCSiteLongTimeout,
	"Agent.MalwareScannerStatusV1":     agentRPCQuickReadTimeout,
	"Agent.MalwareScanSiteV1":          agentRPCSiteLongTimeout,
	"Agent.MalwareQuarantineV1":        agentRPCMutationTimeout,
	"Agent.MalwareRestoreV1":           agentRPCMutationTimeout,
	"Agent.MalwareDeleteQuarantinedV1": agentRPCMutationTimeout,
	// alpha.118: a backup coming back from a remote destination, 1 MiB per
	// chunk; the final chunk hashes the package and its payloads.
	"Agent.ImportBackupChunk": agentRPCBulkImportTimeout,
	"Agent.AbortBackupImport": agentRPCMutationTimeout,
	// alpha.118: service apps (AI and automation). Prepare downloads and
	// checks the pinned upstream file (up to ~110 MB) before it starts the
	// install unit; the install itself runs detached and is followed with
	// the quick status read.
	"Agent.ServiceAppProbeV1": agentRPCStandardReadTimeout,
	// alpha.119: the site sandbox probe (systemctl --version, nft --check).
	"Agent.SandboxCapsV1":             agentRPCStandardReadTimeout,
	"Agent.ServiceAppStatusV1":        agentRPCStandardReadTimeout,
	"Agent.ServiceAppLogsV1":          agentRPCStandardReadTimeout,
	"Agent.ServiceAppUnitStateV1":     agentRPCQuickReadTimeout,
	"Agent.ServiceAppPrepareV1":       agentRPCDeploymentTimeout,
	"Agent.ServiceAppActivateV1":      agentRPCMutationTimeout,
	"Agent.ServiceAppFinalizeV1":      agentRPCMutationTimeout,
	"Agent.ServiceAppControlV1":       agentRPCMutationTimeout,
	"Agent.ServiceAppSecretsV1":       agentRPCMutationTimeout,
	"Agent.ServiceAppRemoveV1":        agentRPCDatabaseTimeout,
	"Agent.SetServiceAppSuspensionV1": agentRPCMutationTimeout,

	// alpha.119: runtime apps (uploaded programs). The status read includes
	// the sandbox proof and one health GET of at most five seconds.
	"Agent.RuntimeAppCheckV1":         agentRPCStandardReadTimeout,
	"Agent.RuntimeAppStatusV1":        agentRPCStandardReadTimeout,
	"Agent.RuntimeAppLogsV1":          agentRPCStandardReadTimeout,
	"Agent.RuntimeAppUnitStateV1":     agentRPCQuickReadTimeout,
	"Agent.RuntimeAppRenderV1":        agentRPCMutationTimeout,
	"Agent.RuntimeAppControlV1":       agentRPCMutationTimeout,
	"Agent.RuntimeAppEnvV1":           agentRPCMutationTimeout,
	"Agent.RuntimeAppRemoveV1":        agentRPCDatabaseTimeout,
	"Agent.SetRuntimeAppSuspensionV1": agentRPCMutationTimeout,
	// The Python kind: the distribution Python (files only), starting a
	// build (systemd-run; the build itself runs in its own unit) and
	// completing one (a rename and removals as the site's account).
	"Agent.RuntimePythonV1":          agentRPCQuickReadTimeout,
	"Agent.RuntimeVersionUsersV1":    agentRPCQuickReadTimeout,
	"Agent.RuntimeAppBuildV1":        agentRPCMutationTimeout,
	"Agent.NodeSiteInstallV1":        agentRPCMutationTimeout,
	"Agent.NodeSiteEnvV1":            agentRPCMutationTimeout,
	"Agent.SyncVirusDoorV1":          agentRPCMutationTimeout,
	"Agent.SitePageCacheClearV1":     agentRPCMutationTimeout,
	"Agent.SiteLogRetentionV1":       agentRPCMutationTimeout,
	"Agent.SiteLogStatusV1":          agentRPCStandardReadTimeout,
	"Agent.GitDeployKeyV1":           agentRPCMutationTimeout,
	"Agent.GitDeployV1":              agentRPCMutationTimeout,
	"Agent.GitDeployStatusV1":        agentRPCStandardReadTimeout,
	"Agent.NodeSiteInstallStatusV1":  agentRPCStandardReadTimeout,
	"Agent.RuntimeAppBuildAdvanceV1": agentRPCDatabaseTimeout,
	// S4 R2a: the site's slice (a move restarts each of up to 64 units once
	// and waits up to 20 seconds for each, with its put-back).
	"Agent.SiteSlicesStatusV1": agentRPCStandardReadTimeout,
	"Agent.ApplySiteSlicesV1":  agentRPCMutationTimeout,
	"Agent.MoveSiteSliceV1":    agentRPCDeploymentTimeout,
	// S4 R2b: a site's tasks (the move writes and checks up to 500 timers).
	"Agent.MoveSiteTasksV1":         agentRPCDeploymentTimeout,
	"Agent.UndoSiteTasksMoveV1":     agentRPCDeploymentTimeout,
	"Agent.SiteTasksMovedV1":        agentRPCStandardReadTimeout,
	"Agent.RebuildSiteTaskSourceV1": agentRPCMutationTimeout,

	// R3a part 5: the sites' own PHP services as systemd reports them (a read).
	"Agent.SitePHPServicesV1": agentRPCStandardReadTimeout,

	// alpha.128 ops: server maintenance (G29 reboot, G31 certificate requests;
	// an RSA 4096 key can take a few seconds to make).
	"Agent.ServerRebootV1":              agentRPCQuickReadTimeout,
	"Agent.CertificateRequestCreateV1":  agentRPCMutationTimeout,
	"Agent.CertificateRequestDiscardV1": agentRPCQuickReadTimeout,

	// Slice S2b (the database tool's door): the tool's state (a read) and the
	// preparation of one subscription's sockets at an Open (transient unit
	// state only; a first Prepare after an Agent start renders first under a
	// lease of its own, design D.5).
	"DBManager.State":   agentRPCQuickReadTimeout,
	"DBManager.Prepare": agentRPCMutationTimeout,
	// Part C: the stop of one subscription's sockets and instance (after an
	// end that was not confirmed, a hung instance, five minutes unused) and
	// the stop of every instance at the panel's start and clean stop. Like
	// Prepare they change transient unit state only, under the Agent's tool
	// lock, and may wait behind an install, render or removal holding it; the
	// door's callers bound each call more tightly themselves.
	"DBManager.Stop":          agentRPCMutationTimeout,
	"DBManager.StopInstances": agentRPCMutationTimeout,
	// "Enter current password": one sign-in as a database user and out again;
	// nothing on the server changes. The Agent ends its whole check within
	// transport.CurrentPasswordCheckDeadline, which is shorter than this wait
	// (TestCurrentPasswordCheckEndsBeforeThePanelStopsWaiting).
	"Agent.CheckDatabaseUserPasswordV1": agentRPCQuickReadTimeout,
}

var agentRPCPolicies = buildAgentRPCPolicies()

func buildAgentRPCPolicies() map[string]agentRPCPolicy {
	authorizations := make(map[string]agentRPCPolicy)
	for _, group := range agentRPCAuthorizationGroups {
		for _, method := range group.methods {
			if _, duplicate := authorizations[method]; duplicate {
				panic("duplicate agent RPC authorization: " + method)
			}
			authorizations[method] = agentRPCPolicy{
				effect: group.effect, capability: group.capability,
			}
		}
	}
	policies := make(map[string]agentRPCPolicy, len(agentRPCTimeouts))
	for method, timeout := range agentRPCTimeouts {
		policy, ok := authorizations[method]
		if !ok {
			panic("agent RPC timeout lacks authorization: " + method)
		}
		policy.timeout = timeout
		if err := policy.validate(); err != nil {
			panic(fmt.Sprintf("invalid agent RPC policy %s: %v", method, err))
		}
		policies[method] = policy
	}
	for method := range authorizations {
		if _, ok := agentRPCTimeouts[method]; !ok {
			panic("agent RPC authorization lacks timeout: " + method)
		}
	}
	return policies
}

func agentRPCPolicyForMethod(method string) (agentRPCPolicy, error) {
	policy, ok := agentRPCPolicies[method]
	if !ok {
		return agentRPCPolicy{}, fmt.Errorf("%w: %s", errAgentRPCPolicyMissing, method)
	}
	if err := policy.validate(); err != nil {
		return agentRPCPolicy{}, fmt.Errorf("%w: %s: %v", errAgentRPCPolicyInvalid, method, err)
	}
	return policy, nil
}

func agentRPCTimeout(method string) (time.Duration, error) {
	policy, err := agentRPCPolicyForMethod(method)
	if err != nil {
		return 0, err
	}
	return policy.timeout, nil
}

type agentRPCHostIdentity struct {
	host     core.ManagedServiceHostProfile
	verified bool
}

type agentRPCHostIdentityResolution struct {
	done     chan struct{}
	identity agentRPCHostIdentity
	err      error
}

// rhelPreviewAgentRPCMethodGrants is a dormant exact-method prefilter, not an
// activation surface or a broad capability-family switch. Its empty production
// value keeps all RHEL/DNF mutations closed. An entry remains forbidden until
// parameterized RPC arguments and the durable lease kind/target/package are
// bound and the lifecycle has passed live certification.
var rhelPreviewAgentRPCMethodGrants = map[string]agentRPCCapability{}

func verifiedAgentRPCHostCapability(identity agentRPCHostIdentity) bool {
	if !identity.verified {
		return false
	}
	host := identity.host
	return validHostPlatformCapability(transport.HostPlatformResponse{
		DistroFamily:   host.DistroFamily,
		PackageManager: host.PackageFamily,
		ServiceManager: host.ServiceManager,
		DistroID:       host.DistroID,
		VersionID:      host.VersionID,
		Architecture:   host.Architecture,
	})
}

// authorizeAgentRPCPolicyForHost is the pure platform firewall. Host mutations
// require the complete HostPlatform capability identity produced by the
// agent trusted manager/systemd proof. The legacy family-only identity is
// catalogue/read compatibility data and can never authorize a mutation. DNF
// additionally requires a narrowly qualified candidate and an exact
// method/capability prefilter entry. A prefilter entry alone is deliberately
// insufficient for a parameterized method until its request and durable target
// are bound.
func authorizeAgentRPCPolicyForHost(method string, policy agentRPCPolicy, identity agentRPCHostIdentity) error {
	if err := policy.validate(); err != nil {
		return fmt.Errorf("%w: %v", errAgentRPCPolicyInvalid, err)
	}
	switch policy.effect {
	case agentRPCEffectRead, agentRPCEffectControl, agentRPCEffectAccessNarrowing:
		return nil
	case agentRPCEffectHostMutation, agentRPCEffectHostRepairMutation:
		packageFamily := strings.TrimSpace(identity.host.PackageFamily)
		switch packageFamily {
		case "apt", "pacman":
			if verifiedAgentRPCHostCapability(identity) {
				return nil
			}
			return fmt.Errorf(
				"%w: package_family=%s requires a verified HostPlatform capability identity",
				errAgentRPCPlatformCapabilityDenied,
				packageFamily,
			)
		case "":
			return errAgentRPCPlatformIdentityUnavailable
		case "dnf":
			if verifiedAgentRPCHostCapability(identity) &&
				core.IsRHELPreviewNginxCandidate(identity.host) {
				grantedCapability, granted := rhelPreviewAgentRPCMethodGrants[method]
				if granted && grantedCapability == policy.capability {
					return nil
				}
			}
			return fmt.Errorf(
				"%w: package_family=%s capability=%s",
				errAgentRPCPlatformCapabilityDenied,
				packageFamily,
				policy.capability,
			)
		default:
			return fmt.Errorf(
				"%w: package_family=%s capability=%s",
				errAgentRPCPlatformCapabilityDenied,
				packageFamily,
				policy.capability,
			)
		}
	default:
		return errAgentRPCPolicyInvalid
	}
}

// authorizeAgentRPCContext performs the exact pre-dispatch decision used by
// callAgentContext. Callers that must authorize before writing local metadata
// can reuse it without dispatching the privileged RPC.
func (p *Panel) authorizeAgentRPCContext(ctx context.Context, method string) error {
	policy, err := agentRPCPolicyForMethod(method)
	if err != nil {
		return err
	}
	if policy.effect == agentRPCEffectRead || policy.effect == agentRPCEffectControl || policy.effect == agentRPCEffectAccessNarrowing {
		return authorizeAgentRPCPolicyForHost(method, policy, agentRPCHostIdentity{})
	}
	if ctx == nil {
		ctx = context.Background()
	}
	identity, err := p.agentRPCHostIdentity(ctx)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		return fmt.Errorf("%w: %s: %w", errAgentRPCPlatformIdentityUnavailable, method, err)
	}
	if err := authorizeAgentRPCPolicyForHost(method, policy, identity); err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	return nil
}

func agentRPCMethodUnavailable(err error, method string) bool {
	var serverErr rpc.ServerError
	if !errors.As(err, &serverErr) {
		return false
	}
	return strings.TrimSpace(string(serverErr)) == "rpc: can't find method "+method
}

func (p *Panel) rawAgentCallContext(ctx context.Context, method string, args, reply any) error {
	if p == nil || p.agentClient == nil {
		return errAgentRPCClientUnavailable
	}
	return p.agentClient.CallContext(ctx, method, args, reply)
}

// agentRPCHostIdentity resolves identity through the sole raw dispatcher so
// policy evaluation cannot recurse. A shared flight coalesces the first
// HostPlatform lookup without holding a mutex across the RPC: each waiter can
// still honor its own context, while waiters that remain receive the leader's
// exact result. Any cached family is intentionally enriched through
// HostPlatform when an agent is available. Without an agent, a cached family
// that is already mutation-ineligible may still produce a deterministic
// capability denial; supported APT/pacman mutation paths require the live
// verified identity and report the missing client instead.
func (p *Panel) agentRPCHostIdentity(ctx context.Context) (agentRPCHostIdentity, error) {
	if p == nil {
		return agentRPCHostIdentity{}, errAgentRPCClientUnavailable
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return agentRPCHostIdentity{}, err
	}

	// A fully published identity is immutable for the panel lifetime and can
	// take the fast path without consulting the flight registry.
	p.pkgFamilyMu.Lock()
	if p.hostPlatformKnown {
		response := p.hostPlatformVal
		family := strings.TrimSpace(p.pkgFamilyVal)
		p.pkgFamilyMu.Unlock()
		host, ok := managedServiceHostProfileFromResponse(response)
		if !ok {
			return agentRPCHostIdentity{}, errors.New("cached HostPlatform identity is invalid")
		}
		if family != "" && family != host.PackageFamily {
			return agentRPCHostIdentity{}, errors.New("cached HostPlatform identity conflicts with cached PkgFamily")
		}
		return agentRPCHostIdentity{host: host, verified: true}, nil
	}
	p.pkgFamilyMu.Unlock()

	p.hostPlatformResolutionMu.Lock()
	if err := ctx.Err(); err != nil {
		p.hostPlatformResolutionMu.Unlock()
		return agentRPCHostIdentity{}, err
	}
	if resolution := p.hostPlatformResolution; resolution != nil {
		p.hostPlatformResolutionMu.Unlock()
		select {
		case <-resolution.done:
			if err := ctx.Err(); err != nil {
				return agentRPCHostIdentity{}, err
			}
			return resolution.identity, resolution.err
		case <-ctx.Done():
			return agentRPCHostIdentity{}, ctx.Err()
		}
	}

	// The cache must be checked again after joining the flight registry: a
	// previous leader may have published and cleared its completed flight
	// between the fast-path read and this critical section.
	p.pkgFamilyMu.Lock()
	family := strings.TrimSpace(p.pkgFamilyVal)
	if p.hostPlatformKnown {
		response := p.hostPlatformVal
		p.pkgFamilyMu.Unlock()
		p.hostPlatformResolutionMu.Unlock()
		host, ok := managedServiceHostProfileFromResponse(response)
		if !ok {
			return agentRPCHostIdentity{}, errors.New("cached HostPlatform identity is invalid")
		}
		if family != "" && family != host.PackageFamily {
			return agentRPCHostIdentity{}, errors.New("cached HostPlatform identity conflicts with cached PkgFamily")
		}
		return agentRPCHostIdentity{host: host, verified: true}, nil
	}
	hasAgent := p.agentClient != nil
	if family != "" && !hasAgent && family != "apt" && family != "pacman" {
		p.pkgFamilyMu.Unlock()
		p.hostPlatformResolutionMu.Unlock()
		return agentRPCHostIdentity{
			host: core.ManagedServiceHostProfile{PackageFamily: family},
		}, nil
	}
	p.pkgFamilyMu.Unlock()
	if !hasAgent {
		p.hostPlatformResolutionMu.Unlock()
		return agentRPCHostIdentity{}, errAgentRPCClientUnavailable
	}

	resolution := &agentRPCHostIdentityResolution{done: make(chan struct{})}
	p.hostPlatformResolution = resolution
	p.hostPlatformResolutionMu.Unlock()

	go func(resolution *agentRPCHostIdentityResolution, family string) {
		identityCtx, cancel := context.WithTimeout(
			context.Background(),
			agentRPCHostIdentityTimeout,
		)
		defer cancel()
		identity, resolveErr := func() (agentRPCHostIdentity, error) {
			var response transport.HostPlatformResponse
			err := p.rawAgentCallContext(
				identityCtx,
				"Agent.HostPlatform",
				&transport.Empty{},
				&response,
			)
			if err == nil {
				host, ok := managedServiceHostProfileFromResponse(response)
				if !ok {
					return agentRPCHostIdentity{}, errors.New("HostPlatform returned an invalid identity")
				}
				p.pkgFamilyMu.Lock()
				if p.hostPlatformKnown {
					publishedResponse := p.hostPlatformVal
					publishedFamily := strings.TrimSpace(p.pkgFamilyVal)
					p.pkgFamilyMu.Unlock()
					publishedHost, ok := managedServiceHostProfileFromResponse(publishedResponse)
					if !ok {
						return agentRPCHostIdentity{}, errors.New("published HostPlatform identity is invalid")
					}
					if publishedFamily != "" && publishedFamily != publishedHost.PackageFamily {
						return agentRPCHostIdentity{}, errors.New("published HostPlatform identity conflicts with cached PkgFamily")
					}
					return agentRPCHostIdentity{host: publishedHost, verified: true}, nil
				}
				publishedFamily := strings.TrimSpace(p.pkgFamilyVal)
				if publishedFamily != "" && publishedFamily != host.PackageFamily {
					p.pkgFamilyMu.Unlock()
					return agentRPCHostIdentity{}, errors.New("HostPlatform identity conflicts with cached PkgFamily")
				}
				p.hostPlatformVal = response
				p.hostPlatformKnown = true
				p.pkgFamilyVal = host.PackageFamily
				p.pkgFamilyMu.Unlock()
				return agentRPCHostIdentity{host: host, verified: true}, nil
			}
			if identityCtx.Err() != nil {
				return agentRPCHostIdentity{}, identityCtx.Err()
			}
			if !agentRPCMethodUnavailable(err, "Agent.HostPlatform") {
				return agentRPCHostIdentity{}, fmt.Errorf("read HostPlatform: %w", err)
			}

			// Only an agent that truly predates HostPlatform may use this
			// compatibility fallback. Family-only dnf remains blocked by the
			// platform firewall.
			if family == "" {
				p.pkgFamilyMu.Lock()
				family = strings.TrimSpace(p.pkgFamilyVal)
				p.pkgFamilyMu.Unlock()
			}
			if family == "" {
				if err := p.rawAgentCallContext(
					identityCtx,
					"Agent.PkgFamily",
					&transport.Empty{},
					&family,
				); err != nil {
					if identityCtx.Err() != nil {
						return agentRPCHostIdentity{}, identityCtx.Err()
					}
					return agentRPCHostIdentity{}, fmt.Errorf("read legacy PkgFamily: %w", err)
				}
			}
			family = strings.TrimSpace(family)
			if family == "" {
				return agentRPCHostIdentity{}, errors.New("legacy PkgFamily returned an empty identity")
			}
			p.pkgFamilyMu.Lock()
			if p.pkgFamilyVal == "" {
				p.pkgFamilyVal = family
			}
			publishedFamily := strings.TrimSpace(p.pkgFamilyVal)
			p.pkgFamilyMu.Unlock()
			if publishedFamily != family {
				return agentRPCHostIdentity{}, errors.New("legacy PkgFamily conflicts with cached PkgFamily")
			}
			return agentRPCHostIdentity{
				host: core.ManagedServiceHostProfile{PackageFamily: publishedFamily},
			}, nil
		}()

		p.hostPlatformResolutionMu.Lock()
		resolution.identity = identity
		resolution.err = resolveErr
		if p.hostPlatformResolution == resolution {
			p.hostPlatformResolution = nil
		}
		close(resolution.done)
		p.hostPlatformResolutionMu.Unlock()
	}(resolution, family)

	select {
	case <-resolution.done:
		if err := ctx.Err(); err != nil {
			return agentRPCHostIdentity{}, err
		}
		return resolution.identity, resolution.err
	case <-ctx.Done():
		return agentRPCHostIdentity{}, ctx.Err()
	}
}

// callAgent is the compatibility entry point for handlers that do not yet
// propagate an HTTP/request context. It still uses CallContext and a reviewed,
// method-specific hard deadline. New code should prefer callAgentContext.
func (p *Panel) callAgent(method string, args, reply any) error {
	return p.callAgentContext(context.Background(), method, args, reply)
}

type agentRPCReadTimeKey struct{}

// withAgentRPCReadTime lets the reads asked under ctx take up to limit where
// their own policy gives them less: the final check of setup waits for a slow
// server, while the same question behind an ordinary page keeps its limit.
func withAgentRPCReadTime(ctx context.Context, limit time.Duration) context.Context {
	return context.WithValue(ctx, agentRPCReadTimeKey{}, limit)
}

func agentRPCCallTime(ctx context.Context, own time.Duration) time.Duration {
	if limit, ok := ctx.Value(agentRPCReadTimeKey{}).(time.Duration); ok {
		return max(own, limit)
	}
	return own
}

func (p *Panel) callAgentContext(parent context.Context, method string, args, reply any) error {
	policy, err := agentRPCPolicyForMethod(method)
	if err != nil {
		return err
	}
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, agentRPCCallTime(parent, policy.timeout))
	defer cancel()
	if err := p.authorizeAgentRPCContext(ctx, method); err != nil {
		return err
	}
	return p.rawAgentCallContext(ctx, method, args, reply)
}
