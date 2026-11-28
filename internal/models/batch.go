package models

import (
	"errors"
	"fmt"
	"strings"
)

const maxBatchIDs = 500

// ErrBatchInput marks a batch request the client can fix (empty selection, bad ids).
var ErrBatchInput = errors.New("invalid batch")

type batchInputError struct {
	msg string
}

func (e *batchInputError) Error() string { return e.msg }

func (e *batchInputError) Unwrap() error { return ErrBatchInput }

func invalidBatch(msg string) error {
	return &batchInputError{msg: msg}
}

func normalizeBatchIDs(ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, invalidBatch("select at least one item")
	}
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, invalidBatch("invalid id")
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	if len(out) > maxBatchIDs {
		return nil, invalidBatch(fmt.Sprintf("too many items (max %d)", maxBatchIDs))
	}
	return out, nil
}

func placeholders(n int) string {
	return strings.Repeat("?,", n-1) + "?"
}

func sqlArgs(ids []int64) []any {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return args
}

func (d *DB) SetDevicesEnabled(ids []int64, enabled bool) error {
	ids, err := normalizeBatchIDs(ids)
	if err != nil {
		return err
	}
	flag := 0
	if enabled {
		flag = 1
	}
	args := make([]any, 0, 1+len(ids))
	args = append(args, flag)
	args = append(args, sqlArgs(ids)...)
	_, err = d.Exec(`UPDATE devices SET enabled = ?, updated_at = datetime('now') WHERE id IN (`+placeholders(len(ids))+`)`, args...)
	return err
}

func (d *DB) DeleteDevices(ids []int64) error {
	ids, err := normalizeBatchIDs(ids)
	if err != nil {
		return err
	}
	_, err = d.Exec(`DELETE FROM devices WHERE id IN (`+placeholders(len(ids))+`)`, sqlArgs(ids)...)
	return err
}

func (d *DB) SetAlertRulesEnabled(ids []int64, enabled bool) error {
	ids, err := normalizeBatchIDs(ids)
	if err != nil {
		return err
	}
	flag := 0
	if enabled {
		flag = 1
	}
	args := make([]any, 0, 1+len(ids))
	args = append(args, flag)
	args = append(args, sqlArgs(ids)...)
	_, err = d.Exec(`UPDATE alert_rules SET enabled = ?, updated_at = datetime('now') WHERE id IN (`+placeholders(len(ids))+`)`, args...)
	return err
}

func (d *DB) DeleteAlertRules(ids []int64) error {
	ids, err := normalizeBatchIDs(ids)
	if err != nil {
		return err
	}
	_, err = d.Exec(`DELETE FROM alert_rules WHERE id IN (`+placeholders(len(ids))+`)`, sqlArgs(ids)...)
	return err
}
