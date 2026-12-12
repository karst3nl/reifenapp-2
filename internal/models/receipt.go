// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 karst3nl and contributors

package models

import (
	"encoding/json"
	"fmt"
)

type Receipt struct {
	EventID   int64
	ClaimID   int64
	Operation string
	Date      string
	Place     string
	Name      string
	Plate     string
	Car       string
	Source    string
	Employee  string
	Payload   json.RawMessage
}

func ReceiptPath(claimID int64, operation string) string {
	return fmt.Sprintf("/api/receipts/%d/%s.pdf", claimID, operation)
}

func LabelPath(claimID int64, operation string) string {
	return fmt.Sprintf("/api/labels/%d/%s.pdf", claimID, operation)
}
