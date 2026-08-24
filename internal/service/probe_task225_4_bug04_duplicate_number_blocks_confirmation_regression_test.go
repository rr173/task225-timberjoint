package service

import (
	"testing"

	"task225-timberjoint/internal/store"
)

func TestBug04DuplicateNumberBlocksConfirmation(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	app, err := New(db)
	if err != nil { t.Fatal(err) }
	batch, err := app.Batches.Create(BatchCreateInput{Name: "duplicate-number", CoordinateSystem: "CGCS2000", LengthUnit: "mm", ClosureTolerance: 2, DirectionTolDeg: 10})
	if err != nil { t.Fatal(err) }
	p1, err := app.Points.Add(batch.ID, PointAddInput{No: "P001", X: 0})
	if err != nil { t.Fatal(err) }
	p2, err := app.Points.Add(batch.ID, PointAddInput{No: "P002", X: 1})
	if err != nil { t.Fatal(err) }
	member, err := app.Members.Add(batch.ID, MemberAddInput{No: "P001", MemberType: "梁", EndX: 10})
	if err != nil { t.Fatal(err) }
	joint, err := app.Joints.Create(batch.ID, "N001", []string{p1.ID, p2.ID}, []string{member.ID})
	if err != nil { t.Fatal(err) }
	report, err := app.Joints.Check(joint.ID)
	if err != nil { t.Fatal(err) }
	if report.NumberingOK || len(report.Duplicates) != 1 {
		t.Fatalf("duplicate numbering was not reported: %+v", report)
	}
	restored, err := app.Joints.Get(joint.ID)
	if err != nil { t.Fatal(err) }
	if restored.Status != "broken" {
		t.Fatalf("duplicate-number node became publishable: %s", restored.Status)
	}
}
