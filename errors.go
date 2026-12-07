package clinical_encounter

import "webtyp.com/model"

const (
	ErrTenantRequired     model.Invalid  = "tenant_id is required"
	ErrQuantity           model.Invalid  = "quantity must be greater than zero"
	ErrSupplyNotFound     model.NotFound = "unknown supply line"
	ErrVisitClosed        model.Conflict = "the visit is closed and can no longer change"
	ErrSupplyUseOff       model.Invalid  = "recording supplies is turned off"
	ErrLineDeducted       model.Conflict = "this line was already deducted from stock"
	ErrLineNotPending     model.Conflict = "line is not pending deduction"
	ErrNotProfessional    model.Invalid  = "only the professional of the visit can complete it"
	ErrPatientNotInAgenda model.Invalid  = "patient is not on your agenda today"
	// ErrAttachmentNeedsVisit: un adjunto siempre pertenece a una ficha.
	ErrAttachmentNeedsVisit model.Invalid = "an attachment belongs to a medical history; choose one first"
)
