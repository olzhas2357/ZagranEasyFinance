package payment

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

const installmentSelect = `
	SELECT pi.id, pi.client_id, c.name, pi.amount, pi.paid_amount, pi.due_date,
	       CASE WHEN pi.status IN ('planned','partial') AND pi.due_date < (NOW() AT TIME ZONE 'Asia/Almaty')::date THEN 'overdue' ELSE pi.status END,
	       pi.notes
	FROM payment_installments pi
	JOIN clients c ON c.id = pi.client_id AND c.user_id = pi.user_id`

func scanInstallments(rows pgx.Rows) ([]Installment, error) {
	result := make([]Installment, 0)
	for rows.Next() {
		var item Installment
		if err := rows.Scan(&item.ID, &item.ClientID, &item.ClientName, &item.Amount, &item.PaidAmount, &item.DueDate, &item.Status, &item.Notes); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) List(ctx context.Context, userID, clientID int) ([]Installment, error) {
	rows, err := r.db.Query(ctx, installmentSelect+` WHERE pi.user_id=$1 AND pi.client_id=$2 ORDER BY pi.due_date, pi.id`, userID, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanInstallments(rows)
}

func (r *Repository) ListPayments(ctx context.Context, userID, clientID int) ([]Payment, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, installment_id, amount, paid_at, receipt_file_name
		FROM client_payments
		WHERE user_id=$1 AND client_id=$2
		ORDER BY paid_at DESC, id DESC`, userID, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]Payment, 0)
	for rows.Next() {
		var item Payment
		if err := rows.Scan(&item.ID, &item.InstallmentID, &item.Amount, &item.PaidAt, &item.ReceiptName); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) Upcoming(ctx context.Context, userID, days int) ([]Installment, error) {
	rows, err := r.db.Query(ctx, installmentSelect+`
		WHERE pi.user_id=$1 AND pi.status IN ('planned','partial')
		  AND pi.due_date <= (NOW() AT TIME ZONE 'Asia/Almaty')::date + $2::int
		ORDER BY pi.due_date, pi.id`, userID, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanInstallments(rows)
}

func (r *Repository) Create(ctx context.Context, userID, clientID int, amount float64, dueDate time.Time, notes string) (*Installment, error) {
	var item Installment
	err := r.db.QueryRow(ctx, `
		INSERT INTO payment_installments (user_id, client_id, amount, due_date, notes)
		SELECT $1::int, $2::int, $3::numeric, $4::date, $5::text
		FROM clients c
		WHERE c.id=$2 AND c.user_id=$1
		  AND (COALESCE(c.contract_amount,0) <= 0 OR
		       COALESCE((SELECT SUM(amount) FROM payment_installments WHERE client_id=$2::int AND status <> 'cancelled'),0) + $3::numeric
		       <= GREATEST(COALESCE(c.contract_amount,0)-COALESCE(c.initial_deposit,0),0))
		RETURNING id, client_id, amount, paid_amount, due_date, status, notes`, userID, clientID, amount, dueDate, notes).
		Scan(&item.ID, &item.ClientID, &item.Amount, &item.PaidAmount, &item.DueDate, &item.Status, &item.Notes)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("клиент не найден или сумма графика превышает неоплаченный остаток договора")
	}
	if err != nil {
		return nil, err
	}
	_, _ = r.db.Exec(ctx, `UPDATE clients SET next_payment_date=(SELECT MIN(due_date) FROM payment_installments WHERE client_id=$1 AND status IN ('planned','partial')) WHERE id=$1 AND user_id=$2`, clientID, userID)
	return &item, nil
}

func (r *Repository) Delete(ctx context.Context, userID, id int) error {
	var clientID int
	err := r.db.QueryRow(ctx, `DELETE FROM payment_installments WHERE id=$1 AND user_id=$2 AND paid_amount=0 RETURNING client_id`, id, userID).Scan(&clientID)
	if err == pgx.ErrNoRows {
		return fmt.Errorf("транш не найден или по нему уже есть оплаты")
	}
	if err != nil {
		return err
	}
	_, _ = r.db.Exec(ctx, `UPDATE clients SET next_payment_date=(SELECT MIN(due_date) FROM payment_installments WHERE client_id=$1 AND status IN ('planned','partial')) WHERE id=$1 AND user_id=$2`, clientID, userID)
	return nil
}

func (r *Repository) RecordPayment(ctx context.Context, userID, installmentID int, amount float64, paidAt time.Time, receipt ReceiptData) (*Payment, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	var periodClosed bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(
		SELECT 1 FROM month_closures WHERE user_id=$1 AND month=TO_CHAR($2::date,'YYYY-MM') AND status='closed'
	)`, userID, paidAt).Scan(&periodClosed); err != nil {
		return nil, err
	}
	if periodClosed {
		return nil, fmt.Errorf("финансовый период закрыт: оплату нельзя добавить задним числом")
	}

	var clientID int
	var clientName string
	var total, alreadyPaid float64
	err = tx.QueryRow(ctx, `
		SELECT pi.client_id, c.name, pi.amount, pi.paid_amount
		FROM payment_installments pi JOIN clients c ON c.id=pi.client_id
		WHERE pi.id=$1 AND pi.user_id=$2 AND pi.status <> 'cancelled' FOR UPDATE`, installmentID, userID).
		Scan(&clientID, &clientName, &total, &alreadyPaid)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("installment not found")
	}
	if err != nil {
		return nil, err
	}
	if amount > total-alreadyPaid+0.001 {
		return nil, fmt.Errorf("сумма оплаты превышает остаток транша")
	}

	var transactionID int
	err = tx.QueryRow(ctx, `
		INSERT INTO transactions (user_id, amount, type, category, description, date, source, client_id)
		VALUES ($1,$2,'income','Получено от клиентов',$3,$4,'manual',$5) RETURNING id`,
		userID, amount, "Оплата транша от клиента "+clientName, paidAt, clientID).Scan(&transactionID)
	if err != nil {
		return nil, err
	}

	var payment Payment
	err = tx.QueryRow(ctx, `
		INSERT INTO client_payments (user_id,client_id,installment_id,transaction_id,amount,paid_at,receipt_file_name,receipt_file_path,receipt_file_size,receipt_mime_type)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id, installment_id, amount, paid_at, receipt_file_name`, userID, clientID, installmentID, transactionID, amount, paidAt,
		receipt.FileName, receipt.FilePath, receipt.FileSize, receipt.MimeType).
		Scan(&payment.ID, &payment.InstallmentID, &payment.Amount, &payment.PaidAt, &payment.ReceiptName)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO manager_notifications (user_id,manager_id,client_id,payment_id,kind,event_key,amount,occurred_at)
		SELECT $1::int,c.responsible_manager_id,$2::int,$3::int,'installment_payment',concat('payment:', $3::int),$4::numeric,$5::date
		FROM clients c WHERE c.id=$2 AND c.user_id=$1 AND c.responsible_manager_id IS NOT NULL
		ON CONFLICT (manager_id,client_id,kind,event_key) DO NOTHING`, userID, clientID, payment.ID, amount, paidAt)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(ctx, `UPDATE payment_installments SET paid_amount=paid_amount+$1,
		status=CASE WHEN paid_amount+$1 >= amount THEN 'paid' ELSE 'partial' END, updated_at=NOW() WHERE id=$2`, amount, installmentID)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `UPDATE clients SET next_payment_date=(SELECT MIN(due_date) FROM payment_installments WHERE client_id=$1 AND status IN ('planned','partial')) WHERE id=$1 AND user_id=$2`, clientID, userID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &payment, nil
}

func (r *Repository) Receipt(ctx context.Context, userID, paymentID int) (*ReceiptData, error) {
	var receipt ReceiptData
	err := r.db.QueryRow(ctx, `SELECT receipt_file_name,receipt_file_path,receipt_file_size,receipt_mime_type FROM client_payments WHERE id=$1 AND user_id=$2`, paymentID, userID).
		Scan(&receipt.FileName, &receipt.FilePath, &receipt.FileSize, &receipt.MimeType)
	if err != nil {
		return nil, err
	}
	return &receipt, nil
}
