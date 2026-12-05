//go:build !wasm

package stories

import (
	clinicalencounter "github.com/veltylabs/clinical_encounter"
	encounterui "github.com/veltylabs/clinical_encounter/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/targetdate"
	"webtyp.com/widget"
)

// NewEncounterPreFillsDoctorAndPatient: ficha nueva trae doctor y paciente puestos; al guardar aparece en la lista y
// al elegirla se llena el formulario.
var NewEncounterPreFillsDoctorAndPatient = apptest.Story[Given]{
	ID:   "H-ENCOUNTER-03",
	Says: "Ficha nueva trae doctor y paciente puestos; al guardar aparece en la lista y al elegirla se llena el formulario",
	Run: func(app *apptest.RunningApp, g Given) {
		admin := app.NewSession()
		g.SetUpAdmin(admin)
		today := setUpDoctorWithTodaySchedule(admin, g)

		g.AddPatient(admin, "11222333-9", "Camila Soto")
		g.BookSlot(admin, "Medicina general", "Consulta médica", "Dra. Ana Rojas", today, "09:00", "11222333-9", "Camila Soto", true)

		doc := app.NewSession()
		g.SignIn(doc, "12345678-5", "Dra. Ana Rojas")
		doc.OpenScreen(encounterui.ID)
		doc.Find(clsSsOption).WithText("Camila Soto").Click()

		doc.FindButton(crudToggle).Click()
		doc.FindButton(crudToggle).ExpectState(widget.Open)
		// El sistema prellenó doctor y paciente; el doctor solo escribe el motivo y diagnóstico.
		doc.FindField(clinicalencounter.MedicalHistory_.DoctorNameSnapshot).ExpectValue("Dra. Ana Rojas")
		doc.FindField(clinicalencounter.MedicalHistory_.PatientNameSnapshot).ExpectValue("Camila Soto")
		doc.FillField(clinicalencounter.MedicalHistory_.Reason, "Dolor de cabeza")
		doc.FillField(clinicalencounter.MedicalHistory_.Diagnostic, "Migraña leve")

		// Aparece en la lista; cerrar y volver a elegirla carga el formulario.
		row := doc.Find(targetdate.NameTargetDate.Class(targetdate.PartRow)).WithText("Dolor de cabeza")
		row.ExpectVisible()
		doc.FindButton(crudToggle).Click()
		row.Click()
		doc.FindField(clinicalencounter.MedicalHistory_.Diagnostic).ExpectValue("Migraña leve")
	},
}
