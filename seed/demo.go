package seed

import (
	_ "embed"

	clinicalencounter "github.com/veltylabs/clinical_encounter"
	"github.com/veltylabs/clinical_encounter/migrate"
	"github.com/veltylabs/clinical_encounter/ui"
	"webtyp.com/crud"
	"webtyp.com/ddl"
	"webtyp.com/events/inprocess"
	"webtyp.com/model"
	"webtyp.com/orm"
	"webtyp.com/router"
	"webtyp.com/storage/mem"
	"webtyp.com/time"
	"webtyp.com/unixid"
	"webtyp.com/view"
)

const (
	demoTenantID = "demo"
	demoUser     = "demo-user-ana"
	demoDoctorID = "doc1"
	demoService  = "svc1"
)

// La agenda de hoy de la demo trae un caso por cada estado que recorren las historias (H-ENCOUNTER-01, 02, 07, 08):
//
//	Juan Pérez   confirmada  ficha con adjuntos (una foto y un PDF)
//	María López  pendiente   se ve y no se elige: dice que se confirma en recepción
//	Pedro Soto   confirmada  ficha sin adjuntos
//	Ana Díaz     confirmada  sin fichas: la lista dice cómo crear la primera
type demoPatient struct {
	id, reservation, name, document, birthdate, status string
	minutesFromNow                                     int64
}

var demoPatients = []demoPatient{
	{"pat1", "res1", "Juan Pérez", "12.345.678-9", "1958-04-02", clinicalencounter.ReservationConfirmed, 0},
	{"pat2", "res2", "María López", "9.876.543-2", "1980-09-15", clinicalencounter.ReservationPending, 30},
	{"pat3", "res3", "Pedro Soto", "15.432.198-7", "1972-01-20", clinicalencounter.ReservationConfirmed, 60},
	{"pat4", "res4", "Ana Díaz", "20.111.222-3", "1995-06-30", clinicalencounter.ReservationConfirmed, 90},
}

//go:embed demo_foto.png
var demoPhoto []byte

//go:embed demo_informe.pdf
var demoReport []byte

type fakeDoctorReader struct{}

func (fakeDoctorReader) StaffByUser(tenantID, userID string) (string, string, string, bool, error) {
	return demoDoctorID, "Dra. Soto", "Pediatría", true, nil
}

func (fakeDoctorReader) UserByStaff(tenantID, staffID string) (string, bool, error) {
	return demoUser, true, nil
}

type fakeAgendaReader struct{}

func (fakeAgendaReader) ActiveByStaff(tenantID, staffID string, from, to time.Unix) ([]string, []string, []string, []time.Unix, []string, error) {
	now := time.NowUnix()
	var reservations, patients, services, statuses []string
	var at []time.Unix
	for _, p := range demoPatients {
		reservations = append(reservations, p.reservation)
		patients = append(patients, p.id)
		services = append(services, demoService)
		at = append(at, now+time.Unix(p.minutesFromNow*60))
		statuses = append(statuses, p.status)
	}
	return reservations, patients, services, at, statuses, nil
}

func (fakeAgendaReader) WatchStaffAgenda(func(string)) {}

type fakePatientReader struct{}

func (fakePatientReader) GetPatient(tenantID, patientID string) (string, string, string, string, bool, error) {
	for _, p := range demoPatients {
		if p.id == patientID {
			return p.name, p.document, "", "", true, nil
		}
	}
	return "", "", "", "", false, nil
}

func (fakePatientReader) PatientBirthdate(tenantID, patientID string) (string, bool, error) {
	for _, p := range demoPatients {
		if p.id == patientID {
			return p.birthdate, true, nil
		}
	}
	return "", false, nil
}

// Demo crea una demostración ejecutable del módulo clinical_encounter sobre una base en memoria con datos semilla.
// Los adjuntos se suben por la misma operación que usa la pantalla, así que necesita el almacén de archivos que
// layout/app fija antes de llamarla.
//
// Ejemplo: demo, err := seed.Demo()
func Demo() (view.Demo, error) {
	ids, err := unixid.NewUnixID()
	if err != nil {
		return view.Demo{}, err
	}
	db := orm.New(mem.New())
	zone, err := time.LoadZone("America/Santiago")
	if err != nil {
		return view.Demo{}, err
	}
	mod, err := clinicalencounter.New(db, clinicalencounter.Deps{
		Publisher: &inprocess.Broker{},
		IDs:       ids,
		TenantID:  demoTenantID,
		Zone:      zone,
		Doctors:   fakeDoctorReader{},
		Agenda:    fakeAgendaReader{},
		Patients:  fakePatientReader{},
	})
	if err != nil {
		return view.Demo{}, err
	}
	data, err := Load(mod, demoTenantID) // fichas de Juan (visit1) y María (visit2)
	if err != nil {
		return view.Demo{}, err
	}
	pedro := demoPatients[2]
	if _, err := mod.CreateVisit(clinicalencounter.CreateVisitArgs{
		TenantId: demoTenantID, Id: "visit3", PatientId: pedro.id, PatientNameSnapshot: pedro.name,
		PatientRutSnapshot: pedro.document, DoctorId: demoDoctorID, DoctorNameSnapshot: "Dra. Soto",
		DoctorSpecialtySnapshot: "Pediatría", AttentionAt: int64(data.Visits[0].AttentionAt), Reason: "Control", Diagnostic: "Sin hallazgos",
	}); err != nil {
		return view.Demo{}, err
	}
	if err := attach(mod, data.Visits[0].Id, demoPhoto, demoReport); err != nil {
		return view.Demo{}, err
	}
	return view.Demo{
		Label:      ui.Label,
		Timezone:   "America/Santiago",
		ActingAs:   demoUser,
		Modules:    []crud.Module{mod},
		Migrations: []ddl.Step{{Name: clinicalencounter.Definition.Name, Run: migrate.Migrate}},
		Screens: func(d view.BrowserDeps) []view.Screen {
			return ui.Screens(d)
		},
	}, nil
}

// attach sube cada archivo como un adjunto de la ficha visitID, por la operación de la pantalla «Adjuntos».
func attach(mod *clinicalencounter.Module, visitID string, files ...[]byte) error {
	sender := crud.LoopbackActingAs(nil, demoUser, mod).(router.FileSender)
	op := router.Operation{Module: clinicalencounter.ModelName, Entity: clinicalencounter.AttachmentModel.Name, Action: model.Create}
	for _, f := range files {
		var sendErr error
		row := &clinicalencounter.Attachment{MedicalHistoryId: visitID}
		sender.SendFile(op, row, f, row, func(err error) { sendErr = err })
		if sendErr != nil {
			return sendErr
		}
	}
	return nil
}
