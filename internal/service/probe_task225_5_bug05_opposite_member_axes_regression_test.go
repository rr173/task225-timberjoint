package service

import (
	"testing"
	"task225-timberjoint/internal/store"
)

func TestBug05OppositeMemberAxesAreNotDirectionConflict(t *testing.T) {
	db, err := testDB()
	if err != nil { t.Fatal(err) }
	defer db.Close()
	app, err := New(db)
	if err != nil { t.Fatal(err) }
	b, err := app.Batches.Create(BatchCreateInput{Name: "opposite-axes", CoordinateSystem: "CGCS2000", LengthUnit: "mm", ClosureTolerance: 2, DirectionTolDeg: 10})
	if err != nil { t.Fatal(err) }
	p1, err := app.Points.Add(b.ID, PointAddInput{No: "P001", X: 0})
	if err != nil { t.Fatal(err) }
	p2, err := app.Points.Add(b.ID, PointAddInput{No: "P002", X: 0.5})
	if err != nil { t.Fatal(err) }
	m1, err := app.Members.Add(b.ID, MemberAddInput{No: "M001", MemberType: "梁", StartX: -10, EndX: 0})
	if err != nil { t.Fatal(err) }
	m2, err := app.Members.Add(b.ID, MemberAddInput{No: "M002", MemberType: "梁", StartX: 10, EndX: 0})
	if err != nil { t.Fatal(err) }
	j, err := app.Joints.Create(b.ID, "N001", []string{p1.ID, p2.ID}, []string{m1.ID, m2.ID})
	if err != nil { t.Fatal(err) }
	rep, err := app.Joints.Check(j.ID)
	if err != nil { t.Fatal(err) }
	if rep.DirectionConflict || rep.DirectionSpread > 10 { t.Fatalf("collinear opposite members were treated as conflicting: %+v", rep) }
	got, err := app.Joints.Get(j.ID)
	if err != nil { t.Fatal(err) }
	if got.Status != "closed" { t.Fatalf("joint did not remain publishable: %s", got.Status) }
}

func testDB() (*store.DB, error) { return store.Open(":memory:") }
