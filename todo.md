# PharmaFlow: pipeline de farmacovigilancia con Temporal + Go

Proyecto de aprendizaje inspirado en el dominio de Graph Safety (intake → procesamiento → reporte).
Todo es **mock**: no se usan datos reales ni se llama a ningún servicio de Graph AI.
Las referencias al dominio (plazos de 7/15 días, E2B(R3), Gateway con ACK) son conceptos generales de farmacovigilancia.

**Cómo usar este archivo**
- Marca `[x]` al terminar cada punto. No pases de fase hasta que sus tests estén en verde.
- Cada fase tiene: 🎯 objetivo, 📚 qué aprendes, ✅ tareas, 🧪 tests y 🏁 criterio de salida.
- Cada tarea que no entiendas, escríbela primero en `notas.md` con tus palabras (aprender > copiar).

**Referencias clave**
- Curso: https://learn.temporal.io/courses/temporal_101/go/ (y 102, errstrat, versioning)
- Samples: https://github.com/temporalio/samples-go (`helloworld`, `humanintheloop`, `saga`, `timer`, `child-workflow`)
- Approval: https://docs.temporal.io/design-patterns/approval
- Updatable timer: https://docs.temporal.io/design-patterns/updatable-timer
- Testing Go: https://docs.temporal.io/develop/go/testing-suite

**Arquitectura objetivo**

```
cmd/
  worker/main.go        # registra workflows y activities
  starter/main.go       # inicia un caso desde un JSON
  api/main.go           # (fase 11) HTTP para iniciar/consultar/señalar
internal/
  domain/               # ICSR, severidad, plazos, validación (Go puro, sin Temporal)
  activities/           # clasificar, generar E2B, enviar a gateway, notificar
  workflows/            # CaseWorkflow, IntakeBatchWorkflow, etc.
  mocks/                # LLM falso, gateway falso (con fallos configurables)
testdata/               # casos JSON de ejemplo, XML esperados
```

**Flujo de un caso**

```
Intake → Validar → Clasificar (LLM mock) → [Revisión humana: Signal | timeout]
       → Generar E2B(R3) XML → Enviar a Gateway → Esperar ACK → Cerrado
       ↳ si falla el envío: compensar (marcar caso "pendiente reenvío")
       ↳ si vence el plazo (7 d graves / 15 d resto): escalar
```

---

## Fase 0: Entorno y esqueleto

🎯 Tener Go y Temporal corriendo y un repo que compile.
📚 Módulos de Go, CLI de Temporal, Web UI.

- [ ] Instalar Go (>= 1.22) y verificar `go version`
- [ ] Instalar el CLI de Temporal y verificar `temporal --version`
- [ ] Levantar el servidor de desarrollo: `temporal server start-dev` y abrir la UI (http://localhost:8233)
- [ ] `go mod init github.com/<tu-usuario>/pharmaflow`
- [ ] Instalar dependencias: `go.temporal.io/sdk` y `github.com/stretchr/testify`
- [ ] Crear la estructura de carpetas de arriba (vacía, con `.gitkeep`)
- [ ] Crear `Makefile` con: `make dev` (servidor), `make worker`, `make test`, `make lint`
- [ ] `git init`, `.gitignore` (binarios, `.env`) y primer commit
- [ ] Crear `notas.md` (diario de aprendizaje)

🧪 Tests
- [ ] `go build ./...` y `go test ./...` corren sin errores (aunque no haya tests)

🏁 Salida: la UI de Temporal abre y `make test` pasa.

---

## Fase 1: Hello Workflow (primer contacto)

🎯 Ejecutar tu primer workflow + activity de punta a punta.
📚 Workflow vs Activity, Worker, Task Queue, Client, historial de eventos.

- [ ] Definir la constante `TaskQueue = "pharmaflow"` en un paquete compartido
- [ ] Activity `Saludar(ctx, nombre string) (string, error)`
- [ ] Workflow `HolaWorkflow(ctx, nombre string) (string, error)` que llama a la activity con `ActivityOptions{StartToCloseTimeout: ...}`
- [ ] `cmd/worker/main.go`: crear client, worker, registrar workflow y activity, `worker.Run`
- [ ] `cmd/starter/main.go`: iniciar el workflow con un `WorkflowID` fijo y leer el resultado
- [ ] Ejecutar y abrir el workflow en la UI: leer el **Event History** y anotar en `notas.md` qué eventos ves y por qué
- [ ] Experimento: apagar el worker a mitad de ejecución (sleep en la activity) y reiniciarlo. ¿Qué pasa? Anótalo
- [ ] Experimento: iniciar dos veces con el mismo `WorkflowID`. ¿Qué pasa? (`WorkflowIDReusePolicy`)

🧪 Tests
- [ ] Test del workflow con `testsuite.WorkflowTestSuite` y activity mockeada (`env.OnActivity(...)`)
- [ ] Test de la activity sola con `TestActivityEnvironment`

🏁 Salida: puedes explicar con tus palabras qué hace cada pieza y por qué el workflow sobrevive a un reinicio del worker.

---

## Fase 2: Dominio en Go puro (sin Temporal)

🎯 Modelar el caso (ICSR) y sus reglas de negocio con tests rápidos.
📚 Structs, errores tipados, tests en tabla. La lógica de negocio va FUERA de los workflows.

**El negocio en una línea:** un *ICSR* es el reporte de UN paciente con una sospecha de reacción adversa a un medicamento. Un caso solo es **válido** si tiene los **4 datos mínimos**: notificante, paciente, medicamento sospechoso y reacción adversa. Si falta uno, es incompleto y hay que pedir más información. El **día cero** (fecha de recepción) es cuando llega el caso con esos 4 datos, y de ahí corre el plazo para reportarlo.

- **Notificante (reporter):** quien AVISA del caso (médico, farmacéutico, paciente, familiar, autor de un artículo). No es el paciente (aunque puede serlo) y no es la `Fuente`: la fuente es el canal por el que llegó (email, formulario, literatura). Se guarda su identificación, porque hay que poder volver a contactarlo.
- **Paciente:** se identifica por edad, sexo o iniciales; **no se guarda el nombre completo**.
- **Grave:** la reacción causó muerte, riesgo de muerte, hospitalización, discapacidad, anomalía congénita u otro evento médicamente importante.

> Nota: los nombres del modelo pueden ir en inglés (`Case`, `Reporter`, `Severity`...) o en español. Elige uno y sé consistente. Abajo uso español.

- [x] `domain.Caso` con: `ID`, `Fuente` (email, formulario, literatura), `Notificante` (nombre/contacto y calificación: médico, paciente, farmacéutico...), `Paciente` (edad, sexo, iniciales; **sin nombre completo**), `Medicamento`, `Reaccion`, `FechaRecepcion`, `Severidad`, `Estado`
- [x] Usar los tipos propios en los campos (`Severidad Severidad`, `Estado Estado`), no `string`
- [x] `domain.Severidad` (enum con constantes string): `Grave`, `NoGrave`, `Desconocida`
- [x] `domain.Estado` (enum con constantes string): `Recibido`, `Validado`, `Clasificado`, `EnRevision`, `Aprobado`, `Rechazado`, `Enviado`, `Confirmado`, `Escalado`, `Fallido`
- [x] Un método `Valida()` por enum (Go no impide `Severidad("volando")`)
- [x] `Caso.Validar() error` con errores tipados: `ErrFaltaNotificante`, `ErrFaltaPaciente`, `ErrFaltaMedicamento`, `ErrFaltaReaccion` (los 4 datos mínimos), más `ErrEdadInvalida`, etc.
- [x] `Caso.PlazoRegulatorio() time.Duration`: **valores de PRÁCTICA, no la regla real**: 7 días si `Grave`, 15 si `NoGrave`. (En la realidad los graves suelen ser 15 días calendario y los no graves plazos más largos, p. ej. 90 en la UE; los 7 días aplican a casos mortales o de riesgo de muerte en ensayos clínicos. Varía por país.)
- [x] `Caso.FechaLimite(inicio time.Time) time.Time` (el inicio es el día cero)
- [x] Máquina de estados: `Estado.PuedePasarA(otro) bool` (transiciones válidas, p. ej. con un `map[Estado][]Estado`)
- [x] 5 casos JSON en `testdata/` (grave, no grave, incompleto, edad inválida, duplicado)

🧪 Tests (tabla, con las 4 categorías; cada nombre explica la regla de negocio)
- [x] Positivo: caso con los 4 datos mínimos valida; grave → 7 días; no grave → 15 días (valores de práctica)
- [x] Negativo: **falta el notificante → no es un caso válido**; falta el paciente; falta el medicamento; falta la reacción; edad negativa; ~~fuente desconocida~~ (queda fuera: `Source` es un string libre, no un enum; solo se valida que no esté vacío)
- [x] Frontera: edad 0 y 120 válidas, 121 inválida; fecha de recepción = ahora; plazo cruzando fin de mes
- [x] Destructivo: JSON malformado, campos nulos, strings gigantes, `Severidad("volando")` y `Estado("volando")` inválidos, transiciones de estado ilegales (`Enviado → Recibido`)
- [x] `go test -cover ./internal/domain/...` >= 90%

🏁 Salida: el dominio funciona sin importar el SDK de Temporal.

---

## Fase 3: Activities y política de reintentos

🎯 Activities que fallan de forma realista y se recuperan solas.
📚 `RetryPolicy`, errores reintentables vs no reintentables, timeouts, heartbeats, idempotencia.

- [ ] `mocks.LLM`: interfaz `Clasificador` con implementación falsa que devuelve severidad por palabras clave
- [ ] Modo "flaky": falla las primeras N llamadas (configurable por env o struct) y luego responde
- [ ] Modo "lento": tarda más que el timeout
- [ ] Activity `ClasificarCaso(ctx, caso) (Severidad, error)` con inyección del clasificador (struct con dependencias, no globales)
- [ ] Activity `ValidarCaso`: devuelve `temporal.NewNonRetryableApplicationError` si el caso es inválido
- [ ] Configurar `RetryPolicy`: `InitialInterval`, `BackoffCoefficient`, `MaximumInterval`, `MaximumAttempts`, `NonRetryableErrorTypes`
- [ ] Configurar `StartToCloseTimeout` y `ScheduleToCloseTimeout` con valores justificados (anotar el porqué)
- [ ] Heartbeat en una activity larga (p. ej. "procesar adjunto grande") y `HeartbeatTimeout`
- [ ] Observar en la UI los intentos y el backoff de la activity flaky

🧪 Tests
- [ ] Positivo: clasificación grave y no grave
- [ ] Negativo: caso inválido NO se reintenta (verificar 1 intento)
- [ ] Frontera: falla exactamente `MaximumAttempts - 1` veces y aún tiene éxito; falla `MaximumAttempts` veces y el workflow falla
- [ ] Destructivo: timeout de activity, panic dentro de la activity, contexto cancelado
- [ ] La activity es **idempotente**: llamarla dos veces con el mismo caso da el mismo resultado

🏁 Salida: sabes explicar la diferencia entre `StartToClose`, `ScheduleToClose` y `ScheduleToStart`.

---

## Fase 4: Workflow del caso (pipeline lineal)

🎯 `CaseWorkflow` que orquesta Validar → Clasificar → Procesar.
📚 Determinismo, `workflow.Now`, `workflow.GetLogger`, errores de workflow, estado en el workflow.

- [ ] `CaseWorkflow(ctx, caso) (Resultado, error)` secuencial
- [ ] Estado del caso actualizado en cada paso (usa la máquina de estados del dominio)
- [ ] Logging con `workflow.GetLogger(ctx)` (nunca `log` ni `fmt` directo)
- [ ] `WorkflowID` determinista: `caso-<ID>` (evita duplicados)
- [ ] `WorkflowExecutionTimeout` razonable
- [ ] **Experimento de determinismo**: mete `time.Now()` o `rand` dentro del workflow, reinicia el worker y observa el error de non-determinism. Anótalo en `notas.md` y luego corrígelo
- [ ] Activity `GuardarEstado` que simula persistir en una BD (map en memoria con mutex)

🧪 Tests
- [ ] Positivo: caso completo recorre todos los estados en orden
- [ ] Negativo: caso inválido termina rápido con error no reintentable y estado `Fallido`
- [ ] Frontera: caso con campos opcionales vacíos; severidad `Desconocida`
- [ ] Destructivo: una activity intermedia falla permanentemente; el workflow reporta el paso que falló
- [ ] Verificar con `env.AssertExpectations(t)` que las activities se llamaron el número de veces esperado

🏁 Salida: puedes listar 5 cosas prohibidas dentro de un workflow y su alternativa en Temporal.

---

## Fase 5: Revisión humana (Signals, Queries, Updates)

🎯 El workflow espera la decisión de una persona durante horas o días.
📚 Signals, Queries, Updates, `workflow.GetSignalChannel`, `Selector`, `AwaitWithTimeout`.

- [ ] Definir señal `RevisionMedica` con `{Aprobado bool, Revisor string, Comentario string}`
- [ ] El workflow se bloquea hasta recibir la señal (patrón Approval)
- [ ] Query `EstadoCaso` que devuelve estado actual y paso en curso (sin modificar nada)
- [ ] Signal `CancelarCaso` para abortar el flujo
- [ ] Si `Aprobado = false`, el caso pasa a `Rechazado` y termina
- [ ] (Opcional) Reemplazar la Signal de revisión por un **Update** con validador (rechaza revisores vacíos)
- [ ] `cmd/starter` extendido con subcomandos: `iniciar`, `aprobar`, `rechazar`, `consultar`
- [ ] Probar desde la CLI: `temporal workflow signal` y `temporal workflow query`

🧪 Tests
- [ ] Positivo: señal de aprobación continúa el flujo (`env.RegisterDelayedCallback` para enviar la señal)
- [ ] Negativo: señal de rechazo termina en `Rechazado`
- [ ] Frontera: señal llega **antes** de que el workflow llegue al punto de espera; llega justo en el último instante
- [ ] Destructivo: señal duplicada; señal con payload vacío; señal tras cancelación; query en un workflow ya cerrado
- [ ] La Query no altera el historial del workflow

🏁 Salida: entiendes por qué una Signal puede llegar en cualquier momento y cómo el workflow la maneja sin perderla.

---

## Fase 6: Timers y plazos regulatorios

🎯 Si nadie revisa a tiempo, el sistema escala solo.
📚 `workflow.NewTimer`, `workflow.Sleep`, `Selector`, cancelación de timers, time-skipping en tests.

- [ ] Calcular la fecha límite con `Caso.FechaLimite` usando `workflow.Now(ctx)`
- [ ] Competir Timer vs Signal de revisión con un `Selector` (o `AwaitWithTimeout`)
- [ ] Recordatorios intermedios: al 50% y al 90% del plazo se llama a la activity `NotificarRevisor`
- [ ] Al vencer el plazo: estado `Escalado` + activity `NotificarSupervisor`
- [ ] Cancelar los timers pendientes cuando llega la señal (sin timers huérfanos)
- [ ] Permitir **extender el plazo** con una Signal `ExtenderPlazo` (patrón updatable timer)
- [ ] Configurar plazos cortos por env var para probar a mano (segundos en vez de días)

🧪 Tests (usa el salto de tiempo del entorno de pruebas)
- [ ] Positivo: revisión a tiempo; no hay escalamiento
- [ ] Negativo: nadie revisa; escala exactamente al cumplirse 7 días (grave) o 15 (no grave)
- [ ] Frontera: la señal llega 1 segundo antes / 1 segundo después del plazo
- [ ] Frontera: se extiende el plazo justo antes de vencer; se extiende dos veces
- [ ] Destructivo: señal de revisión + vencimiento casi simultáneos; cancelar el caso con timers pendientes
- [ ] Verificar que los recordatorios al 50% y 90% se disparan una sola vez

🏁 Salida: un test que simula 7 días corre en milisegundos y tú sabes por qué.

---

## Fase 7: Reporte regulatorio (E2B + Gateway + ACK)

🎯 Generar el XML y enviarlo a un gateway que falla y confirma de forma asíncrona.
📚 Activities con efectos externos, idempotencia real, esperar un callback, `ActivityID` como llave de idempotencia.

- [ ] Activity `GenerarE2B(ctx, caso) ([]byte, error)`: XML **simplificado** (`encoding/xml`), no es el estándar real completo
- [ ] Tests con "golden files" en `testdata/` para el XML esperado
- [ ] `mocks.Gateway`: servidor `httptest` o struct con modos configurables: OK, 500 intermitente, timeout, rechazo definitivo (400), ACK tardío
- [ ] Activity `EnviarAGateway(ctx, xml, idempotencyKey) (SubmissionID, error)`
  - [ ] Usa `workflow.GetInfo`/`activity.GetInfo` para derivar una llave de idempotencia estable
  - [ ] El gateway mock **deduplica** por esa llave
- [ ] Esperar el ACK: dos variantes para comparar
  - [ ] a) Activity de polling con heartbeat (`ConsultarACK`)
  - [ ] b) Signal `ACKRecibido` enviada por un endpoint "callback" simulado
- [ ] Manejar ACK negativo (NACK con motivo): estado `Fallido` y notificación
- [ ] Anota en `notas.md` cuándo conviene polling y cuándo signal/callback

🧪 Tests
- [ ] Positivo: XML correcto (golden), envío OK, ACK positivo → `Confirmado`
- [ ] Negativo: gateway rechaza con 400 → no reintenta; NACK → `Fallido`
- [ ] Frontera: 500 intermitente que se recupera al último intento; ACK que llega justo en el límite del timeout
- [ ] Destructivo: se envía dos veces la misma llave de idempotencia (el gateway no duplica); XML con caracteres especiales (`&`, `<`, acentos, emojis); respuesta del gateway malformada
- [ ] Test de integración con el `httptest.Server` real (no mock de la activity)

🏁 Salida: puedes demostrar que reintentar el envío no crea dos submissions.

---

## Fase 8: Saga y compensaciones

🎯 Si un paso tardío falla, deshacer lo anterior de forma ordenada.
📚 Patrón saga, compensaciones, `defer` en workflows, contexto desconectado (`workflow.NewDisconnectedContext`).

- [ ] Definir pasos con su compensación:
  - [ ] `ReservarNumeroCaso` ↔ `LiberarNumeroCaso`
  - [ ] `RegistrarEnAuditoria` ↔ `MarcarAuditoriaAnulada`
  - [ ] `EnviarAGateway` ↔ `SolicitarRetiroEnGateway` (o `MarcarPendienteReenvio`)
- [ ] Acumular compensaciones y ejecutarlas **en orden inverso** si algo falla
- [ ] Ejecutar compensaciones con un contexto desconectado para que corran aunque el workflow se cancele
- [ ] Las compensaciones también son idempotentes y con sus propios reintentos
- [ ] Registrar en un log de auditoría (en memoria) cada acción y compensación

🧪 Tests
- [ ] Positivo: todo OK, no se ejecuta ninguna compensación
- [ ] Negativo: falla el paso 3 → se compensan 2 y 1 en ese orden (verificar el orden)
- [ ] Frontera: falla el primer paso (nada que compensar); falla el último
- [ ] Destructivo: la propia compensación falla y se reintenta; el workflow se cancela a mitad de saga y las compensaciones aún corren
- [ ] No quedan efectos colaterales en el estado simulado tras una saga fallida

🏁 Salida: puedes dibujar el diagrama de la saga y explicar el orden de compensación.

---

## Fase 9: Child workflows, lotes y escala

🎯 Procesar muchos casos a la vez sin que un workflow crezca sin límite.
📚 `ExecuteChildWorkflow`, `ParentClosePolicy`, fan-out/fan-in, `ContinueAsNew`, límites de historial.

- [ ] `IntakeBatchWorkflow(ctx, []Caso)`: lanza un `CaseWorkflow` hijo por caso
- [ ] Límite de concurrencia (p. ej. máximo 10 hijos en paralelo) con un semáforo basado en `workflow.Go` + canales
- [ ] Recolectar resultados y construir un resumen (ok / fallidos / escalados)
- [ ] Definir `ParentClosePolicy` y justificar la elección
- [ ] `IntakeContinuo`: un workflow de larga vida que procesa una cola de entradas y usa `ContinueAsNew` cada N casos
- [ ] Prueba de carga local: 500 casos con el gateway flaky; observar workers y UI
- [ ] Configurar `MaxConcurrentActivityExecutionSize` del worker y ver el efecto

🧪 Tests
- [ ] Positivo: lote de 5 casos, todos OK
- [ ] Negativo: un hijo falla; el padre sigue y lo reporta
- [ ] Frontera: lote vacío; lote de 1; lote exactamente igual al límite de concurrencia; `ContinueAsNew` justo en el umbral
- [ ] Destructivo: cancelar el padre con hijos en curso; caso duplicado dentro del mismo lote
- [ ] Verificar que el estado se conserva a través de `ContinueAsNew`

🏁 Salida: sabes cuándo el historial de un workflow es demasiado grande y qué hacer.

---

## Fase 10: Pruebas avanzadas y versionado

🎯 Poder cambiar un workflow en producción sin romper los que están corriendo.
📚 Replay tests, `workflow.GetVersion`, Worker Versioning (conceptual), test de integración contra servidor real.

- [ ] Exportar el historial de un workflow real: `temporal workflow show --output json`
- [ ] **Replay test** con `worker.ReplayWorkflowHistoryFromJSONFile` guardando historiales en `testdata/historias/`
- [ ] Cambiar el workflow (p. ej. agregar un paso de "notificar al paciente") **sin** versionado y ver cómo falla el replay
- [ ] Arreglarlo con `workflow.GetVersion` y verificar que el replay antiguo pasa y los nuevos usan el camino nuevo
- [ ] Documentar en `notas.md` la regla: nunca cambiar el orden/forma de comandos de un workflow existente sin versionar
- [ ] Test de integración end-to-end que levanta el servidor de pruebas real (`testsuite.StartDevServer`) con worker real
- [ ] Configurar cobertura global y un umbral mínimo en `make test`
- [ ] Añadir `go vet` y `staticcheck` (o `golangci-lint`) a `make lint`
- [ ] Revisar con el analizador `workflowcheck` (detecta no determinismo)

🧪 Tests
- [ ] Positivo: replay de historias válidas pasa
- [ ] Negativo: replay de una historia con un workflow cambiado sin versionar **falla** (y entiendes por qué)
- [ ] Frontera: workflow iniciado antes del cambio y completado después
- [ ] Destructivo: historial truncado/corrupto en el replay
- [ ] Prueba de mutación manual: rompe a propósito una línea del workflow y confirma que al menos un test falla (repite por cada fase)

🏁 Salida: puedes desplegar un cambio a un workflow en vuelo con confianza.

---

## Fase 11: Observabilidad y API

🎯 Operar el sistema como en la vida real.
📚 Search attributes, métricas, interceptores, API que inicia y consulta workflows.

- [ ] Search attributes personalizados: `Severidad`, `EstadoCaso`, `Fuente` y búsqueda desde la UI/CLI
- [ ] Logger estructurado (`log/slog`) con `caso_id` y `workflow_id` en todas las líneas
- [ ] Métricas del SDK con Prometheus (tally) y un dashboard simple (opcional)
- [ ] Interceptor de logging o de medición de duración por activity
- [ ] `cmd/api`: HTTP (`net/http`) con
  - [ ] `POST /casos` → inicia el workflow
  - [ ] `GET /casos/{id}` → query de estado
  - [ ] `POST /casos/{id}/revision` → signal de revisión
  - [ ] `POST /casos/{id}/cancelar` → signal de cancelación
- [ ] Definir etiquetas `json:"..."` en `Caso`, `Paciente`, `Notificante` y demás structs que cruzan la API (nombres en `snake_case`, p. ej. `json:"date_received"`). Sin etiquetas funciona igual, pero los campos salen con el nombre del struct (`"DateReceived"`)
- [ ] Validación de entrada y códigos HTTP correctos (400, 404, 409 si ya existe)
- [ ] Autenticación simple por token (conceptual: quién puede aprobar)
- [ ] `Dockerfile` del worker y `docker-compose.yml` con servidor Temporal + worker + api
- [ ] Graceful shutdown del worker y de la API (señales del SO)

🧪 Tests
- [ ] Positivo: flujo completo por HTTP con `httptest`
- [ ] Negativo: caso inexistente → 404; payload inválido → 400; caso duplicado → 409
- [ ] Frontera: ID con caracteres especiales; cuerpo vacío; cuerpo de tamaño máximo
- [ ] Destructivo: Temporal caído (la API responde 503 y no se cuelga); body gigante; peticiones concurrentes al mismo caso
- [ ] El handler no importa lógica de negocio: solo traduce HTTP ↔ Temporal

🏁 Salida: puedes encontrar en la UI "todos los casos graves escalados de esta semana".

---

## Fase 12 (extensión): Detección de señales y workflows programados

🎯 Inspirado en el módulo `/signal` (detección de patrones entre casos). Es una abstracción mía, no una réplica del producto.
📚 Schedules, workflows cron, activities de análisis, agregación.

- [ ] Un **Schedule** de Temporal que cada N minutos corre `DeteccionSenalesWorkflow`
- [ ] Activity que recorre los casos guardados y cuenta pares (medicamento, reacción)
- [ ] Regla simple: si un par supera un umbral en una ventana de tiempo, genera un "alerta de señal"
- [ ] Workflow hijo que abre una revisión humana para cada alerta (reusa la Fase 5)
- [ ] Política de solapamiento del schedule (`SKIP`, `BUFFER_ONE`) y justificación
- [ ] Pausar/reanudar/backfill del schedule desde el CLI

🧪 Tests
- [ ] Positivo: datos con patrón claro generan alerta
- [ ] Negativo: datos dispersos no generan alerta
- [ ] Frontera: exactamente en el umbral; exactamente en el borde de la ventana
- [ ] Destructivo: sin casos; casos con campos nulos; ejecución que tarda más que el intervalo (solapamiento)

🏁 Salida: entiendes la diferencia entre un cron clásico y un Schedule de Temporal.

---

## Checklist final

- [ ] `make test` verde con cobertura >= 80% global (>= 90% en `domain`)
- [ ] `make lint` sin advertencias
- [ ] Replay tests guardados para cada workflow que tengas
- [ ] `README.md` con: qué es, cómo levantarlo, diagrama del flujo y decisiones tomadas
- [ ] `notas.md` con al menos una lección aprendida por fase
- [ ] Demo grabada o paso a paso: caso grave → revisión → E2B → ACK, y caso que escala por plazo
- [ ] Puedes explicar, sin mirar, estos 6 conceptos: determinismo, idempotencia, Signal vs Query vs Update, retry vs non-retryable, saga, versionado

---

## Reglas de oro (repásalas cada fase)

1. Un workflow **orquesta**; las activities **hacen**. Todo efecto secundario va en activities.
2. En un workflow no uses `time.Now`, `rand`, `go`, `select` nativo, iteración de `map` ni I/O.
3. Toda activity debe tolerar ejecutarse dos veces (idempotencia).
4. Cada activity necesita un timeout y una política de reintentos pensada.
5. La lógica de negocio vive en `domain` y se prueba sin Temporal.
6. Todo test cubre positivo, negativo, frontera y destructivo.
7. Cambiaste un workflow existente → piensa en versionado y replay **antes** de desplegar.
8. Si no entiendes un error de Temporal, mira primero el Event History en la UI.
