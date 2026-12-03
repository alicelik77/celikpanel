package main

import (
	"fmt"
	"log"

	"github.com/alicelik/celikpanel/internal/transport"
)

// Pool Management RPCs

// GetPHPPoolConfig returns detailed pool configuration
func (a *Agent) GetPHPPoolConfig(req transport.GetPHPPoolConfigRequest, resp *transport.PHPPoolConfig) error {
	log.Printf("Getting pool config for %s (PHP %s)", req.PoolName, req.Version)

	var config *transport.PHPPoolConfig
	var err error
	switch req.PHPForm {
	case transport.SitePHPFormPerSite:
		// R3-0: the pool section of the site's own PHP service; the pool
		// name must be that site's.
		if req.SiteID < 1 || req.PoolName != fmt.Sprintf("site%d", req.SiteID) {
			return fmt.Errorf("the pool name does not belong to site %d", req.SiteID)
		}
		config, err = a.phpManager.PoolManager.GetPerSitePoolConfig(req.SiteID)
	case "", transport.SitePHPFormShared:
		config, err = a.phpManager.PoolManager.GetPoolConfig(req.Version, req.PoolName)
	default:
		return fmt.Errorf("unknown PHP form %q", req.PHPForm)
	}
	if err != nil {
		return err
	}

	*resp = *config
	return nil
}

// UpdatePHPPoolConfig updates pool configuration
func (a *Agent) UpdatePHPPoolConfig(req transport.PHPPoolConfigRequest, resp *transport.Empty) error {
	log.Printf("Updating pool config for %s (PHP %s)", req.PoolConfig.Name, req.Version)

	return a.phpManager.PoolManager.UpdatePoolConfig(req.Version, &req.PoolConfig)
}

// DeletePHPPool deletes a pool
func (a *Agent) DeletePHPPool(req transport.DeletePHPPoolRequest, resp *transport.Empty) error {
	log.Printf("Deleting pool %s (PHP %s)", req.PoolName, req.Version)

	return a.phpManager.PoolManager.DeletePoolByName(req.Version, req.PoolName)
}

// Configuration Management RPCs

// GetExtendedPHPConfig returns comprehensive PHP configuration
func (a *Agent) GetExtendedPHPConfig(req transport.PHPVersionRequest, resp *transport.ExtendedPHPConfig) error {
	log.Printf("Getting extended PHP %s configuration", req.Version)

	config, err := a.phpManager.ConfigManager.GetExtendedConfig(req.Version)
	if err != nil {
		return err
	}

	*resp = *config
	return nil
}

// UpdateExtendedPHPConfig updates comprehensive PHP configuration
func (a *Agent) UpdateExtendedPHPConfig(req transport.ExtendedPHPConfigRequest, resp *transport.Empty) error {
	log.Printf("Updating extended PHP %s configuration", req.Version)

	if err := a.phpManager.ConfigManager.UpdateExtendedConfig(req.Version, &req.Config); err != nil {
		return err
	}
	afterPHPServerChange(req.Version, "php.ini") // R3a part 5
	return nil
}

// MigratePHPPool migrates a pool from one PHP version to another
func (a *Agent) MigratePHPPool(req transport.MigratePHPPoolRequest, resp *transport.Empty) error {
	log.Printf("Migrating pool %s from PHP %s to PHP %s", req.PoolName, req.OldVersion, req.NewVersion)

	return a.phpManager.PoolManager.MigratePool(req.OldVersion, req.NewVersion, req.PoolName)
}
