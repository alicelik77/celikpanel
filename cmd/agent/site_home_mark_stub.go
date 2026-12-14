//go:build !linux

package main

import "errors"

var errSiteHomeMarkLinuxOnly = errors.New("a site's home is marked only on Linux servers")

func writeSiteHomeMark(string, siteHomeMark) error { return errSiteHomeMarkLinuxOnly }

func readSiteHomeMark(string) (siteHomeMark, error) { return siteHomeMark{}, errSiteHomeMarkLinuxOnly }
