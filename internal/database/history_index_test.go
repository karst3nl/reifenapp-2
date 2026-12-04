package database

import (
	"context"
	"strings"
	"testing"
)

func TestHistoryIndexTriggerSearchWarningsAndInvalidDate(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	if _, err := db.Exec(`INSERT INTO history_events(claim_id,operation,occurred_at,place,name,plate,car,payload,source,import_key)
		VALUES(NULL,'imported','bad-date','C1.1','MÜLLER','MZ-ÜB 1','Testauto',
		'{"notes":"ÜBER","tire_type":"Sommer","front_depth":"3,0","rear_depth":"NaN"}','csv','index-test')`); err != nil {
		t.Fatal(err)
	}
	var text string
	var warnings int
	var occurred int64
	if err := db.QueryRow(`SELECT search_text,warning_count,occurred_ns FROM history_index
		JOIN history_events ON history_events.id=history_index.event_id WHERE import_key='index-test'`).Scan(&text, &warnings, &occurred); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "müller") || !strings.Contains(text, "über") {
		t.Fatalf("search text not normalised: %q", text)
	}
	if warnings != 1 {
		t.Fatalf("warning_count=%d want 1", warnings)
	}
	if occurred != -1 {
		t.Fatalf("invalid date occurred_ns=%d want -1", occurred)
	}
	rows, err := Search(ctx, db, "ÜBER")
	if err != nil || len(rows) != 1 || rows[0].Name != "MÜLLER" {
		t.Fatalf("umlaut search: %+v %v", rows, err)
	}
}
