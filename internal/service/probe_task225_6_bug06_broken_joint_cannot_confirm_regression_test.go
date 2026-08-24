package service

import (
	"testing"
	"task225-timberjoint/internal/store"
)

func TestBug06BrokenJointCannotBeConfirmed(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	app, err := New(db)
	if err != nil { t.Fatal(err) }
	b, err := app.Batches.Create(BatchCreateInput{Name: "broken-confirm", CoordinateSystem: "CGCS2000", LengthUnit: "mm", ClosureTolerance: 2, DirectionTolDeg: 10})
	if err != nil { t.Fatal(err) }
	p1, err := app.Points.Add(b.ID, PointAddInput{No: "P001", X: 0})
	if err != nil { t.Fatal(err) }
	p2, err := app.Points.Add(b.ID, PointAddInput{No: "P002", X: 100})
	if err != nil { t.Fatal(err) }
	j, err := app.Joints.Create(b.ID, "N001", []string{p1.ID, p2.ID}, nil)
	if err != nil { t.Fatal(err) }
	if _, err := app.Joints.Check(j.ID); err != nil { t.Fatal(err) }
	broken, err := app.Joints.Get(j.ID)
	if err != nil { t.Fatal(err) }
	if broken.Status != "broken" { t.Fatalf("fixture did not produce broken joint: %s", broken.Status) }
	if _, err := app.Joints.Confirm(j.ID); err == nil { t.Fatal("broken joint was confirmed") }
}
