package service

import (
	"testing"
	"task225-timberjoint/internal/store"
)

func TestBug08GapPointIsNotReportedAsContactError(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	app, err := New(db)
	if err != nil { t.Fatal(err) }
	b, err := app.Batches.Create(BatchCreateInput{Name: "gap-report", CoordinateSystem: "CGCS2000", LengthUnit: "mm", ClosureTolerance: 2, DirectionTolDeg: 10})
	if err != nil { t.Fatal(err) }
	p1, err := app.Points.Add(b.ID, PointAddInput{No: "P001", X: 0})
	if err != nil { t.Fatal(err) }
	p2, err := app.Points.Add(b.ID, PointAddInput{No: "P002", X: 0.5})
	if err != nil { t.Fatal(err) }
	if _, err := app.Points.MarkStatus(p2.ID, "gap"); err != nil { t.Fatal(err) }
	j, err := app.Joints.Create(b.ID, "N001", []string{p1.ID, p2.ID}, nil)
	if err != nil { t.Fatal(err) }
	rep, err := app.Joints.Check(j.ID)
	if err != nil { t.Fatal(err) }
	if rep.ContactErrors != 0 { t.Fatalf("gap point was counted as contact error: %+v", rep) }
}
