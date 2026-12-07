package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/storage"
)

// Search es la regla de leer adjuntos: solo los de la ficha del filtro, nunca todos; un profesional, solo los de
// fichas de pacientes de su agenda de hoy.
func (p *Attachment) Search(a crud.CurrentUser, filter *Attachment, m *Module) ([]storage.Condition, error) {
	if filter.MedicalHistoryId == "" {
		return nil, ErrAttachmentNeedsVisit
	}
	if a.Use == model.SeesOwnRecords {
		visit, err := m.GetVisit(m.tenantID, filter.MedicalHistoryId)
		if err != nil {
			return nil, err
		}
		if ok, err := m.patientInMyAgendaToday(a.UserID, visit.PatientId); err != nil {
			return nil, err
		} else if !ok {
			return nil, ErrPatientNotInAgenda
		}
	}
	return []storage.Condition{storage.Eq(Attachment_.MedicalHistoryId, filter.MedicalHistoryId)}, nil
}
