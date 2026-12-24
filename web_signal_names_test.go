//go:build linux

package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/LarsArtmann/emeet-pixyd/internal/pixy"
)

// TestWebPanel_PerKeySignalNamesSurviveHTMLLowercasing fails on any camelCase
// signal declared through the per-key attribute form (for example
// data-signals:documentTitle): HTML lowercases attribute names, so the page
// declares documenttitle while expressions read $documentTitle.
func TestWebPanel_PerKeySignalNamesSurviveHTMLLowercasing(t *testing.T) {
	t.Parallel()

	perKeySignalAttribute := regexp.MustCompile(`data-signals:([A-Za-z0-9_]+)=`)

	var buf bytes.Buffer

	err := page(webStatus{
		Camera:      pixy.StateTracking,
		Online:      true,
		PTZValues:   pixy.HomePTZ(),
		PresetNames: []string{"desk"},
	}).Render(t.Context(), &buf)
	if err != nil {
		t.Fatalf("render page: %v", err)
	}

	html := buf.String()

	for _, match := range perKeySignalAttribute.FindAllStringSubmatch(html, -1) {
		if match[1] != strings.ToLower(match[1]) {
			t.Errorf(
				"signal %q is declared through %s: HTML lowercases attribute names, "+
					"so the page declares %q while expressions read $%s; "+
					"use the object form data-signals=\"{%s:'...'}\"",
				match[1], match[0], strings.ToLower(match[1]), match[1], match[1],
			)
		}
	}
}

func TestWebPanel_DocumentTitleSignalIsDeclaredForTheTitleExpression(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	status := webStatus{Camera: pixy.StatePrivacy, Online: true, PTZValues: pixy.HomePTZ()}

	err := page(status).Render(t.Context(), &buf)
	if err != nil {
		t.Fatalf("render page: %v", err)
	}

	html := buf.String()

	if !strings.Contains(html, "$documentTitle") {
		t.Fatalf("the title expression no longer reads $documentTitle")
	}

	if !strings.Contains(html, "data-signals=\"{documentTitle:") {
		t.Errorf(
			"no data-signals object declares documentTitle (want data-signals=\"{documentTitle:'%s'}\"), "+
				"so the title expression evaluates against an unset signal and the tab loses its label",
			status.Camera,
		)
	}
}
