package models4arena

import (
	"testing"
)

func TestBattleIDs(t *testing.T) {
	for _, tc := range []struct {
		id               BattleID
		user, tournament string
		stranger         bool
	}{
		{NewBattleID("tour", "p1"), "p1", "tour", false},
		{NewBattleID("", "p2"), "p2", "*", false},
		{NewStrangerBattleID("tour"), "*", "tour", true},
	} {
		user, tour := tc.id.IDs()
		if user != tc.user || tour != tc.tournament || tc.id.RivalID() != tc.user || tc.id.IsStranger() != tc.stranger {
			t.Errorf("%q: user %q, tournament %q, stranger %t", tc.id, user, tour, tc.id.IsStranger())
		}
	}
}

func TestArenaStats(t *testing.T) {
	u := UserEntity{LastPlayIDs: "p1,p2"}
	u.RivalGameUserIDs = "r1,r2"
	if u.GetRivalUserIDs() != "r1,r2" {
		t.Fatal("lost rival IDs")
	}
	if u.UpdateArenaStats("cup", "r1", "p2", 50) || u.RivalStats != "" {
		t.Fatal("credited an already recorded play")
	}
	if !u.UpdateArenaStats("cup", "r1", "p3", 5) || !u.UpdateArenaStats("cup", "r1", "p4", -7) || !u.UpdateArenaStats("", "r1", "p5", 8) {
		t.Fatal("new play rejected")
	}
	// Verify balances independently of the generated play-count wire name.
	got := u.GetRivalStats()
	if len(got) != 2 || got["r1@cup"].Balance != -2 || got["r1@*"].Balance != 8 {
		t.Fatalf("unexpected tournament balances: %#v", got)
	}
	u.SetRivalStats(nil)
	if u.RivalStats != "" || len(u.GetRivalStats()) != 0 {
		t.Fatal("stats not cleared")
	}
}

func TestInvalidStoredStats(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected corrupt stored statistics to panic")
		}
	}()
	u := RivalStatsEntity{RivalStats: "{"}
	u.GetRivalStats()
}

func TestRivalStatWire(t *testing.T) {
	for _, want := range []RivalStat{{}, {Balance: -2, PlaysCount: 3}} {
		raw, err := want.MarshalJSON()
		if err != nil {
			t.Fatal(err)
		}
		var got RivalStat
		if err = got.UnmarshalJSON(raw); err != nil || got != want {
			t.Errorf("%s decoded as %+v, %v", raw, got, err)
		}
	}
	if raw, err := (*RivalStat)(nil).MarshalJSON(); err != nil || string(raw) != "null" {
		t.Fatalf("nil encoded as %s, %v", raw, err)
	}
	for _, wire := range []string{
		`{"balance":-2,"countofplayscompleted":3,"unknown":[{},1]}`,
		`{"Balance":-2,"CountOfPlaysCompleted":3,"":true}`,
	} {
		var got RivalStat
		if err := got.UnmarshalJSON([]byte(wire)); err != nil || got != (RivalStat{Balance: -2, PlaysCount: 3}) {
			t.Errorf("%s decoded as %+v, %v", wire, got, err)
		}
	}
	var got RivalStat
	if err := got.UnmarshalJSON([]byte(`{"Balance":null,"CountOfPlaysCompleted":null}`)); err != nil || got != (RivalStat{}) {
		t.Errorf("null fields = %+v, %v", got, err)
	}
	for _, bad := range []string{`[]`, `{1:2}`, `{"Balance" 2}`, `{"Balance":}`, `{"Balance":2 "x":0}`, `{"Balance":true}`, `{"CountOfPlaysCompleted":"x"}`, `{"Balance":9223372036854775808}`, `{"CountOfPlaysCompleted":9223372036854775808}`, `{"x":[}`, `{"x":"`} {
		if err := got.UnmarshalJSON([]byte(bad)); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}
