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
	textConfirmed = lang.Translate("Confirmed").String()
	textPending   = lang.Translate("Pending").String()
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
