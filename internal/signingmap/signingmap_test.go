package signingmap

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func tpl() Template {
	return Template{ID: "t1", Name: "Leave form",
		Parties: []Party{{ID: "p1", Name: "Employee"}, {ID: "p2", Name: "Approver"}},
		Fields: []Field{{ID: "name", Type: "text", Party: "p1", TextValued: true}, {ID: "days", Type: "number", Party: "p1", TextValued: true},
			{ID: "sig", Type: "signature", Party: "p2"}}}
}

func TestValidate(t *testing.T) {
	ok := Settings{EmployeeParty: "p1", ApproverParty: "p2", Fields: map[string]string{"name": EmployeeName, "days": Days}}
	if err := Validate(ok, tpl()); err != nil {
		t.Fatal(err)
	}
	big := map[string]string{}
	for i := 0; i <= MaxFields; i++ {
		big[fmt.Sprint(i)] = Days
	}
	cases := map[string]struct {
		s    Settings
		want error
	}{
		"employee party": {Settings{EmployeeParty: "x", ApproverParty: "p2"}, ErrParty},
		"approver party": {Settings{EmployeeParty: "p1", ApproverParty: "x"}, ErrParty},
		"same party":     {Settings{EmployeeParty: "p1", ApproverParty: "p1"}, ErrParty},
		"too many":       {Settings{EmployeeParty: "p1", ApproverParty: "p2", Fields: big}, ErrField},
		"missing field":  {Settings{EmployeeParty: "p1", ApproverParty: "p2", Fields: map[string]string{"x": Days}}, ErrField},
		"signature":      {Settings{EmployeeParty: "p1", ApproverParty: "p2", Fields: map[string]string{"sig": Days}}, ErrField},
		"unknown value":  {Settings{EmployeeParty: "p1", ApproverParty: "p2", Fields: map[string]string{"name": "salary"}}, ErrValue},
	}
	for name, c := range cases {
		if err := Validate(c.s, tpl()); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// The approver may sign as several parties (each with another certificate);
// every party of the template must be taken.
func TestValidateApproverSignsTwice(t *testing.T) {
	three := tpl()
	three.Parties = append(three.Parties, Party{ID: "p3", Name: "Company"})
	ok := Settings{EmployeeParty: "p1", ApproverParty: "p2", ApproverExtra: []string{"p3"}}
	if err := Validate(ok, three); err != nil {
		t.Fatal(err)
	}
	if got := ok.ApproverParties(); len(got) != 2 || got[0] != "p2" || got[1] != "p3" {
		t.Fatalf("approver parties %v", got)
	}
	for name, s := range map[string]Settings{
		"unassigned party": {EmployeeParty: "p1", ApproverParty: "p2"},
		"unknown extra":    {EmployeeParty: "p1", ApproverParty: "p2", ApproverExtra: []string{"p3", "x"}},
		"extra twice":      {EmployeeParty: "p1", ApproverParty: "p2", ApproverExtra: []string{"p3", "p3"}},
		"extra = approver": {EmployeeParty: "p1", ApproverParty: "p2", ApproverExtra: []string{"p2", "p3"}},
		"extra = employee": {EmployeeParty: "p1", ApproverParty: "p2", ApproverExtra: []string{"p1", "p3"}},
	} {
		if err := Validate(s, three); !errors.Is(err, ErrParty) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestRender(t *testing.T) {
	s := Settings{Fields: map[string]string{"a": EmployeeName, "b": Department, "c": AbsenceType, "d": StartDate, "e": EndDate,
		"f": Days, "g": Reason, "h": ApproverName, "i": Today}}
	got := Render(s, Values{EmployeeName: "Мария", Department: "Platform", AbsenceType: "Annual leave",
		Start: time.Date(2026, 8, 3, 0, 0, 0, 0, time.UTC), End: time.Date(2026, 8, 7, 23, 0, 0, 0, time.UTC), Days: 35,
		Reason: "Holiday", ApproverName: "Petar", Today: time.Date(2026, 7, 1, 9, 30, 0, 0, time.UTC)}, map[string]string{"a": "text"})
	want := map[string]string{"a": "Мария", "b": "Platform", "c": "Annual leave", "d": "03.08.2026", "e": "07.08.2026", "f": "3.5",
		"g": "Holiday", "h": "Petar", "i": "01.07.2026"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	if len(got) != len(want) {
		t.Fatal("extra values")
	}
}

// TestRenderDateFields: dates mapped to "date" fields use the signing
// module's YYYY-MM-DD; other fields keep DD.MM.YYYY.
func TestRenderDateFields(t *testing.T) {
	s := Settings{Fields: map[string]string{"from": StartDate, "to": EndDate, "today": Today, "label": StartDate, "days": Days}}
	got := Render(s, Values{Start: time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC), End: time.Date(2026, 12, 17, 23, 0, 0, 0, time.UTC),
		Days: 30, Today: time.Date(2026, 12, 14, 11, 31, 0, 0, time.UTC)},
		map[string]string{"from": "date", "to": "date", "today": "date", "label": "text", "days": "number"})
	want := map[string]string{"from": "2026-12-15", "to": "2026-12-17", "today": "2026-12-14", "label": "15.12.2026", "days": "3"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}
