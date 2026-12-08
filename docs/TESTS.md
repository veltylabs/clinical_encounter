| Prueba | Regla |
|---|---|
| [TestMount_MatchesDefinition](../tests/rules_test.go) | regla |
| [TestComplete_OnlyOwnProfessional](../tests/rules_test.go) | regla |
| [TestComplete_DeductsViaExternalCall](../tests/rules_test.go) | regla |
| [TestComplete_FailureStaysPending](../tests/rules_test.go) | regla |
| [TestMigrate_CreatesMedicalHistoryTable](../migrate/migrate_test.go) | regla |
| [TestMyAgenda](../tests/agenda_test.go) | regla |
| [TestView_ListPopulatesItems](../tests/conformance_test.go) | regla |
| [TestImportVisitKeepsDates](../tests/import_test.go) | regla |
| [TestImportVisitMissingReason](../tests/import_test.go) | regla |
| [TestImportVisitNoDate](../tests/import_test.go) | regla |
| [TestImportVisitNoEvent](../tests/import_test.go) | regla |
| [TestImportVisitNoSupplies](../tests/import_test.go) | regla |
| [TestImportVisitOtherPatient](../tests/import_test.go) | regla |
| [TestImportVisitTwice](../tests/import_test.go) | regla |
| [TestVisit_PatientWithoutRUT](../tests/import_test.go) | regla |
| [TestMedicalHistoryModel_HasRenderableWidgets](../tests/model_test.go) | regla |
| [TestNew_ConfigValidation](../tests/module_test.go) | regla |
| [TestListRecentPatients_DedupesByPatientMostRecentFirst](../tests/patients_test.go) | regla |
| [TestListRecentPatients_EmptyWhenNoVisits](../tests/patients_test.go) | regla |
| [TestListRecentPatients_RespectsLimit](../tests/patients_test.go) | regla |
| [TestSeedLoad](../tests/seed_test.go) | regla |
| [TestSeedLoadTwice](../tests/seed_test.go) | regla |
| [TestSeed_DemoHasOneCasePerStateReadableFromTheScreen](../tests/seed_test.go) | La demo trae un caso por estado (ficha con adjuntos, ficha sin adjuntos, sin fichas) y cada uno se lee por la misma operación y validación que la pantalla |
| [TestSentinelErrorTexts](../tests/sentinels_test.go) | regla |
| [TestStage3_SupplyRules](../tests/supply_test.go) | regla |
| [TestStage4_SupplyOperations](../tests/supply_test.go) | regla |
| [TestCreateVisit_DefaultsAttentionAtToNow](../tests/visit_test.go) | regla |
| [TestCreateVisit_HappyPath](../tests/visit_test.go) | regla |
| [TestCreateVisit_MissingArgs](../tests/visit_test.go) | regla |
| [TestCreateVisit_MissingRequiredArgs](../tests/visit_test.go) | regla |
| [TestCreateVisit_RetryCollision](../tests/visit_test.go) | regla |
| [TestCreateVisit_RetryIdempotency](../tests/visit_test.go) | regla |
| [TestGetVisit_NotFound](../tests/visit_test.go) | regla |
| [TestGetVisit_TenantIsolation](../tests/visit_test.go) | regla |
| [TestListVisitsByPatient](../tests/visit_test.go) | regla |
| [TestAgendaChange_NotifiesTheDoctor](../tests/agenda_test.go) | Cambio de agenda notifica al profesional |
| [TestAttendable](../tests/agenda_test.go) | Solo atenciones atendibles aparecen en agenda |
| [TestAttachment_AddedToAnOpenVisit](../tests/attachment_test.go) | Un PDF subido a una ficha abierta queda como adjunto de esa ficha, con tipo y tamaño leídos de los bytes |
| [TestAttachment_ClosedVisitRefusesIt](../tests/attachment_test.go) | Una ficha cerrada rechaza el adjunto con ErrVisitClosed |
| [TestAttachment_RefusedTypeIsNotStored](../tests/attachment_test.go) | Un archivo de tipo no permitido no se guarda |
| [TestAttachment_ListNeedsAVisit](../tests/attachment_test.go) | Listar adjuntos sin ficha responde ErrAttachmentNeedsVisit |
| [TestAttachment_RemovedWhileTheVisitIsOpen](../tests/attachment_test.go) | Mientras la ficha está abierta, la ✕ quita el adjunto |
| [TestAttachment_ClosedVisitKeepsIt](../tests/attachment_test.go) | Cerrada la atención, el adjunto queda y la ✕ responde ErrVisitClosed |
