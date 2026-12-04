package services

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/google/uuid"

	"lendogo-backend/structures/models"
)

type fakeLoanRepo struct {
	createdLoan      *models.LoanApplication
	loanByID         *models.LoanApplication
	createdSchedules []models.EMISchedule
}

func (f *fakeLoanRepo) CreateApplication(loan *models.LoanApplication) error {
	f.createdLoan = loan
	return nil
}
func (f *fakeLoanRepo) DisburseLoanTx(loanID uuid.UUID) error { return nil }
func (f *fakeLoanRepo) GetLoanByID(loanID uuid.UUID) (*models.LoanApplication, error) {
	return f.loanByID, nil
}
func (f *fakeLoanRepo) CreateEMISchedules(schedules []models.EMISchedule) error {
	f.createdSchedules = schedules
	return nil
}
func (f *fakeLoanRepo) GetDueEMIs(today time.Time) ([]models.EMISchedule, error) { return nil, nil }
func (f *fakeLoanRepo) UpdateEMIStatus(emiID uuid.UUID, status string) error     { return nil }
func (f *fakeLoanRepo) GetLoansByUserID(userID uuid.UUID) ([]models.LoanApplication, error) {
	return nil, nil
}
func (f *fakeLoanRepo) GetEMIsByLoanID(loanID uuid.UUID) ([]models.EMISchedule, error) {
	return nil, nil
}
func (f *fakeLoanRepo) MarkEMIPaid(ctx context.Context, scheduleID string) error { return nil }
func (f *fakeLoanRepo) ApplyPenalty(ctx context.Context, loanID string) error    { return nil }

func TestProcessApplicationCalculatesEMI(t *testing.T) {
	repo := &fakeLoanRepo{}
	svc := NewLoanService(repo, nil)

	loan := &models.LoanApplication{
		UserID:          uuid.New(),
		PrincipalAmount: 100000,
		TenureMonths:    12,
	}

	if err := svc.ProcessApplication(loan); err != nil {
		t.Fatalf("ProcessApplication returned error: %v", err)
	}
	if loan.ApplicationStatus != "UNDER_REVIEW" {
		t.Fatalf("expected UNDER_REVIEW, got %s", loan.ApplicationStatus)
	}
	if loan.InterestRate != 14.0 {
		t.Fatalf("expected 14.0%% interest rate, got %v", loan.InterestRate)
	}
	// Standard 14% annual EMI on 100,000 for 12 months ≈ 8978.71
	if math.Abs(loan.EstimatedEMI-8978.71) > 0.05 {
		t.Fatalf("unexpected EstimatedEMI: got %.2f, want ~8978.71", loan.EstimatedEMI)
	}
}

func TestGenerateEMIScheduleCreatesAllInstallments(t *testing.T) {
	loanID := uuid.New()
	userID := uuid.New()
	repo := &fakeLoanRepo{
		loanByID: &models.LoanApplication{
			ID:              loanID,
			UserID:          userID,
			PrincipalAmount: 60000,
			TenureMonths:    6,
			InterestRate:    12.0,
		},
	}
	svc := NewLoanService(repo, nil)

	if err := svc.GenerateEMISchedule(context.Background(), loanID.String()); err != nil {
		t.Fatalf("GenerateEMISchedule failed: %v", err)
	}
	if len(repo.createdSchedules) != 6 {
		t.Fatalf("expected 6 EMI rows, got %d", len(repo.createdSchedules))
	}
	for i, s := range repo.createdSchedules {
		if s.InstallmentNo != i+1 || s.Status != "PENDING" || s.LoanID != loanID || s.UserID != userID {
			t.Fatalf("unexpected schedule row at %d: %+v", i, s)
		}
	}
}
