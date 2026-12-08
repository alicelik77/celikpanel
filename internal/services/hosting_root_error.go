package services

import (
	"fmt"
	"strings"

	"github.com/alicelik/celikpanel/internal/transport"
)

// HostingRootNotTraversableError is the Agent's typed refusal to create a
// site because a directory above the hosting base, which CelikPanel does not
// own, keeps the web server or the site users from reaching site files
// (native finding P3). Nothing was changed on the server; the Panel answers
// with the directory, its mode, who acts and the owner's command.
// HostingRootNotTraversableError, barındırma kökünün üstündeki, CelikPanel'e
// ait olmayan bir dizin web sunucusunu ya da site kullanıcılarını site
// dosyalarından uzak tuttuğu için Agent'ın tipli site oluşturma reddidir.
// Sunucuda hiçbir şey değişmedi.
type HostingRootNotTraversableError struct {
	Block transport.HostingRootBlock
}

func (e *HostingRootNotTraversableError) Error() string {
	return fmt.Sprintf("%s: %s (mode %s, owner %s)",
		transport.HostingRootNotTraversable, e.Block.Directory, e.Block.Mode, e.Block.Owner)
}

// WebServerRefusedConfigError is the Agent's typed answer to a site whose
// virtual host nginx refused (transport.WebServerRefusedConfig; 12 Oct 2026).
// Detail is the line of nginx's own output that names what it refused; it can
// name paths of this server.
// WebServerRefusedConfigError, sanal konağını nginx'in reddettiği bir site için
// Agent'ın tipli yanıtıdır. Detail, nginx'in neyi reddettiğini adlandıran kendi
// satırıdır.
type WebServerRefusedConfigError struct {
	Detail string
}

func (e *WebServerRefusedConfigError) Error() string {
	return transport.WebServerRefusedConfig + ": " + e.Detail
}

// SiteReachRefusedError (R4a second fix round, M-8): the reach table is
// loaded and the new site's account could not be put in it, so the site was
// not created (before anything could run its code).
type SiteReachRefusedError struct{}

func (e *SiteReachRefusedError) Error() string { return transport.SiteReachRefused }

// SiteConfigExistsError: site creation found, at the site's vhost path, a
// file that is not CelikPanel's unchanged text (an owner's own vhost with this
// name, or one CelikPanel cannot read). The file was kept, the Agent removed
// the parts it had created for the site, and the site was not created (D-031).
// Path is a path of this server.
// SiteConfigExistsError: site oluşturma, sitenin vhost yolunda CelikPanel'in
// değişmemiş metni olmayan bir dosya buldu; dosya korundu, site oluşturulmadı.
type SiteConfigExistsError struct {
	Path string
}

func (e *SiteConfigExistsError) Error() string {
	return transport.SiteConfigExists + ": " + e.Path
}

// SitePHPServiceFailedError (R3a, 2 Dec 2026): a new PHP site's own PHP
// service could not be written, started or proven, so the site was not
// created (transport.SitePHPServiceFailed). Reason is the Agent's
// php_service_* code; Detail its bounded line, which can name this server's
// paths (an administrator's).
// SitePHPServiceFailedError: yeni PHP sitesinin kendi PHP hizmeti
// kurulamadı; site oluşturulmadı.
type SitePHPServiceFailedError struct {
	Reason string
	Detail string
}

func (e *SitePHPServiceFailedError) Error() string {
	return transport.SitePHPServiceFailed + ": " + e.Reason + ": " + e.Detail
}

// NewSitePHPServiceFailedError reads the Agent's ErrorDetail
// ("<reason>: <detail>").
func NewSitePHPServiceFailedError(agentDetail string) *SitePHPServiceFailedError {
	reason, detail, _ := strings.Cut(agentDetail, ": ")
	return &SitePHPServiceFailedError{Reason: strings.TrimSpace(reason), Detail: strings.TrimSpace(detail)}
}
