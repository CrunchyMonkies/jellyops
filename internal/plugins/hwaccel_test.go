/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package plugins

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runRenderSetup(t *testing.T, cfgDir string, extraEnv ...string) string {
	t.Helper()
	cmd := exec.Command("/bin/sh", "-c", renderSetupScript)
	cmd.Env = append(os.Environ(), "JELLYFIN_CONFIG_DIR="+cfgDir)
	cmd.Env = append(cmd.Env, extraEnv...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("renderSetupScript failed: %v\noutput: %s", err, out)
	}
	b, err := os.ReadFile(filepath.Join(cfgDir, "encoding.xml"))
	if err != nil {
		t.Fatalf("read encoding.xml: %v", err)
	}
	return string(b)
}

func TestRenderSetupScript_ReplacesSelfClosingTags(t *testing.T) {
	dir := t.TempDir()
	// Jellyfin's EncodingOptions defaults QsvDevice to string.Empty, which .NET's
	// XmlSerializer writes as a self-closing <QsvDevice /> element.
	initial := `<?xml version="1.0" encoding="utf-8"?>
<EncodingOptions>
  <HardwareAccelerationType>none</HardwareAccelerationType>
  <VaapiDevice>/dev/dri/renderD128</VaapiDevice>
  <QsvDevice />
</EncodingOptions>
`
	if err := os.WriteFile(filepath.Join(dir, "encoding.xml"), []byte(initial), 0o600); err != nil {
		t.Fatalf("write initial encoding.xml: %v", err)
	}

	got := runRenderSetup(t, dir,
		AccelTypeEnvVar+"=qsv",
		RenderDeviceEnvVar+"=/dev/dri/renderD129",
	)

	for _, want := range []string{
		"<HardwareAccelerationType>qsv</HardwareAccelerationType>",
		"<VaapiDevice>/dev/dri/renderD129</VaapiDevice>",
		"<QsvDevice>/dev/dri/renderD129</QsvDevice>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in encoding.xml:\n%s", want, got)
		}
	}
	if strings.Contains(got, "<QsvDevice />") {
		t.Errorf("self-closing <QsvDevice /> was not replaced:\n%s", got)
	}
	if n := strings.Count(got, "<QsvDevice>"); n != 1 {
		t.Errorf("expected exactly 1 <QsvDevice> element, got %d:\n%s", n, got)
	}

	// Re-running with another render node updates all tags cleanly in place.
	got2 := runRenderSetup(t, dir,
		AccelTypeEnvVar+"=vaapi",
		RenderDeviceEnvVar+"=/dev/dri/renderD130",
	)
	if n := strings.Count(got2, "<QsvDevice>"); n != 1 {
		t.Errorf("expected 1 <QsvDevice> after rerun, got %d:\n%s", n, got2)
	}
	if !strings.Contains(got2, "<HardwareAccelerationType>vaapi</HardwareAccelerationType>") ||
		!strings.Contains(got2, "<QsvDevice>/dev/dri/renderD130</QsvDevice>") ||
		!strings.Contains(got2, "<VaapiDevice>/dev/dri/renderD130</VaapiDevice>") {
		t.Errorf("rerun did not update tags in place:\n%s", got2)
	}
}

func TestRenderSetupScript_CreatesFreshFileForNVENC(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested-config")
	got := runRenderSetup(t, dir, AccelTypeEnvVar+"=nvenc")
	if !strings.Contains(got, "<HardwareAccelerationType>nvenc</HardwareAccelerationType>") {
		t.Errorf("expected nvenc HardwareAccelerationType in fresh encoding.xml:\n%s", got)
	}
}
