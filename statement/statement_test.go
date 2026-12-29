package statement

import (
	"strings"
	"testing"
	"time"
)

func TestOverdueLearnersDrivesStatementStatus(t *testing.T) {
	s := AccountStatement{Account: "North Campus", Courses: []Course{{Name: "Algebra", Learners: []Learner{
		{Name: "Mina", Deadline: "2026-10-20"}, {Name: "Tao", Deadline: "2026-10-28"}, {Name: "Iris", Deadline: "2026-10-20", Complete: true},
	}}}}
	got := s.OverdueLearners(time.Date(2026, 10, 24, 0, 0, 0, 0, time.UTC))
	if len(got) != 1 || got[0] != "Mina" {
		t.Fatalf("overdue learners = %v, want [Mina]", got)
	}
	if want := "| Algebra | Mina | 2026-10-20 | overdue |"; !strings.Contains(s.Markdown(time.Date(2026, 10, 24, 0, 0, 0, 0, time.UTC), "October"), want) {
		t.Fatalf("statement did not mark overdue learner")
	}
}
