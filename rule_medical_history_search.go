package clinical_encounter

import (
	"webtyp.com/crud"
	"webtyp.com/model"
	"webtyp.com/storage"
	"webtyp.com/time"
)

const modelSeesOwn = model.SeesOwnRecords

// Search es la regla de negocio de leer medical_history: solo las fichas del paciente del filtro. Sin paciente no hay
// fichas: la lista se alcanza eligiendo un paciente, nunca trae todas (hay decenas de miles). Con SeesOwnRecords
// (profesional), solo puede leer fichas de pacientes que están en su agenda de hoy.
func (p *MedicalHistory) Search(a crud.CurrentUser, filter *MedicalHistory, m *Module) ([]storage.Condition, error) {
	if a.Use == model.SeesOwnRecords && filter.PatientId != "" {
		ok, err := m.patientInMyAgendaToday(a.UserID, filter.PatientId)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrPatientNotInAgenda
		}
	}
	return []storage.Condition{storage.Eq(MedicalHistory_.PatientId, filter.PatientId)}, nil
}

// patientInMyAgendaToday indica si patientID tiene una reserva hoy en la agenda del profesional de userID.
func (m *Module) patientInMyAgendaToday(userID, patientID string) (bool, error) {
	if userID == "" || patientID == "" {
		return false, nil
	}
	date := ""
	if m.zone.Name() != "" {
		date = m.zone.Date(time.NowUnix())
	}
	agenda, err := m.MyAgenda(MyAgendaArgs{TenantId: m.tenantID, UserId: userID, Date: date})
	if err != nil {
		return false, err
	}
	for _, e := range agenda.Entries {
		if e.PatientId == patientID {
			return true, nil
		}
	}
	return false, nil
}
