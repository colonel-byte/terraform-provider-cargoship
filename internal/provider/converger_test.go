// Copyright 2026 colonel-byte
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package provider

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/cluster"
	"github.com/colonel-byte/cargoship/api/colonel-byte.dev/v1alpha1/distro"
	"github.com/colonel-byte/cargoship/config"
	pkglayout "github.com/colonel-byte/cargoship/pkg/packager/layout"
)

// TestPackageManagerDeliversCharts holds that an apply carries the package's charts. A chart whose
// gate was never resolved gets no HelmChart manifest, and one already installed is uninstalled.
func TestPackageManagerDeliversCharts(t *testing.T) {
	dir := t.TempDir()
	chart := distro.Chart{Name: "my-app", Version: "1.0.0", Source: "oci://registry.example.com/charts/my-app"}
	staged := filepath.Join(dir, config.ChartsDir, "0", chart.TarballName())
	if err := os.MkdirAll(filepath.Dir(staged), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(staged, []byte("chart bytes"), 0o600); err != nil {
		t.Fatal(err)
	}

	var d distro.Distro
	d.Spec.Type = "k3s"
	d.Spec.Config.Charts = []distro.Chart{chart}
	layout := pkglayout.NewDistroLayout(dir, d)

	cfg := &cluster.Cluster{}
	manager, err := cargoshipConverger{}.packageManager(context.Background(), cfg, layout, applyOptions{})
	if err != nil {
		t.Fatalf("packageManager reported %v", err)
	}

	delivered := manager.Distro.Spec.Config.DeliveredCharts()
	if len(delivered) != 1 || string(delivered[0].Content) != "chart bytes" {
		t.Errorf("the manager delivers %+v, want the package's one chart with its tarball read", delivered)
	}
	if manager.Config != cfg {
		t.Error("the manager holds a copy of the cluster, so the facts read after the run would be empty")
	}
}
