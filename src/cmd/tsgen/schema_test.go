package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"testing"
)

func TestDiagram(t *testing.T) {
	a, err := diagram()
	if err != nil {
		t.Fatal(err)
	}
	b, err := diagram()
	if err != nil || !bytes.Equal(a, b) {
		t.Fatal("schema unstable", err)
	}
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`PRAGMA foreign_keys=ON; CREATE TABLE parent(id integer primary key); CREATE TABLE child(ref integer REFERENCES parent(id)); CREATE UNIQUE INDEX lookup ON child(ref); INSERT INTO parent VALUES (987654);`); err != nil {
		t.Fatal(err)
	}
	data, err := metadata(db)
	var tables []entity
	if err != nil || json.Unmarshal(data, &tables) != nil || len(tables) != 2 || bytes.Contains(data, []byte("987654")) {
		t.Fatal(err, string(data))
	}
	c := tables[0]
	if c.Name != "child" || len(c.Links) != 1 || c.Links[0] != (link{"ref", "parent", "id", false}) || len(c.Indexes) != 1 || !c.Indexes[0].Unique || c.Indexes[0].Columns[0] != "ref" || tables[1].Columns[0].PK != 1 {
		t.Fatal(tables)
	}
}
