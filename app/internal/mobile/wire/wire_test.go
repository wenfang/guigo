package wire

import (
	"testing"
)

func TestRoundTrip(t *testing.T) {
	m := CreateWindow{ID: 3, OwnScene: true, Background: 0xff8000ff, HasBackground: true,
		Parent: 2, ViewType: "spin", ViewArgs: "ünïcode"}
	var w Writer
	m.Encode(&w)
	r := Reader{Buf: w.Buf}
	if op := r.Uvarint(); op != CallCreateWindow {
		t.Fatalf("op = %d", op)
	}
	got := CreateWindow{ID: r.Int(), OwnScene: r.Bool(), Background: r.Int(), HasBackground: r.Bool(),
		Parent: r.Int(), ViewType: r.String(), ViewArgs: r.String()}
	if r.Err != nil || got.ID != 3 || !got.OwnScene || got.Background != 0xff8000ff || !got.HasBackground ||
		got.Parent != 2 || got.ViewType != m.ViewType || got.ViewArgs != m.ViewArgs {
		t.Errorf("decoded %+v (%v)", got, r.Err)
	}
	var f Writer
	f.Float(-1.5)
	f.Int(-7)
	fr := Reader{Buf: f.Buf}
	if v, n := fr.Float(), fr.Int(); v != -1.5 || n != -7 {
		t.Errorf("Float, Int = %v, %v", v, n)
	}
}

// A message cut short reads as zeros and reports it.
func TestShort(t *testing.T) {
	r := Reader{Buf: []byte{5}}
	if s := r.String(); s != "" || r.Err != ErrShort {
		t.Errorf("String = %q, %v", s, r.Err)
	}
}
