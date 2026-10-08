package salary

import (
	"testing"
	"time"
)

func TestApplyStatutoryContributions(t *testing.T) {
	record := &Salary{
		Month:       time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
		TotalSalary: 500000,
	}

	applyStatutoryContributions(record)

	if record.PensionContribution != 50000 {
		t.Fatalf("ОПВ: got %.2f, want 50000", record.PensionContribution)
	}
	if record.IncomeTax != 50000 {
		t.Fatalf("ИПН: got %.2f, want 50000", record.IncomeTax)
	}
	if record.MedicalContribution != 10000 {
		t.Fatalf("ВОСМС: got %.2f, want 10000", record.MedicalContribution)
	}
	if record.StatutoryDeductions != 110000 {
		t.Fatalf("общие удержания: got %.2f, want 110000", record.StatutoryDeductions)
	}
	if record.NetSalary != 390000 {
		t.Fatalf("к выплате: got %.2f, want 390000", record.NetSalary)
	}
}

func TestApplyStatutoryContributionsDoesNotDeductFromNegativeSalary(t *testing.T) {
	record := &Salary{
		Month:       time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
		TotalSalary: -1000,
	}

	applyStatutoryContributions(record)

	if record.StatutoryDeductions != 0 {
		t.Fatalf("общие удержания: got %.2f, want 0", record.StatutoryDeductions)
	}
	if record.NetSalary != -1000 {
		t.Fatalf("к выплате: got %.2f, want -1000", record.NetSalary)
	}
}

func TestKyrgyzstanSalaryHasNoAutomaticDeductions(t *testing.T) {
	record := &Salary{
		Month:       time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC),
		TotalSalary: 500000,
	}

	applyStatutoryContributionsForCountry(record, "KG")

	if record.StatutoryDeductions != 0 || record.SocialContribution != 0 {
		t.Fatalf("KG automatic deductions: got %.2f and %.2f, want 0", record.StatutoryDeductions, record.SocialContribution)
	}
	if record.NetSalary != record.TotalSalary || record.EmployerCost != record.TotalSalary {
		t.Fatalf("KG salary totals: net %.2f employer %.2f, want %.2f", record.NetSalary, record.EmployerCost, record.TotalSalary)
	}
	if record.DeductionPolicy != "KG-NOT-CONFIGURED" {
		t.Fatalf("KG policy: got %q", record.DeductionPolicy)
	}
}
