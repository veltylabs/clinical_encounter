package clinical_encounter

import (
	"webtyp.com/crud"
)

// Delete es la regla de quitar un adjunto (✕): solo mientras la ficha sigue abierta; lo que quedó al cerrar la
// atención no se toca.
func (p *Attachment) Delete(a crud.CurrentUser, tx crud.Tx, m *Module) (crud.RuleAnswer, error) {
	if err := m.canChangeAttachments(a, p.MedicalHistoryId); err != nil {
		return crud.RuleAnswer{}, err
	}
	return crud.ApplyAndPublish(), nil
}
