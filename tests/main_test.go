package tests

import (
	"os"
	"testing"

	"webtyp.com/crud"
	filesmem "webtyp.com/files/mem"
)

// TestMain le da a todo el paquete el almacén de archivos que la app pone con FILES_LOCATION: attachment es una
// entidad con archivo y crud no la monta sin él.
func TestMain(m *testing.M) {
	crud.SetDefaultFiles(filesmem.New())
	os.Exit(m.Run())
}
