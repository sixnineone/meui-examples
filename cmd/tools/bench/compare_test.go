package main

import "testing"

func TestCompareReports(t *testing.T) {
	base := report{Mode: "software", Results: []result{{Scene: "a.qml", Paint: stat{P50MS: 10, P95MS: 20}}}}
	cur := report{Mode: "software", Results: []result{{Scene: "a.qml", Paint: stat{P50MS: 10, P95MS: 20}}}}
	cmp, regressed := compareReports(base, cur, 5)
	if len(cmp) != 2 || regressed {
		t.Fatalf("identical reports: %#v regressed=%v", cmp, regressed)
	}

	cur.Results[0].Paint.P50MS = 12
	cmp, regressed = compareReports(base, cur, 5)
	if !regressed {
		t.Fatal("20% p50 regression not flagged")
	}
	if cmp[0].DeltaPct < 19.9 || cmp[0].DeltaPct > 20.1 {
		t.Fatalf("delta = %v", cmp[0].DeltaPct)
	}
}

func TestCompareReportsMissingScene(t *testing.T) {
	base := report{Results: []result{{Scene: "old.qml", Paint: stat{P50MS: 10}}}}
	cur := report{Results: []result{{Scene: "new.qml", Paint: stat{P50MS: 10}}}}
	cmp, regressed := compareReports(base, cur, 5)
	if len(cmp) != 0 || regressed {
		t.Fatalf("missing scene should be skipped: %#v regressed=%v", cmp, regressed)
	}
}
