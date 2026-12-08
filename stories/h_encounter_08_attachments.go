//go:build !wasm

package stories

import (
	clinicalencounter "github.com/veltylabs/clinical_encounter"
	encounterui "github.com/veltylabs/clinical_encounter/ui"
	"webtyp.com/apptest"
	"webtyp.com/components/thumbstrip"
	"webtyp.com/widget"
)

// AttachmentsShowAsTilesAndCrossRemoves: en una ficha nueva, «Adjuntos» espera a que la ficha exista; ya guardada,
// cada archivo elegido es una miniatura (la foto se ve, el PDF muestra su tipo) y su ✕ lo quita (FICHA D7, D12).
var AttachmentsShowAsTilesAndCrossRemoves = apptest.Story[Given]{
	ID:   "H-ENCOUNTER-08",
	Says: "Los adjuntos de una ficha se ven como miniaturas: la foto se ve, el PDF muestra su tipo y la ✕ lo quita",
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

		// Ficha nueva: los adjuntos esperan a que la ficha se guarde.
		doc.FindButton(crudToggle).Click()
		doc.FindButton(crudToggle).ExpectState(widget.Open)
		doc.ExpectPageText(textSaveRecordFirst)

		// Al escribir el motivo la ficha se guarda; desde ahí cada archivo elegido es un adjunto.
		doc.FillField(clinicalencounter.MedicalHistory_.Reason, "Panendoscopía")
		tiles := doc.Find(thumbstrip.NameThumbStrip.Class(thumbstrip.PartTile))
		doc.ChooseFile(clinicalencounter.Attachment_.File, "foto.png", samplePhoto)
		tiles.ExpectCount(1)
		tiles.Child(thumbstrip.NameThumbStrip.Class(thumbstrip.PartImage)).ExpectVisible()

		doc.ChooseFile(clinicalencounter.Attachment_.File, "informe.pdf", sampleReport)
		tiles.ExpectCount(2)
		pdf := doc.Find(thumbstrip.NameThumbStrip.Class(thumbstrip.PartName))
		pdf.ExpectCount(1)

		// La ✕ del PDF lo quita: queda solo la foto. La miniatura de un archivo que no es foto dice su tipo («PDF»).
		tiles.WithText("PDF").Child(thumbstrip.NameThumbStrip.Class(thumbstrip.PartRemove)).Click()
		tiles.ExpectCount(1)
		pdf.ExpectCount(0)
	},
}
