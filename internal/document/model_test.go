package document

import "testing"

func TestDocumentStatusValidation(t *testing.T) {
	valid := []DocumentStatus{StatusDraft, StatusSent, StatusPartiallyPaid, StatusPaid, StatusCancelled}
	for _, status := range valid {
		if !isValidDocumentStatus(status) {
			t.Errorf("status %q should be valid", status)
		}
	}
	if string(StatusPartiallyPaid) != "partially_paid" {
		t.Errorf("unexpected partially paid value: %q", StatusPartiallyPaid)
	}
	if isValidDocumentStatus("unknown") {
		t.Error("unknown status should be rejected")
	}
}

func TestDocumentTypeValidation(t *testing.T) {
	for _, docType := range []DocumentType{TypeContract, TypeAccount, TypeAct, TypeInvoice} {
		if !isValidDocumentType(docType) {
			t.Errorf("type %q should be valid", docType)
		}
	}
	if isValidDocumentType("unknown") {
		t.Error("unknown type should be rejected")
	}
}
