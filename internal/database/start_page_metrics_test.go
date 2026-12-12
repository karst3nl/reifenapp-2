// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package database

import (
	"context"
	"errors"
	"testing"
)

func TestStartPageSystemMetricsSettings(t *testing.T) {
	ctx := context.Background()
	db := testDB(t)
	settings, err := ReadStartPageSettings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if settings.SystemMetrics == nil || *settings.SystemMetrics != DefaultSystemMetrics() {
		t.Fatalf("default metrics: %+v", settings.SystemMetrics)
	}
	invalid := SystemMetrics{}
	settings.SystemMetrics = &invalid
	if _, err = SaveStartPageSettings(ctx, db, settings); !errors.Is(err, ErrStartPageInput) {
		t.Fatalf("empty metric selection accepted: %v", err)
	}

	metrics := SystemMetrics{Uptime: false, RAM: true, CPU: false, Printers: true}
	settings.SystemMetrics = &metrics
	saved, err := SaveStartPageSettings(ctx, db, settings)
	if err != nil {
		t.Fatal(err)
	}
	if saved.SystemMetrics == nil || *saved.SystemMetrics != metrics {
		t.Fatalf("saved metrics: %+v", saved.SystemMetrics)
	}

	// Saving the button layout without an explicit metric selection must keep
	// the stored system-tile configuration.
	saved.SystemMetrics = nil
	saved.Buttons[0].Label = "Radwechsel neu"
	if _, err = SaveStartPageSettings(ctx, db, saved); err != nil {
		t.Fatal(err)
	}
	fresh, err := ReadStartPageSettings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.SystemMetrics == nil || *fresh.SystemMetrics != metrics || fresh.Buttons[0].Label != "Radwechsel neu" {
		t.Fatalf("button save clobbered metrics: %+v %+v", fresh.SystemMetrics, fresh.Buttons[0])
	}
}
