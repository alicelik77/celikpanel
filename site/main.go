// Command site builds the public website of CelikPanel (celikpanel.net).
//
// The pages are static HTML generated from Go html/template templates
// (templates/) and one text catalogue per language (text/). Turkish is at the
// root of the site and every other language in its folder (en/, de/, fr/, cn/,
// ar/, ru/, es/, pt/). Turkish and English carry the whole site, the
// notes of every beta and the licence among it (notes.go, read from docs/ and
// LICENSE); the other
// seven carry the home, free, technical details, download and systems pages
// and link the English page for the rest, saying so. The stylesheet and the two small scripts (assets/) are
// copied beside them. Nothing is needed at run time: every page reads without
// JavaScript, makes no outside request and keeps to the portal's strict
// Content-Security-Policy (no inline script or style).
//
// Usage, from the repository root:
//
//	go run ./site                    # write the pages into download-portal/
//	go run ./site -preview DIR       # a copy openable from disk, with the
//	                                 # current release filled in
//	go run ./site -fix-sources       # rewrite the line numbers of citations
//	                                 # whose phrase moved (see sources.go)
//
// The generated files are committed under download-portal/ and listed with
// their SHA-256 in download-portal/site.sha256. deploy/build-download-portal.sh
// ships exactly those bytes and fills the release placeholders
// (@@CP_RELEASE_…@@) of the published release; TestCommittedSiteIsCurrent
// fails when a template, a catalogue or an asset changed without running
// `go run ./site` again.
//
// Adding a page: add its output paths to `pages` in site.go, write
// templates/<key>.html defining "lead" (the page's statement) and "main"
// (its numbered parts), add the generated paths to SITE_OWN_FILES in
// deploy/promote-download-portal.py, add <key>.title and <key>.description (and its text)
// to every catalogue whose language has the page (the seven leave out what
// English and Turkish write alike), give every text that holds a number its source in
// site/sources.json (a "cite" of path:line and a phrase of that line in
// "says": the phrase is the proof, the line number is kept current with
// -fix-sources), link the page from the navigation if it belongs there, then
// run `go run ./site` and the tests. A release's notes need none of this: a
// changelog file of a beta or rc makes their two pages.
//
// Herkese açık sitenin üreticisi: sayfalar şablonlardan ve dil başına bir metin
// kataloğundan üretilir, download-portal/ altına yazılır ve site.sha256 ile
// listelenir. Şablon ya da metin değişince `go run ./site` yeniden çalıştırılır.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	out := flag.String("out", "download-portal", "directory the pages are written into")
	preview := flag.String("preview", "", "write a disk-openable preview with the current release into this directory instead")
	fix := flag.Bool("fix-sources", false, "rewrite the line numbers of citations whose quoted phrase moved to one other line (site/sources.json, site/changelog, site/problems.json)")
	flag.Parse()
	var err error
	if *fix {
		var moved []string
		moved, err = fixSources(".", true)
		for _, m := range moved {
			fmt.Println("moved", m)
		}
		if err == nil && len(moved) == 0 {
			fmt.Println("every citation is on its line")
		}
	} else if *preview != "" {
		err = writePreview(*out, *preview)
	} else {
		err = writeSite(*out)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "site:", err)
		os.Exit(1)
	}
}
