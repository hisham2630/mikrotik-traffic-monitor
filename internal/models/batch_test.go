package models

import (
	"errors"
	"path/filepath"
	"testing"
)

func openBatchDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(filepath.Join(t.TempDir(), "batch.db"), "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func insertPlainDevice(t *testing.T, db *DB, name string) int64 {
	t.Helper()
	res, err := db.Exec(`INSERT INTO devices (name, host, port, username, password_encrypted, polling_interval_sec, enabled)
		VALUES (?, '10.0.0.1', 8728, 'admin', '', 5, 1)`, name)
	if err != nil {
		t.Fatal(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func TestBatchDevicesEnableDisableDelete(t *testing.T) {
	db := openBatchDB(t)
	a := insertPlainDevice(t, db, "a")
	b := insertPlainDevice(t, db, "b")
	c := insertPlainDevice(t, db, "c")

	if err := db.SetDevicesEnabled([]int64{a, b, b}, false); err != nil {
		t.Fatal(err)
	}
	for _, id := range []int64{a, b} {
		dev, err := db.GetDevice(id)
		if err != nil {
			t.Fatal(err)
		}
		if dev.Enabled {
			t.Fatalf("device %d still enabled", id)
		}
	}
	still, err := db.GetDevice(c)
	if err != nil {
		t.Fatal(err)
	}
	if !still.Enabled {
		t.Fatal("untouched device was disabled")
	}

	if err := db.SetDevicesEnabled([]int64{a}, true); err != nil {
		t.Fatal(err)
	}
	dev, err := db.GetDevice(a)
	if err != nil {
		t.Fatal(err)
	}
	if !dev.Enabled {
		t.Fatal("device was not re-enabled")
	}

	if err := db.DeleteDevices([]int64{b, c}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.GetDevice(a); err != nil {
		t.Fatal(err)
	}
	if _, err := db.GetDevice(b); err == nil {
		t.Fatal("deleted device still present")
	}
}

func TestBatchAlertRulesEnableDisableDelete(t *testing.T) {
	db := openBatchDB(t)
	deviceID := insertPlainDevice(t, db, "edge")
	mk := func() int64 {
		t.Helper()
		rule, err := db.CreateAlertRule(AlertRuleInput{
			DeviceID:       deviceID,
			Direction:      "rx",
			Condition:      "above",
			ThresholdBps:   1000,
			NotifyWhatsApp: true,
			Enabled:        true,
		})
		if err != nil {
			t.Fatal(err)
		}
		return rule.ID
	}
	a, b := mk(), mk()

	if err := db.SetAlertRulesEnabled([]int64{a}, false); err != nil {
		t.Fatal(err)
	}
	off, err := db.GetAlertRule(a)
	if err != nil {
		t.Fatal(err)
	}
	if off.Enabled {
		t.Fatal("rule still enabled")
	}
	on, err := db.GetAlertRule(b)
	if err != nil {
		t.Fatal(err)
	}
	if !on.Enabled {
		t.Fatal("other rule was disabled")
	}

	if err := db.SetAlertRulesEnabled([]int64{a}, true); err != nil {
		t.Fatal(err)
	}
	if err := db.DeleteAlertRules([]int64{b}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.GetAlertRule(a); err != nil {
		t.Fatal(err)
	}
	if _, err := db.GetAlertRule(b); err == nil {
		t.Fatal("deleted rule still present")
	}
}

func TestBatchInputValidation(t *testing.T) {
	db := openBatchDB(t)
	cases := [][]int64{nil, {}, {0}, {-1}}
	for _, ids := range cases {
		if err := db.SetDevicesEnabled(ids, false); !errors.Is(err, ErrBatchInput) {
			t.Fatalf("ids %v: got %v", ids, err)
		}
		if err := db.DeleteAlertRules(ids); !errors.Is(err, ErrBatchInput) {
			t.Fatalf("rules ids %v: got %v", ids, err)
		}
	}
	tooMany := make([]int64, maxBatchIDs+1)
	for i := range tooMany {
		tooMany[i] = int64(i + 1)
	}
	if err := db.DeleteDevices(tooMany); !errors.Is(err, ErrBatchInput) {
		t.Fatalf("over limit: %v", err)
	}
}
