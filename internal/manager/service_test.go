package manager

import (
	"math"
	"testing"
)

func TestCalculateCompletionPercentUsesConfiguredTargetsAndActiveWeights(t *testing.T) {
	plan := &MonthlyPlan{
		PlannedRevenue:                  100,
		ActualRevenue:                   50,
		PlannedDailyCalls:               10,
		ActualCalls:                     620,
		PlannedClients:                  10,
		ActualClients:                   10,
		PlannedWeeklySuccessfulMeetings: 7,
		ActualSuccessfulMeetings:        62,
	}
	weights := &ManagerKPIWeights{
		Revenue:            40,
		NewLeads:           10,
		Calls:              25,
		SuccessfulMeetings: 25,
	}

	got := calculateCompletionPercent(plan, weights, 31)
	if math.Abs(got-(120.0/90.0*100)) > 0.001 {
		t.Fatalf("calculateCompletionPercent() = %.3f, want %.3f", got, 120.0/90.0*100)
	}
}

func TestCalculateCompletionPercentDoesNotRequireNewLeadMinimum(t *testing.T) {
	plan := &MonthlyPlan{
		PlannedRevenue:       100,
		ActualRevenue:        100,
		PlannedClients:       500,
		PlannedDailyNewLeads: 50,
		ActualClients:        2,
	}
	weights := &ManagerKPIWeights{Revenue: 50, NewLeads: 50}

	got := calculateCompletionPercent(plan, weights, 30)
	if math.Abs(got-100) > 0.001 {
		t.Fatalf("calculateCompletionPercent() = %.3f, want 100 without a new-lead target", got)
	}
}

func TestCalculateCompletionPercentIgnoresUnconfiguredTargets(t *testing.T) {
	plan := &MonthlyPlan{
		PlannedRevenue:    100,
		ActualRevenue:     100,
		PlannedDailyCalls: 0,
		ActualCalls:       90,
	}
	weights := &ManagerKPIWeights{Revenue: 50, Calls: 50}

	got := calculateCompletionPercent(plan, weights, 30)
	if math.Abs(got-100) > 0.001 {
		t.Fatalf("calculateCompletionPercent() = %.3f, want 100", got)
	}
}

func TestValidateKPIWeightsRequiresTotalOf100(t *testing.T) {
	tests := []struct {
		name    string
		weights *ManagerKPIWeights
		wantErr bool
	}{
		{
			name: "valid",
			weights: &ManagerKPIWeights{
				Revenue: 12.5, NewLeads: 12.5, Deals: 12.5, Calls: 12.5,
				Followups: 12.5, QualifiedLeads: 12.5, ScheduledMeetings: 12.5, SuccessfulMeetings: 12.5,
			},
		},
		{name: "invalid total", weights: &ManagerKPIWeights{Revenue: 90}, wantErr: true},
		{name: "invalid individual weight", weights: &ManagerKPIWeights{Revenue: 110}, wantErr: true},
		{name: "missing weights", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateKPIWeights(tt.weights)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateKPIWeights() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
