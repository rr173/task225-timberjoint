package service

import (
	"testing"
	"time"
	"task225-timberjoint/internal/store"
)

func TestBug07SubsecondEvidenceCapturesRemainDistinct(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	app, err := New(db)
	if err != nil { t.Fatal(err) }
	b, err := app.Batches.Create(BatchCreateInput{Name: "evidence-time", CoordinateSystem: "CGCS2000", LengthUnit: "mm", ClosureTolerance: 2, DirectionTolDeg: 10})
	if err != nil { t.Fatal(err) }
	p1, err := app.Points.Add(b.ID, PointAddInput{No: "P001", X: 0})
	if err != nil { t.Fatal(err) }
	p2, err := app.Points.Add(b.ID, PointAddInput{No: "P002", X: 0.5})
	if err != nil { t.Fatal(err) }
	j, err := app.Joints.Create(b.ID, "N001", []string{p1.ID, p2.ID}, nil)
	if err != nil { t.Fatal(err) }
	base := time.Now().UTC().Truncate(time.Second)
	if _, err := app.Evidences.Add(j.ID, "node.jpg", "same camera", base.Add(100*time.Millisecond)); err != nil { t.Fatal(err) }
	if _, err := app.Evidences.Add(j.ID, "node.jpg", "same camera", base.Add(200*time.Millisecond)); err != nil { t.Fatalf("distinct captures were deduplicated: %v", err) }
	items, err := app.Evidences.ListByJoint(j.ID)
	if err != nil { t.Fatal(err) }
	if len(items) != 2 { t.Fatalf("evidence count=%d, want 2", len(items)) }
}
