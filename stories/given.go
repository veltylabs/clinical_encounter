//go:build !wasm

// Package stories trae las historias de usuario de la ficha clínica y la agenda del día del doctor
// (H-ENCOUNTER-01..05). Corre con webtyp.com/apptest contra la app real.
package stories

import (
	"time"

	"webtyp.com/apptest"
	"webtyp.com/components/selectsearch"
	"webtyp.com/lang"
)

const crudToggle = "cv-crudtoggle"

var (
	textConfirmed          = lang.Translate("Confirmed").String()
	textPending            = lang.Translate("Pending").String()
	textConfirmAtReception = lang.Translate("confirm it at reception to attend").String()
	textNoRecords          = lang.Translate("Choose a patient from today's agenda; if they have no records yet, press + to create the first one").String()
	textSaveRecordFirst    = lang.Translate("Save the record first").String()
)

// samplePhoto es una foto PNG mínima (1×1) y sampleReport un PDF mínimo: lo que el doctor elige en «Adjuntos».
var (
	samplePhoto = []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 2, 0, 0, 0, 144, 119, 83,
		222, 0, 0, 0, 12, 73, 68, 65, 84, 120, 156, 99, 248, 207, 192, 0, 0, 3, 1, 1, 0, 201, 254, 146, 239, 0, 0, 0, 0, 73, 69, 78, 68, 174, 66, 96, 130}
	sampleReport = []byte("%PDF-1.4\n1 0 obj<</Type/Catalog>>endobj\ntrailer<</Root 1 0 R>>\n%%EOF\n")
)

// Given es lo que las historias de clinical_encounter necesitan de otros dominios, armado por la app.
type Given struct {
	SetUpAdmin             func(ses *apptest.Session)
	OpenDay                func(admin *apptest.Session, day int, opens, closes string)
	AddSpecialty           func(admin *apptest.Session, prefix, name string)
	AddService             func(admin *apptest.Session, sku, name, price string)
	AddProfessionalWithPC  func(admin *apptest.Session, rut, name, specialty string)
	GiveRole               func(admin *apptest.Session, personName, roleName string)
	EnableForStaff         func(admin *apptest.Session, durationMin string)
	EnableStaffDay         func(admin *apptest.Session, weekday int)
	AddPatient             func(admin *apptest.Session, rut, name string)
	BookSlot               func(admin *apptest.Session, specialty, service, professional, dateYYYYMMDD, hourHHMM, patientRut, patientName string, confirm bool)
	SignIn                 func(ses *apptest.Session, rut, personName string)
	PractitionerRole       string
	Timezone               string
	MedicalHistoryEndpoint string
}

// All son las historias de usuario de la atención clínica.
var All = apptest.Stories[Given]{
	AgendaShowsTodayWithStatusAndBlocksPending,
	AgendaOpensOnEntryAndListsEncounters,
	NewEncounterPreFillsDoctorAndPatient,
	LiveAgendaUpdatesWithoutReload,
	PrivacyBlocksPatientNotInAgenda,
	PatientWithoutRecordsSaysHowToStart,
	AttachmentsShowAsTilesAndCrossRemoves,
}

func todayInZone(tz string) (dateYYYYMMDD string, weekday int) {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	return now.Format("2006-01-02"), int(now.Weekday())
}

// setUpDoctorWithTodaySchedule prepara la clínica con una doctora (con rol Profesional, PC y horario hoy) lista para
// recibir reservas hoy.
func setUpDoctorWithTodaySchedule(admin *apptest.Session, g Given) (todayDate string) {
	todayDate, todayWD := todayInZone(g.Timezone)
	g.OpenDay(admin, todayWD, "08:00", "20:00")
	if todayWD != int(time.Monday) {
		// GiveRoomWithThisPC asigna el turno del lunes para vincular el PC de la doctora.
		g.OpenDay(admin, int(time.Monday), "08:00", "20:00")
	}
	g.AddSpecialty(admin, "md", "Medicina general")
	g.AddService(admin, "MD001", "Consulta médica", "25000")
	g.AddProfessionalWithPC(admin, "12345678-5", "Dra. Ana Rojas", "Medicina general")
	g.GiveRole(admin, "Dra. Ana Rojas", g.PractitionerRole)
	g.EnableForStaff(admin, "30")
	g.EnableStaffDay(admin, todayWD)
	return todayDate
}

var clsSsOption = selectsearch.ClsSsOption
