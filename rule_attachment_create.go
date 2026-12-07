package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/time"
)

// Create es la regla de agregar un adjunto: la ficha debe existir, seguir abierta y, para un profesional
// (SeesOwnRecords), ser de un paciente de su agenda de hoy, la misma regla que leer la ficha.
func (p *Attachment) Create(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if err := m.canChangeAttachments(a, p.MedicalHistoryId); err != nil {
		return crud.RuleAnswer{}, err
	}
	p.CreatedAt = time.NowNano()
	return crud.ApplyAndPublish(), nil
}

// canChangeAttachments dice si el usuario puede agregar o quitar adjuntos de la ficha visitID.
func (m *Module) canChangeAttachments(a crud.CurrentUser, visitID string) error {
	if visitID == "" {
		return ErrAttachmentNeedsVisit
	}
	visit, err := m.GetVisit(m.tenantID, visitID)
	if err != nil {
		return err
	}
	if visit.Status == StatusCompleted || visit.Status == StatusCancelled {
		return ErrVisitClosed
	}
	if a.Use == model.SeesOwnRecords {
		if ok, err := m.patientInMyAgendaToday(a.UserID, visit.PatientId); err != nil {
			return err
		} else if !ok {
			return ErrPatientNotInAgenda
		}
	}
	return nil
}
