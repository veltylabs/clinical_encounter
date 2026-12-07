package clinical_encounter

import "webtyp.com/crud"

// StoreMedicalHistory es el almacenamiento de medical_history.
// Ejemplo: store := m.StoreMedicalHistory()
func (m *Module) StoreMedicalHistory() crud.Store { return m.store }

// StoreEncounterSupply es el almacenamiento de encounter_supply.
// Ejemplo: store := m.StoreEncounterSupply()
func (m *Module) StoreEncounterSupply() crud.Store { return m.store }

// StoreAttachment es el almacenamiento de attachment (los datos de cada adjunto; los bytes van al almacén de archivos
// de la app).
// Ejemplo: store := m.StoreAttachment()
func (m *Module) StoreAttachment() crud.Store { return m.store }
