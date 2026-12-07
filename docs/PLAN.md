---
PLAN: "chore: avisos de reutilización de langc"
---

> Leer AGENTS.md en la raíz antes de cualquier cambio.
> Pendiente movido aquí al cerrar ARCHITECTURE_MASTER_PLAN (2026-12-07). **Espera una decisión del dueño:** `langc` pide
> componer con `fmt.Err` frases que hoy son errores constantes tipados (`const ErrX model.NotFound = "…"`), que no se pueden componer.
> Opciones: A) `langc` no avisa entre declaraciones de errores constantes tipados (frase entera, se traduce mejor); B) reescribir cada mensaje;
> C) volver a variables con `fmt.Err` (rompe el patrón de constantes).

Avisos de `langc sync .` (2026-12-07):
- Warning 'cannot modify a deducted line' and 'cannot modify supply use of a closed visit' share 'cannot modify' — extract it: fmt.Err("cannot modify", {a deducted line | supply use of a closed visit})
- 'doctor specialty' and 'doctor specialty snapshot' share 'doctor specialty' — already a key, reuse it: fmt.Err("doctor specialty", rest)
- 'supply use is not enabled' and 'supply use line not found' share 'supply use' — extract it: fmt.Err("supply use", {is not enabled | line not found})
- 'supply use line not found' and 'visit not found' share 'not found' — extract it: fmt.Err("not found", {supply use line | visit})
