package service

import (
	"testing"
	"time"
	"task225-timberjoint/internal/store"
)

func TestBug09SupersedingVersionPreservesOriginalPublishTime(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	app, err := New(db)
	if err != nil { t.Fatal(err) }
	b, err := app.Batches.Create(BatchCreateInput{Name: "version-time", CoordinateSystem: "CGCS2000", LengthUnit: "mm", ClosureTolerance: 2, DirectionTolDeg: 10})
	if err != nil { t.Fatal(err) }
	p1, err := app.Points.Add(b.ID, PointAddInput{No: "P001", X: 0})
	if err != nil { t.Fatal(err) }
	p2, err := app.Points.Add(b.ID, PointAddInput{No: "P002", X: 0.5})
	if err != nil { t.Fatal(err) }
	j, err := app.Joints.Create(b.ID, "N001", []string{p1.ID, p2.ID}, nil)
	if err != nil { t.Fatal(err) }
	if _, err := app.Joints.Check(j.ID); err != nil { t.Fatal(err) }
	for i := 0; i < 3; i++ { if _, err := app.Batches.Advance(b.ID); err != nil { t.Fatal(err) } }
	v1, err := app.Versions.Publish(b.ID, "N001", "initial survey")
	if err != nil { t.Fatal(err) }
	original := *v1.PublishedAt
	time.Sleep(20 * time.Millisecond)
	v2, err := app.Versions.Publish(b.ID, "N001", "revised survey")
	if err != nil { t.Fatal(err) }
	if v2.VersionNo != 2 { t.Fatalf("unexpected version number: %d", v2.VersionNo) }
	old, err := app.Versions.Get(v1.ID)
	if err != nil { t.Fatal(err) }
	if old.Status != "superseded" { t.Fatalf("old version status: %s", old.Status) }
	if old.PublishedAt == nil || !old.PublishedAt.Equal(original) { t.Fatalf("superseded version publish time changed: before=%v after=%v", original, old.PublishedAt) }
}
